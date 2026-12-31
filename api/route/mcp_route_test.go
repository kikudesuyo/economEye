package route

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kikudesuyo/economEye/api/entity"
	"github.com/kikudesuyo/economEye/api/testutil"
)

func callMCP(h http.Handler, auth, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/mcp", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

const listTools = `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`

func TestMCPAuth(t *testing.T) {
	h := NewRouter()
	t.Setenv("MCP_TOKEN", "")
	t.Setenv("MCP_USER_EMAIL", "a@example.com")
	if rec := callMCP(h, "Bearer ", listTools); rec.Code != 404 {
		t.Fatalf("未設定なら無効: %d", rec.Code)
	}
	t.Setenv("MCP_TOKEN", strings.Repeat("k", 32))
	for _, auth := range []string{"", "Bearer wrong", strings.Repeat("k", 32), "Basic " + strings.Repeat("k", 32)} {
		if rec := callMCP(h, auth, listTools); rec.Code != 401 {
			t.Fatalf("%q: %d", auth, rec.Code)
		}
	}
}

func TestMCPTools(t *testing.T) {
	db := testutil.NewDB(t)
	if err := db.Create(&entity.User{Email: "a@example.com", PasswordHash: "!"}).Error; err != nil {
		t.Fatal(err)
	}
	token := strings.Repeat("k", 32)
	t.Setenv("MCP_TOKEN", token)
	t.Setenv("MCP_USER_EMAIL", "a@example.com")
	h := NewRouter()
	auth := "Bearer " + token

	call := func(body string) string {
		rec := callMCP(h, auth, body)
		if rec.Code != 200 {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
		return rec.Body.String()
	}
	if got := call(listTools); !strings.Contains(got, "record_listings") || !strings.Contains(got, "add_item") || !strings.Contains(got, "set_target_price") {
		t.Fatal(got)
	}
	add := call(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"add_item","arguments":{"title":"本"}}}`)
	_, rest, ok := strings.Cut(add, `"id":"`)
	if !ok {
		t.Fatal(add)
	}
	id, _, _ := strings.Cut(rest, `"`)
	if got := call(`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"set_target_price","arguments":{"item_id":"` + id + `","target_price":900}}}`); !strings.Contains(got, `"target_price":900`) {
		t.Fatalf("目標価格: %s", got)
	}
	got := call(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"record_listings","arguments":{"item_id":"` + id + `","listings":[{"price":800,"url":"https://jp.mercari.com/item/m1"}]}}}`)
	if !strings.Contains(got, `"added":1`) {
		t.Fatal(got)
	}
	if got := call(`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"list_items","arguments":{}}}`); !strings.Contains(got, "jp.mercari.com") {
		t.Fatal(got)
	}
}
