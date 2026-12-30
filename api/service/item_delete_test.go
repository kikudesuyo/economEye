package service

import (
	"context"
	"testing"

	"github.com/kikudesuyo/economEye/api/xerror"
)

func TestDeleteItem(t *testing.T) {
	db, _ := setup(t)
	uid := newUser(t, db, "a@example.com")
	other := newUser(t, db, "b@example.com")
	ctx := context.Background()

	item, err := AddItem(ctx, uid, "", "本", "used", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RecordListings(ctx, uid, item.ID, []ListingInput{{Source: "mercari", Price: 100, URL: "https://example.com/1"}}, day); err != nil {
		t.Fatal(err)
	}
	if err := DeleteItem(ctx, other, item.ID); !xerror.Is(err, xerror.CodeItemNotFound) {
		t.Fatalf("他人の商品: %v", err)
	}
	if err := DeleteItem(ctx, uid, item.ID); err != nil {
		t.Fatal(err)
	}
	list, err := FetchItemList(ctx, uid)
	if err != nil || len(list) != 0 {
		t.Fatalf("%+v %v", list, err)
	}
	if err := DeleteItem(ctx, uid, item.ID); !xerror.Is(err, xerror.CodeItemNotFound) {
		t.Fatalf("2 回目: %v", err)
	}
}
