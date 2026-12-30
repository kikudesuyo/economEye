package library

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const testAppID = "TEST-APPID-SECRET"

func newTestYahoo(h http.HandlerFunc) (*YahooClient, *httptest.Server) {
	srv := httptest.NewServer(h)
	return NewYahooClientWithEndpoint(testAppID, srv.URL, srv.Client()), srv
}

func TestYahooLookupParams(t *testing.T) {
	var got map[string][]string
	c, srv := newTestYahoo(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Query()
		_, _ = w.Write([]byte(`{"hits":[{"price":1280,"url":"https://shop.test/a","image":{"medium":"https://img.test/a.jpg"}}]}`))
	})
	defer srv.Close()

	hit, err := c.Lookup(context.Background(), "4901234567894", "used")
	if err != nil || hit == nil {
		t.Fatalf("got %v %v", hit, err)
	}
	if hit.Price != 1280 || hit.URL != "https://shop.test/a" || hit.ImageURL != "https://img.test/a.jpg" {
		t.Fatalf("hit = %+v", hit)
	}
	want := map[string]string{"appid": testAppID, "sort": "+price", "results": "1", "jan_code": "4901234567894", "shipping": "free", "condition": "used"}
	for k, v := range want {
		if len(got[k]) != 1 || got[k][0] != v {
			t.Errorf("param %s = %v, want %s", k, got[k], v)
		}
	}

	// both は condition を付けない
	if _, err := c.Lookup(context.Background(), "4901234567894", "both"); err != nil {
		t.Fatal(err)
	}
	if _, ok := got["condition"]; ok {
		t.Error("condition sent for both")
	}
}

func TestYahooLookupNoHit(t *testing.T) {
	c, srv := newTestYahoo(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{"hits":[]}`)) })
	defer srv.Close()
	hit, err := c.Lookup(context.Background(), "4901234567894", "new")
	if hit != nil || err != nil {
		t.Fatalf("got %v %v", hit, err)
	}
}

func TestYahooLookupErrors(t *testing.T) {
	cases := map[string]http.HandlerFunc{
		"status 500":    func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) },
		"status 403":    func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(403) },
		"not json":      func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("<html>")) },
		"no hits key":   func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{}`)) },
		"price missing": func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{"hits":[{"url":"u"}]}`)) },
		"price string": func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"hits":[{"price":"1","url":"u"}]}`))
		},
		"price negative": func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"hits":[{"price":-1,"url":"u"}]}`))
		},
		"price decimal": func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"hits":[{"price":1.5,"url":"u"}]}`))
		},
		"url missing": func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{"hits":[{"price":1}]}`)) },
	}
	for name, h := range cases {
		t.Run(name, func(t *testing.T) {
			c, srv := newTestYahoo(h)
			defer srv.Close()
			hit, err := c.Lookup(context.Background(), "4901234567894", "new")
			if err == nil || hit != nil {
				t.Fatalf("got %v %v", hit, err)
			}
			assertNoLeak(t, err, srv.URL)
		})
	}
}

func TestYahooLookupConnectionErrorDoesNotLeak(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close() // 接続できない
	c := NewYahooClientWithEndpoint(testAppID, url, &http.Client{Timeout: time.Second})
	_, err := c.Lookup(context.Background(), "4901234567894", "new")
	if err == nil {
		t.Fatal("expected error")
	}
	assertNoLeak(t, err, url)
}

func TestYahooLookupTimeoutDoesNotLeak(t *testing.T) {
	c, srv := newTestYahoo(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := c.Lookup(ctx, "4901234567894", "new")
	if err == nil {
		t.Fatal("expected error")
	}
	assertNoLeak(t, err, srv.URL)
}

func TestYahooLookupEmptyClientID(t *testing.T) {
	c := NewYahooClient("")
	if _, err := c.Lookup(context.Background(), "4901234567894", "new"); err == nil {
		t.Fatal("expected error")
	}
}

func assertNoLeak(t *testing.T, err error, url string) {
	t.Helper()
	msg := err.Error()
	if strings.Contains(msg, testAppID) || strings.Contains(msg, url) || strings.Contains(msg, "http") {
		t.Errorf("error leaks request details: %q", msg)
	}
}
