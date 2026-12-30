package route

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kikudesuyo/economEye/api/library"
	"github.com/kikudesuyo/economEye/api/service"
	"github.com/kikudesuyo/economEye/api/testutil"
)

type envelope struct {
	Meta struct {
		StatusCode int  `json:"status_code"`
		Success    bool `json:"success"`
	} `json:"meta"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
	DataType string          `json:"data_type"`
	Data     json.RawMessage `json:"data"`
	DataList json.RawMessage `json:"data_list"`
}

func do(t *testing.T, h http.Handler, method, path, body string, hdr map[string]string, cookies ...*http.Cookie) (*httptest.ResponseRecorder, envelope) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var env envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("%s %s: body is not an envelope: %q", method, path, rec.Body.String())
	}
	if env.Meta.StatusCode != rec.Code {
		t.Fatalf("meta.status_code %d != http %d", env.Meta.StatusCode, rec.Code)
	}
	return rec, env
}

func wantError(t *testing.T, rec *httptest.ResponseRecorder, env envelope, status int, code string) {
	t.Helper()
	if rec.Code != status || env.Error == nil || env.Error.Code != code || env.Meta.Success || env.DataType != "error" {
		t.Fatalf("status=%d env=%+v, want %d %s", rec.Code, env, status, code)
	}
	if strings.Contains(env.Error.Message, "。") {
		t.Fatalf("message has period: %q", env.Error.Message)
	}
}

func TestHealth(t *testing.T) {
	rec, env := do(t, NewRouter(), http.MethodGet, "/api/health", "", nil)
	if rec.Code != 200 || !env.Meta.Success || env.DataType != "null" {
		t.Fatalf("%d %+v", rec.Code, env)
	}
}

func TestRequiresAuth(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	h := NewRouter()
	for _, c := range [][2]string{{"GET", "/api/auth/me"}, {"GET", "/api/items"}, {"POST", "/api/items"}, {"PATCH", "/api/items/abc"}} {
		rec, env := do(t, h, c[0], c[1], "", nil)
		wantError(t, rec, env, 401, "unauthorized")
	}
	// 不正な Cookie、期限切れ、別の鍵
	bad := []string{"garbage"}
	old, _ := service.IssueToken("u", "test-secret", time.Now().Add(-2*service.TokenTTL))
	other, _ := service.IssueToken("u", "other-secret", time.Now())
	bad = append(bad, old, other)
	for _, tok := range bad {
		rec, env := do(t, h, "GET", "/api/items", "", nil, &http.Cookie{Name: service.CookieName, Value: tok})
		wantError(t, rec, env, 401, "unauthorized")
	}
	// Authorization ヘッダーでは認証しない (Cookie のみ)
	good, _ := service.IssueToken("u", "test-secret", time.Now())
	rec, env := do(t, h, "GET", "/api/items", "", map[string]string{"Authorization": "Bearer " + good})
	wantError(t, rec, env, 401, "unauthorized")
}

func TestInputValidationWithoutDB(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	h := NewRouter()
	tok, _ := service.IssueToken("u", "test-secret", time.Now())
	auth := &http.Cookie{Name: service.CookieName, Value: tok}

	for _, body := range []string{
		`{"email":"bad","password":"abcdef"}`,
		`{"email":"a@b.c","password":"abc"}`,
		`{"email":"a@b.c"}`,
		`{"email":1,"password":"abcdef"}`,
		`not json`,
		`[]`,
		``,
		`{"email":"a@b.c","password":"` + strings.Repeat("x", 20000) + `"}`, // 16KB 超
	} {
		rec, env := do(t, h, "POST", "/api/auth/signup", body, map[string]string{"Content-Type": "application/json"})
		wantError(t, rec, env, 400, "invalid_input")
	}
	for _, body := range []string{
		`{"jan_code":"123","item_name":"n","condition":"new"}`,
		`{"jan_code":"4901234567894","item_name":" ","condition":"new"}`,
		`{"jan_code":"4901234567894","item_name":"n","condition":"x"}`,
		`{"jan_code":4901234567894,"item_name":"n","condition":"new"}`,
		`{}`,
	} {
		rec, env := do(t, h, "POST", "/api/items", body, nil, auth)
		wantError(t, rec, env, 400, "invalid_input")
	}
	rec, env := do(t, h, "PATCH", "/api/items/abc", `{"item_name":""}`, nil, auth)
	wantError(t, rec, env, 400, "invalid_input")
}

func TestLogoutClearsCookie(t *testing.T) {
	rec, env := do(t, NewRouter(), "POST", "/api/auth/logout", "", map[string]string{"X-Forwarded-Proto": "https"})
	if rec.Code != 200 || !env.Meta.Success {
		t.Fatalf("%d %+v", rec.Code, env)
	}
	c := rec.Result().Cookies()
	if len(c) != 1 || c[0].Name != service.CookieName || c[0].MaxAge >= 0 || !c[0].HttpOnly || !c[0].Secure || c[0].Path != "/" {
		t.Fatalf("cookies = %+v", c)
	}
}

func TestNotFoundAndMethod(t *testing.T) {
	h := NewRouter()
	rec, env := do(t, h, "GET", "/api/nope", "", nil)
	wantError(t, rec, env, 404, "not_found")
	rec, env = do(t, h, "DELETE", "/api/items", "", nil)
	wantError(t, rec, env, 405, "method_not_allowed")
}

func TestFlowWithDB(t *testing.T) {
	testutil.NewDB(t)
	t.Setenv("JWT_SECRET", "test-secret")
	fake := &testutil.FakeYahoo{Func: testutil.FixedHit(1980)}
	library.SetYahoo(fake)
	t.Cleanup(func() { library.SetYahoo(nil) })
	h := NewRouter()

	// signup: 201 + Cookie。トークンは本文に出さない
	rec, env := do(t, h, "POST", "/api/auth/signup", `{"email":" Me@Example.com ","password":"password1"}`, nil)
	if rec.Code != 201 || !env.Meta.Success || string(env.Data) != `{"email":"me@example.com"}` {
		t.Fatalf("signup: %d %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "eyJ") {
		t.Fatal("token in body")
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies = %+v", cookies)
	}
	c := cookies[0]
	if c.Name != "economeye_session" || !c.HttpOnly || c.Secure || c.Path != "/" || c.SameSite != http.SameSiteLaxMode || c.MaxAge != 30*24*3600 {
		t.Fatalf("cookie = %+v", c)
	}

	rec, env = do(t, h, "POST", "/api/auth/signup", `{"email":"me@example.com","password":"password1"}`, nil)
	wantError(t, rec, env, 409, "email_taken")

	// https のとき Secure
	rec, _ = do(t, h, "POST", "/api/auth/login", `{"email":"ME@example.com","password":"password1"}`, map[string]string{"X-Forwarded-Proto": "https"})
	if rec.Code != 200 || !rec.Result().Cookies()[0].Secure {
		t.Fatalf("login: %d %+v", rec.Code, rec.Result().Cookies())
	}
	rec, env = do(t, h, "POST", "/api/auth/login", `{"email":"me@example.com","password":"wrong-pass"}`, nil)
	wantError(t, rec, env, 401, "invalid_credentials")
	rec, env = do(t, h, "POST", "/api/auth/login", `{"email":"nobody@example.com","password":"password1"}`, nil)
	wantError(t, rec, env, 401, "invalid_credentials")

	rec, env = do(t, h, "GET", "/api/auth/me", "", nil, c)
	if rec.Code != 200 || string(env.Data) != `{"email":"me@example.com"}` {
		t.Fatalf("me: %d %s", rec.Code, rec.Body.String())
	}

	// items
	rec, env = do(t, h, "GET", "/api/items", "", nil, c)
	if rec.Code != 200 || env.DataType != "list" || string(env.DataList) != "[]" {
		t.Fatalf("empty list: %d %s", rec.Code, rec.Body.String())
	}
	rec, env = do(t, h, "POST", "/api/items", `{"jan_code":"4901234567894","item_name":" ほげ ","condition":"new"}`, nil, c)
	if rec.Code != 201 || env.DataType != "object" {
		t.Fatalf("post: %d %s", rec.Code, rec.Body.String())
	}
	var item struct {
		ID       string `json:"id"`
		ItemName string `json:"item_name"`
		Prices   []struct {
			Date  string `json:"date"`
			Value *int   `json:"value"`
		} `json:"prices"`
	}
	_ = json.Unmarshal(env.Data, &item)
	if item.ID == "" || item.ItemName != "ほげ" || len(item.Prices) != 1 || *item.Prices[0].Value != 1980 || len(item.Prices[0].Date) != 10 {
		t.Fatalf("item = %+v", item)
	}
	rec, env = do(t, h, "POST", "/api/items", `{"jan_code":"4901234567894","item_name":"x","condition":"new"}`, nil, c)
	wantError(t, rec, env, 409, "duplicate_item")

	fake.Func = func(string, string) (*library.YahooHit, error) { return nil, nil }
	rec, env = do(t, h, "POST", "/api/items", `{"jan_code":"4901234567895","item_name":"x","condition":"new"}`, nil, c)
	wantError(t, rec, env, 404, "item_not_found")
	if strings.Contains(rec.Body.String(), "yahoo") {
		t.Fatal("body mentions yahoo")
	}

	rec, env = do(t, h, "PATCH", "/api/items/"+item.ID, `{"item_name":"改名"}`, nil, c)
	if rec.Code != 200 || !strings.Contains(string(env.Data), `"item_name":"改名"`) {
		t.Fatalf("patch: %d %s", rec.Code, rec.Body.String())
	}
	rec, env = do(t, h, "PATCH", "/api/items/00000000-0000-0000-0000-000000000000", `{"item_name":"x"}`, nil, c)
	wantError(t, rec, env, 404, "item_not_found")

	rec, env = do(t, h, "GET", "/api/items", "", nil, c)
	if rec.Code != 200 || !strings.Contains(string(env.DataList), `"item_name":"改名"`) {
		t.Fatalf("list: %d %s", rec.Code, rec.Body.String())
	}

	// logout 後は Cookie を消す指示が返る (JWT 自体は無状態なので有効期限まで有効)
	rec, _ = do(t, h, "POST", "/api/auth/logout", "", nil, c)
	if got := rec.Result().Cookies(); len(got) != 1 || got[0].MaxAge >= 0 {
		t.Fatalf("logout cookies = %+v", got)
	}
}

func signupCookie(t *testing.T, h http.Handler, email string) *http.Cookie {
	t.Helper()
	rec, _ := do(t, h, "POST", "/api/auth/signup", `{"email":"`+email+`","password":"password1"}`, nil)
	if rec.Code != 201 || len(rec.Result().Cookies()) != 1 {
		t.Fatalf("signup %s: %d %s", email, rec.Code, rec.Body.String())
	}
	return rec.Result().Cookies()[0]
}

func TestItemsAreScopedToOwner(t *testing.T) {
	testutil.NewDB(t)
	t.Setenv("JWT_SECRET", "test-secret-test-secret-test-secret")
	library.SetYahoo(&testutil.FakeYahoo{Func: testutil.FixedHit(1980)})
	t.Cleanup(func() { library.SetYahoo(nil) })
	h := NewRouter()

	alice := signupCookie(t, h, "alice@example.com")
	bob := signupCookie(t, h, "bob@example.com")

	rec, env := do(t, h, "POST", "/api/items", `{"jan_code":"4901234567894","item_name":"alice の商品","condition":"new"}`, nil, alice)
	if rec.Code != 201 {
		t.Fatalf("post: %d %s", rec.Code, rec.Body.String())
	}
	var aliceItem struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(env.Data, &aliceItem)
	rec, _ = do(t, h, "POST", "/api/items", `{"jan_code":"4901234567895","item_name":"bob の商品","condition":"used"}`, nil, bob)
	if rec.Code != 201 {
		t.Fatalf("post: %d %s", rec.Code, rec.Body.String())
	}

	// 一覧に他ユーザーの商品が混ざらない
	for cookie, want := range map[*http.Cookie][2]string{alice: {"alice の商品", "bob の商品"}, bob: {"bob の商品", "alice の商品"}} {
		rec, env = do(t, h, "GET", "/api/items", "", nil, cookie)
		var list []struct {
			ItemName string `json:"item_name"`
		}
		_ = json.Unmarshal(env.DataList, &list)
		if rec.Code != 200 || len(list) != 1 || list[0].ItemName != want[0] || strings.Contains(string(env.DataList), want[1]) {
			t.Fatalf("list: %d %s", rec.Code, rec.Body.String())
		}
	}

	// 他人の商品の PATCH は 404 で、名前は変わらない
	rec, env = do(t, h, "PATCH", "/api/items/"+aliceItem.ID, `{"item_name":"乗っ取り"}`, nil, bob)
	wantError(t, rec, env, 404, "item_not_found")
	rec, env = do(t, h, "GET", "/api/items", "", nil, alice)
	if !strings.Contains(string(env.DataList), `"item_name":"alice の商品"`) || strings.Contains(string(env.DataList), "乗っ取り") {
		t.Fatalf("list after patch: %s", rec.Body.String())
	}
	// 本人なら変えられる
	rec, _ = do(t, h, "PATCH", "/api/items/"+aliceItem.ID, `{"item_name":"改名"}`, nil, alice)
	if rec.Code != 200 {
		t.Fatalf("patch own: %d %s", rec.Code, rec.Body.String())
	}
}

func TestConcurrentSignupSameEmail(t *testing.T) {
	testutil.NewDB(t)
	t.Setenv("JWT_SECRET", "test-secret-test-secret-test-secret")
	h := NewRouter()

	const n = 8
	codes := make(chan int, n)
	errCodes := make(chan string, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			req := httptest.NewRequest("POST", "/api/auth/signup", strings.NewReader(`{"email":"race@example.com","password":"password1"}`))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			var env envelope
			_ = json.Unmarshal(rec.Body.Bytes(), &env)
			codes <- rec.Code
			if env.Error != nil {
				errCodes <- env.Error.Code
			}
		}()
	}
	close(start)
	wg.Wait()
	close(codes)
	close(errCodes)

	got := map[int]int{}
	for c := range codes {
		got[c]++
	}
	if got[201] != 1 || got[409] != n-1 {
		t.Fatalf("status counts = %v, want one 201 and %d 409", got, n-1)
	}
	for c := range errCodes {
		if c != "email_taken" {
			t.Fatalf("error code = %s", c)
		}
	}
}

func TestNULAndLongEmailWithoutDB(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-test-secret-test-secret")
	h := NewRouter()
	longEmail := strings.Repeat("a", 250) + "@b.cd" // 255 文字
	for _, c := range []struct{ path, body string }{
		{"/api/auth/signup", `{"email":"a\u0000b@example.com","password":"password1"}`},
		{"/api/auth/signup", `{"email":"a@example.com","password":"pass\u0000word1"}`},
		{"/api/auth/signup", `{"email":"` + longEmail + `","password":"password1"}`},
		{"/api/auth/login", `{"email":"a\u0000b@example.com","password":"password1"}`},
		{"/api/auth/login", `{"email":"a@example.com","password":"pass\u0000word1"}`},
		{"/api/auth/login", `{"email":"` + longEmail + `","password":"password1"}`},
	} {
		rec, env := do(t, h, "POST", c.path, c.body, nil)
		wantError(t, rec, env, 400, "invalid_input")
	}

	tok, _ := service.IssueToken("u", "test-secret-test-secret-test-secret", time.Now())
	auth := &http.Cookie{Name: service.CookieName, Value: tok}
	for _, body := range []string{
		`{"jan_code":"4901234567894","item_name":"a\u0000b","condition":"new"}`,
		`{"jan_code":"4901234567894","item_name":"` + strings.Repeat("あ", 201) + `","condition":"new"}`,
	} {
		rec, env := do(t, h, "POST", "/api/items", body, nil, auth)
		wantError(t, rec, env, 400, "invalid_input")
	}
	rec, env := do(t, h, "PATCH", "/api/items/00000000-0000-0000-0000-000000000000", `{"item_name":"a\u0000b"}`, nil, auth)
	wantError(t, rec, env, 400, "invalid_input")
}
