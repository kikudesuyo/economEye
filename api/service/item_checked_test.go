package service

import (
	"context"
	"testing"
)

func TestRecordNoListing(t *testing.T) {
	db, _ := setup(t)
	uid := newUser(t, db, "a@example.com")
	ctx := context.Background()

	item, err := AddItem(ctx, uid, "", "本", "used", false)
	if err != nil || item.CheckedAt != "" {
		t.Fatalf("%+v %v", item, err)
	}
	if n, err := RecordListings(ctx, uid, item.ID, nil, day); err != nil || n != 0 {
		t.Fatalf("%d %v", n, err)
	}
	list, err := FetchItemList(ctx, uid)
	if err != nil || list[0].CheckedAt == "" || len(list[0].Listings) != 0 {
		t.Fatalf("%+v %v", list, err)
	}
}
