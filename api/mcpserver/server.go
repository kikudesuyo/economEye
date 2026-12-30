// Package mcpserver は AI クライアント向けのリモート MCP。できるのは商品の一覧、登録、出品の記録だけ
package mcpserver

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/kikudesuyo/economEye/api/entity"
	"github.com/kikudesuyo/economEye/api/library"
	"github.com/kikudesuyo/economEye/api/service"
	"github.com/kikudesuyo/economEye/api/xerror"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type listItemsInput struct{}

type listItemsOutput struct {
	Items     []itemSummary   `json:"items"`
	Purchased []purchasedItem `json:"purchased" jsonschema:"購入済みの商品。価格を調べず、記録も登録もしない"`
}

type purchasedItem struct {
	Title string `json:"title"`
	ISBN  string `json:"isbn"`
}

// maxListingsPerItem は一覧で返す出品の数。日ごとの価格を全部返すと AI が読めない大きさになる
const maxListingsPerItem = 10

type itemSummary struct {
	ID           string                   `json:"id"`
	Title        string                   `json:"title"`
	ISBN         string                   `json:"isbn"`
	Condition    string                   `json:"condition"`
	YahooLatest  *entity.PriceResponse    `json:"yahoo_latest,omitempty" jsonschema:"Yahoo ショッピングの直近の最安値"`
	YahooLowest  *entity.PriceResponse    `json:"yahoo_lowest,omitempty" jsonschema:"記録した中でいちばん安かった日"`
	ListingCount int                      `json:"listing_count"`
	Listings     []entity.ListingResponse `json:"listings" jsonschema:"新しいものから最大10件"`
	TrackYahoo   bool                     `json:"track_yahoo"`
	LastChecked  string                   `json:"last_checked,omitempty" jsonschema:"出品を最後に確認した日時。無ければ未確認"`
	// WatchListings は出品を調べる対象か
	WatchListings bool `json:"watch_listings" jsonschema:"true の商品は出品を調べる対象"`
}

func summarize(b entity.ItemResponse) itemSummary {
	s := itemSummary{
		ID: b.ID, Title: b.ItemName, LastChecked: b.CheckedAt,
		WatchListings: !b.TrackYahoo || b.Condition != entity.ConditionNew, ISBN: b.JanCode, Condition: b.Condition, TrackYahoo: b.TrackYahoo,
		ListingCount: len(b.Listings), Listings: []entity.ListingResponse{},
	}
	// prices と listings はどちらも古い順
	for _, p := range b.Prices {
		if p.Value == nil {
			continue
		}
		s.YahooLatest = &p
		if s.YahooLowest == nil || *p.Value <= *s.YahooLowest.Value {
			s.YahooLowest = &p
		}
	}
	for i := len(b.Listings) - 1; i >= 0 && len(s.Listings) < maxListingsPerItem; i-- {
		s.Listings = append(s.Listings, b.Listings[i])
	}
	return s
}

type addItemInput struct {
	Title      string `json:"title" jsonschema:"商品の名前"`
	ISBN       string `json:"isbn,omitempty" jsonschema:"13桁の ISBN か JAN。分からなければ省略"`
	Condition  string `json:"condition,omitempty" jsonschema:"new, used, both のいずれか。省略時は used"`
	TrackYahoo bool   `json:"track_yahoo,omitempty" jsonschema:"true なら Yahoo ショッピングの価格も毎日自動で取る (isbn が必須)。省略時は false"`
}

type listingInput struct {
	Price      int    `json:"price" jsonschema:"価格(円)"`
	URL        string `json:"url" jsonschema:"出品ページの https URL"`
	Title      string `json:"title,omitempty" jsonschema:"出品のタイトル"`
	Source     string `json:"source,omitempty" jsonschema:"販売元。mercari, rakuma, yahoo_auction, amazon, rakuten, bookoff, surugaya など。省略時は mercari"`
	ObservedAt string `json:"observed_at,omitempty" jsonschema:"価格を確認した日時。RFC3339 か YYYY-MM-DD。省略時は現在。過去に調べた価格は当時の日時を指定する"`
}

