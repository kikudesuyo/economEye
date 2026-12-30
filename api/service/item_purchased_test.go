package service

import (
	"context"
	"testing"

	"github.com/kikudesuyo/economEye/api/entity"
	"github.com/kikudesuyo/economEye/api/xerror"
)

func TestSetPurchased(t *testing.T) {
	db, fake := setup(t)
	uid := newUser(t, db, "a@example.com")
	other := newUser(t, db, "b@example.com")
	ctx := context.Background()

	item, err := AddItem(ctx, uid, jan(1), "本", "used", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SetPurchased(ctx, other, item.ID, true, day); !xerror.Is(err, xerror.CodeItemNotFound) {
		t.Fatalf("他人の商品: %v", err)
	}
	got, err := SetPurchased(ctx, uid, item.ID, true, day)
	if err != nil || !got.Purchased {
		t.Fatalf("%+v %v", got, err)
	}
	in := []ListingInput{{Source: "mercari", Price: 100, URL: "https://example.com/1"}}
	if _, err := RecordListings(ctx, uid, item.ID, in, day); !xerror.Is(err, xerror.CodeItemPurchased) {
		t.Fatalf("記録: %v", err)
	}
	res, err := UpdateAllPrices(ctx, fake, day.AddDate(1, 0, 0), 0)
	if err != nil || res.Total != 0 {
		t.Fatalf("価格更新: %+v %v", res, err)
	}
	// 購入済みは上限に数えないので、戻すには空きが要る
	for i := 2; i < entity.ItemLimit+2; i++ {
		if _, err := AddItem(ctx, uid, jan(i), "n", "used", true); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := SetPurchased(ctx, uid, item.ID, false, day); !xerror.Is(err, xerror.CodeItemLimit) {
		t.Fatalf("上限: %v", err)
	}
}
