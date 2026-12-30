package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/kikudesuyo/economEye/api/library"
	"github.com/kikudesuyo/economEye/api/testutil"
	"github.com/kikudesuyo/economEye/api/xerror"
)

func TestRecordListings(t *testing.T) {
	db, _ := setup(t)
	uid, other := newUser(t, db, "a@example.com"), newUser(t, db, "b@example.com")
	ctx := context.Background()
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	book, err := AddBook(ctx, uid, "", "本", "used")
	if err != nil {
		t.Fatal(err)
	}
	ok := ListingInput{Source: "mercari", Price: 900, URL: "https://jp.mercari.com/item/m1", ObservedAt: "2026-12-01"}

	added, err := RecordListings(ctx, uid, book.ID, []ListingInput{ok, ok}, now)
	if err != nil || added != 1 {
		t.Fatalf("added=%d err=%v", added, err)
	}
	items, err := FetchItemList(ctx, uid)
	if err != nil || len(items[0].Listings) != 1 || items[0].Listings[0].ObservedAt != "2026-12-01T00:00:00+09:00" {
		t.Fatalf("%+v %v", items, err)
	}

	if _, err := RecordListings(ctx, other, book.ID, []ListingInput{ok}, now); !xerror.Is(err, xerror.CodeItemNotFound) {
		t.Fatalf("他人の本に記録できた: %v", err)
	}
	for _, bad := range []ListingInput{
		{Source: "mercari", Price: 1, URL: "javascript:alert(1)"},
		{Source: "mercari", Price: 1, URL: "http://example.test/"},
		{Source: "Bad Source", Price: 1, URL: "https://example.test/"},
		{Source: "mercari", Price: -1, URL: "https://example.test/"},
		{Source: "mercari", Price: 1, URL: "https://example.test/", ObservedAt: "2030-01-01"},
	} {
		if _, err := RecordListings(ctx, uid, book.ID, []ListingInput{bad}, now); !xerror.Is(err, xerror.CodeInvalidInput) {
			t.Fatalf("%+v: %v", bad, err)
		}
	}
}

func TestAddBook(t *testing.T) {
	db, fake := setup(t)
	uid := newUser(t, db, "a@example.com")
	ctx := context.Background()

	if _, err := AddBook(ctx, uid, "", "本", "used"); err != nil {
		t.Fatal(err)
	}
	if _, err := AddBook(ctx, uid, "", " 本 ", "used"); !xerror.Is(err, xerror.CodeDuplicateItem) {
		t.Fatalf("重複: %v", err)
	}
	fake.Func = func(string, string) (*library.YahooHit, error) { return nil, errors.New("down") }
	got, err := AddBook(ctx, uid, jan(1), "別の本", "used")
	if err != nil || len(got.Prices) != 0 {
		t.Fatalf("%+v %v", got, err)
	}
	// ISBN が無い本は価格更新の対象外
	fake.Func = testutil.FixedHit(100)
	res, err := UpdateAllPrices(ctx, fake, day, 0)
	if err != nil || res.Total != 1 {
		t.Fatalf("%+v %v", res, err)
	}
}
