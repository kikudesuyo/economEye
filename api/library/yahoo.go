package library

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"sync"
	"time"
)

const (
	yahooEndpoint = "https://shopping.yahooapis.jp/ShoppingWebService/V3/itemSearch"
	yahooTimeout  = 3 * time.Second
	yahooMaxBody  = 1 << 20
)

// YahooHit は最安値の 1 件
type YahooHit struct {
	Price    int
	ImageURL string
	URL      string
}

// YahooLookup は Yahoo ショッピングの検索。該当なしは (nil, nil)、API の失敗は error。
// テストでは差し替える。
type YahooLookup interface {
	Lookup(ctx context.Context, janCode, condition string) (*YahooHit, error)
}

// YahooClient は V3 itemSearch のクライアント。
// URL には appid が入るので、URL もそれを含む net/http のエラーも返さない。
type YahooClient struct {
	appID    string
	endpoint string
	client   *http.Client
}

func NewYahooClient(appID string) *YahooClient {
	return NewYahooClientWithEndpoint(appID, yahooEndpoint, &http.Client{Timeout: yahooTimeout})
}

// NewYahooClientWithEndpoint はテスト用に接続先を差し替える
func NewYahooClientWithEndpoint(appID, endpoint string, client *http.Client) *YahooClient {
	return &YahooClient{appID: appID, endpoint: endpoint, client: client}
}

var errYahooUnexpected = errors.New("yahoo api: unexpected response")

type yahooResponse struct {
	Hits []struct {
		Price *float64 `json:"price"`
		URL   *string  `json:"url"`
		Image struct {
			Medium string `json:"medium"`
		} `json:"image"`
	} `json:"hits"`
}

// Lookup は janCode の最安値を返す。condition は new / used / both (both は指定なし)
func (c *YahooClient) Lookup(ctx context.Context, janCode, condition string) (*YahooHit, error) {
	if c.appID == "" {
		return nil, errors.New("yahoo api: client id is not set")
	}
	q := url.Values{}
	q.Set("appid", c.appID)
	q.Set("sort", "+price")
	q.Set("results", "1")
	q.Set("jan_code", janCode)
	q.Set("shipping", "free")
	if condition == "new" || condition == "used" {
		q.Set("condition", condition)
	}

	ctx, cancel := context.WithTimeout(ctx, yahooTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint+"?"+q.Encode(), nil)
	if err != nil {
		return nil, errors.New("yahoo api: build request failed")
	}
	res, err := c.client.Do(req)
	if err != nil {
		// *url.Error は URL (appid) を含むので、種類だけ返す
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, errors.New("yahoo api: timeout")
		}
		if errors.Is(err, context.Canceled) {
			return nil, errors.New("yahoo api: canceled")
		}
		return nil, errors.New("yahoo api: request failed")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("yahoo api: status %d", res.StatusCode)
	}
	var body yahooResponse
	raw, err := io.ReadAll(io.LimitReader(res.Body, yahooMaxBody))
	if err != nil {
		return nil, errors.New("yahoo api: read failed")
	}
	if err := json.Unmarshal(raw, &body); err != nil || body.Hits == nil {
		return nil, errYahooUnexpected
	}
	if len(body.Hits) == 0 {
		return nil, nil
	}
	h := body.Hits[0]
	if h.Price == nil || h.URL == nil || *h.Price < 0 || *h.Price != math.Trunc(*h.Price) || *h.Price > math.MaxInt32 {
		return nil, errYahooUnexpected
	}
	return &YahooHit{Price: int(*h.Price), URL: *h.URL, ImageURL: h.Image.Medium}, nil
}

var (
	yahooMu sync.RWMutex
	yahoo   YahooLookup
)

// InitYahoo は YAHOO_CLIENT_ID でクライアントを作る
func InitYahoo() {
	SetYahoo(NewYahooClient(Env("YAHOO_CLIENT_ID")))
}

func SetYahoo(y YahooLookup) {
	yahooMu.Lock()
	defer yahooMu.Unlock()
	yahoo = y
}

func GetYahoo() YahooLookup {
	yahooMu.RLock()
	defer yahooMu.RUnlock()
	return yahoo
}
