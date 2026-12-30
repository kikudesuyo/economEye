package mcpserver

import (
	"fmt"
	"testing"

	"github.com/kikudesuyo/economEye/api/entity"
)

func TestSummarize(t *testing.T) {
	var b entity.ItemResponse
	for i := range 12 {
		b.Listings = append(b.Listings, entity.ListingResponse{Price: i, ObservedAt: fmt.Sprint(i)})
	}
	s := summarize(b)
	if s.ListingCount != 12 || len(s.Listings) != 10 || s.Listings[0].Price != 11 {
		t.Fatalf("%+v", s)
	}
	if e := summarize(entity.ItemResponse{}); e.Listings == nil {
		t.Fatalf("%+v", e)
	}
}
