package service

import (
	"context"
	"testing"
	"time"

	"github.com/kikudesuyo/economEye/api/entity"
	"github.com/kikudesuyo/economEye/api/xerror"
)

func TestRecordListings(t *testing.T) {
	db, _ := setup(t)
	uid, other := newUser(t, db, "a@example.com"), newUser(t, db, "b@example.com")
	ctx := context.Background()
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	book, err := AddItem(ctx, uid, "", "本", "used", false)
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

func TestAddItem(t *testing.T) {
	db, fake := setup(t)
	uid := newUser(t, db, "a@example.com")
	ctx := context.Background()

	if _, err := AddItem(ctx, uid, "", "本", "used", false); err != nil {
		t.Fatal(err)
	}
	if _, err := AddItem(ctx, uid, "", " 本 ", "used", false); !xerror.Is(err, xerror.CodeDuplicateItem) {
		t.Fatalf("重複: %v", err)
	}
	if _, err := AddItem(ctx, uid, "", "別", "used", true); !xerror.Is(err, xerror.CodeInvalidInput) {
		t.Fatalf("Yahoo は ISBN が必須: %v", err)
	}
	got, err := AddItem(ctx, uid, jan(1), "別の本", "used", false)
	if err != nil || got.TrackYahoo || fake.CallCount() != 0 {
		t.Fatalf("%+v %v", got, err)
	}
	// 上限は Yahoo と別々に数える
	for i := 2; i < entity.ItemLimit; i++ {
		if _, err := AddItem(ctx, uid, jan(i), "n", "used", false); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := AddItem(ctx, uid, jan(99), "n", "used", false); !xerror.Is(err, xerror.CodeItemLimit) {
		t.Fatalf("上限: %v", err)
	}
	got, err = AddItem(ctx, uid, jan(100), "yahoo", "used", true)
	if err != nil || !got.TrackYahoo {
		t.Fatalf("%+v %v", got, err)
	}
	// 価格更新は Yahoo の商品だけ
	res, err := UpdateAllPrices(ctx, fake, day.AddDate(1, 0, 0), 0)
	if err != nil || res.Total != 1 {
		t.Fatalf("%+v %v", res, err)
	}
}
