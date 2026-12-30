package testutil

import (
	"context"
	"sync"

	"github.com/kikudesuyo/economEye/api/library"
)

// FakeYahoo はテスト用の YahooLookup。Func を差し替える
type FakeYahoo struct {
	mu    sync.Mutex
	Func  func(janCode, condition string) (*library.YahooHit, error)
	Calls []string // 呼ばれた jan_code
}

func (f *FakeYahoo) Lookup(_ context.Context, janCode, condition string) (*library.YahooHit, error) {
	f.mu.Lock()
	f.Calls = append(f.Calls, janCode)
	fn := f.Func
	f.mu.Unlock()
	return fn(janCode, condition)
}

func (f *FakeYahoo) CallCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.Calls)
}

// FixedHit は常に同じ商品を返す関数
func FixedHit(price int) func(string, string) (*library.YahooHit, error) {
	return func(janCode, _ string) (*library.YahooHit, error) {
		return &library.YahooHit{Price: price, URL: "https://example.test/item/" + janCode, ImageURL: "https://example.test/img/" + janCode}, nil
	}
}