type recordListingsInput struct {
	ItemID   string         `json:"item_id" jsonschema:"list_items が返す id"`
	Listings []listingInput `json:"listings" jsonschema:"記録する出品。1回50件まで。出品が無かったときは空"`
}

type recordListingsOutput struct {
	Added int `json:"added"`
}

// toolError は利用者に見せてよい文言だけを返し、原因はログに残す
func toolError(err error) error {
	if xerror.GetHTTPErrorCode(err) >= http.StatusInternalServerError {
		slog.Error("mcp tool failed", "cause", xerror.Cause(err))
	}
	return errors.New(xerror.GetStringCode(err) + ": " + xerror.GetErrorMessage(err))
}

// userID は RequireMCPToken が入れた値。無ければ空で、何にも一致しない
func userID(ctx context.Context) string {
	id, _ := library.CtxGetUserID(ctx)
	return id
}

func newServer() *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "economeye", Version: "1.0.0"}, nil)

	// subscriptions/listen は接続を開いたままにする要求。このサーバーは通知を送らないので、
	// 断らないと Cloud Run の上限 (5分) まで残る
	s.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if method == "subscriptions/listen" {
				return nil, &jsonrpc.Error{Code: jsonrpc.CodeMethodNotFound, Message: "not supported"}
			}
			return next(ctx, method, req)
		}
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_items",
		Description: "登録している商品の一覧。商品ごとの Yahoo ショッピングの直近と過去最安の価格、新しい出品を返す。価格を調べるときはこの一覧を正とし、watch_listings が true の商品をすべて調べる。purchased は購入済みなので調べない",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ listItemsInput) (*mcp.CallToolResult, listItemsOutput, error) {
		items, err := service.FetchItemList(ctx, userID(ctx))
		if err != nil {
			return nil, listItemsOutput{}, toolError(err)
		}
		out := listItemsOutput{Items: []itemSummary{}, Purchased: []purchasedItem{}}
		for _, b := range items {
			if b.Purchased {
				out.Purchased = append(out.Purchased, purchasedItem{Title: b.ItemName, ISBN: b.JanCode})
				continue
			}
			out.Items = append(out.Items, summarize(b))
		}
		return nil, out, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "add_item",
		Description: "価格を追う商品を登録する。同じ商品がすでにあれば、add_item せずその id に出品を記録する",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in addItemInput) (*mcp.CallToolResult, itemSummary, error) {
		if in.Condition == "" {
			in.Condition = entity.ConditionUsed
		}
		item, err := service.AddItem(ctx, userID(ctx), in.ISBN, in.Title, in.Condition, in.TrackYahoo)
		if err != nil {
			return nil, itemSummary{}, toolError(err)
		}
		return nil, summarize(*item), nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "record_listings",
		Description: "メルカリ、ラクマ、Amazon、ブックオフなどで見つけた出品の価格とリンクを商品に記録する。同じ記録は重複して追加されない。調べて出品が無かった商品も、listings を空にして呼び、確認したことを残す",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in recordListingsInput) (*mcp.CallToolResult, recordListingsOutput, error) {
		list := make([]service.ListingInput, len(in.Listings))
		for i, l := range in.Listings {
			if l.Source == "" {
				l.Source = entity.SourceMercari
			}
			list[i] = service.ListingInput{Source: l.Source, Price: l.Price, URL: l.URL, Title: l.Title, ObservedAt: l.ObservedAt}
		}
		added, err := service.RecordListings(ctx, userID(ctx), in.ItemID, list, time.Now())
		if err != nil {
			return nil, recordListingsOutput{}, toolError(err)
		}
		return nil, recordListingsOutput{Added: added}, nil
	})
	return s
}

// NewHandler はセッションを持たない Streamable HTTP のハンドラー (Cloud Run が 0 台になっても動く)
func NewHandler() http.Handler {
	server := newServer()
	return mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true},
	)
}
