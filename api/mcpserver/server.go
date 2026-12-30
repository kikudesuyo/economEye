// Package mcpserver は AI クライアント向けのリモート MCP。できるのは本の一覧、登録、出品の記録だけ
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
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type listBooksInput struct{}

type listBooksOutput struct {
	Books []bookSummary `json:"books"`
}

// maxListingsPerBook は一覧で返す出品の数。日ごとの価格を全部返すと AI が読めない大きさになる
const maxListingsPerBook = 10

type bookSummary struct {
	ID           string                   `json:"id"`
	Title        string                   `json:"title"`
	ISBN         string                   `json:"isbn"`
	Condition    string                   `json:"condition"`
	YahooLatest  *entity.PriceResponse    `json:"yahoo_latest,omitempty" jsonschema:"Yahoo ショッピングの直近の最安値"`
	YahooLowest  *entity.PriceResponse    `json:"yahoo_lowest,omitempty" jsonschema:"記録した中でいちばん安かった日"`
	ListingCount int                      `json:"listing_count"`
	Listings     []entity.ListingResponse `json:"listings" jsonschema:"新しいものから最大10件"`
}

func summarize(b entity.ItemResponse) bookSummary {
	s := bookSummary{
		ID: b.ID, Title: b.ItemName, ISBN: b.JanCode, Condition: b.Condition,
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
	for i := len(b.Listings) - 1; i >= 0 && len(s.Listings) < maxListingsPerBook; i-- {
		s.Listings = append(s.Listings, b.Listings[i])
	}
	return s
}

type addBookInput struct {
	Title     string `json:"title" jsonschema:"本の名前"`
	ISBN      string `json:"isbn,omitempty" jsonschema:"13桁のISBN。分からなければ省略"`
	Condition string `json:"condition,omitempty" jsonschema:"new, used, both のいずれか。省略時は used"`
}

type listingInput struct {
	Price      int    `json:"price" jsonschema:"価格(円)"`
	URL        string `json:"url" jsonschema:"出品ページの https URL"`
	Title      string `json:"title,omitempty" jsonschema:"出品のタイトル"`
	Source     string `json:"source,omitempty" jsonschema:"販売元。mercari, rakuma, yahoo_auction, amazon, rakuten, bookoff, surugaya など。省略時は mercari"`
	ObservedAt string `json:"observed_at,omitempty" jsonschema:"価格を確認した日時。RFC3339 か YYYY-MM-DD。省略時は現在。過去に調べた価格は当時の日時を指定する"`
}

type recordListingsInput struct {
	BookID   string         `json:"book_id" jsonschema:"list_books が返す id"`
	Listings []listingInput `json:"listings" jsonschema:"記録する出品。1回50件まで"`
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

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_books",
		Description: "登録している本の一覧。本ごとの Yahoo ショッピングの直近と過去最安の価格、新しい出品を返す",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ listBooksInput) (*mcp.CallToolResult, listBooksOutput, error) {
		books, err := service.FetchItemList(ctx, userID(ctx))
		if err != nil {
			return nil, listBooksOutput{}, toolError(err)
		}
		out := make([]bookSummary, len(books))
		for i, b := range books {
			out[i] = summarize(b)
		}
		return nil, listBooksOutput{Books: out}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "add_book",
		Description: "価格を追う本を登録する",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in addBookInput) (*mcp.CallToolResult, bookSummary, error) {
		if in.Condition == "" {
			in.Condition = entity.ConditionUsed
		}
		book, err := service.AddBook(ctx, userID(ctx), in.ISBN, in.Title, in.Condition)
		if err != nil {
			return nil, bookSummary{}, toolError(err)
		}
		return nil, summarize(*book), nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "record_listings",
		Description: "メルカリ、ラクマ、Amazon、ブックオフなどで見つけた出品の価格とリンクを本に記録する。同じ記録は重複して追加されない",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in recordListingsInput) (*mcp.CallToolResult, recordListingsOutput, error) {
		list := make([]service.ListingInput, len(in.Listings))
		for i, l := range in.Listings {
			if l.Source == "" {
				l.Source = entity.SourceMercari
			}
			list[i] = service.ListingInput{Source: l.Source, Price: l.Price, URL: l.URL, Title: l.Title, ObservedAt: l.ObservedAt}
		}
		added, err := service.RecordListings(ctx, userID(ctx), in.BookID, list, time.Now())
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
