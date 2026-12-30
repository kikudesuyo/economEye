package mcpserver

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// 常時接続の要求は Cloud Run の上限まで残るので、すぐ返す
func TestSubscriptionsListenReturnsAtOnce(t *testing.T) {
	done := make(chan struct{}, 1)
	handler := NewHandler()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(body))
		handler.ServeHTTP(w, r)
		if bytes.Contains(body, []byte("subscriptions/listen")) {
			done <- struct{}{}
		}
	}))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	// 後で登録したものが先に走る。接続を切ってからサーバーを閉じる
	t.Cleanup(srv.Close)
	t.Cleanup(cancel)

	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, &mcp.ClientOptions{
		ToolListChangedHandler: func(context.Context, *mcp.ToolListChangedRequest) {},
	})
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: srv.URL}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	if _, err := session.ListTools(ctx, nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("subscriptions/listen が返らない")
	}
}
