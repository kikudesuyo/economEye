package mcpserver

import (
	"fmt"
	"testing"

	"github.com/kikudesuyo/economEye/api/entity"
)

func TestSummarize(t *testing.T) {
	v := func(n int) *int { return &n }
	b := entity.ItemResponse{Prices: []entity.PriceResponse{
		{Date: "2026/12/01", Value: v(500)}, {Date: "2026/12/02", Value: v(300)},
		{Date: "2026/12/03", Value: v(400)}, {Date: "2026/12/04"},
	}}
	for i := range 12 {
		b.Listings = append(b.Listings, entity.ListingResponse{Price: i, ObservedAt: fmt.Sprint(i)})
	}
	s := summarize(b)
	if *s.YahooLatest.Value != 400 || *s.YahooLowest.Value != 300 {
		t.Fatalf("%+v %+v", s.YahooLatest, s.YahooLowest)
	}
	if s.ListingCount != 12 || len(s.Listings) != 10 || s.Listings[0].Price != 11 {
		t.Fatalf("%+v", s)
	}
	if e := summarize(entity.ItemResponse{}); e.YahooLatest != nil || e.Listings == nil {
		t.Fatalf("%+v", e)
	}
}
