package service

import (
	"context"
	"testing"

	"github.com/kikudesuyo/economEye/api/xerror"
)

func TestSetTargetPrice(t *testing.T) {
	db, _ := setup(t)
	uid := newUser(t, db, "a@example.com")
	other := newUser(t, db, "b@example.com")
	ctx := context.Background()

	item, err := AddItem(ctx, uid, jan(1), "本", "used", true)
	if err != nil {
		t.Fatal(err)
	}
	price := 800
	if _, err := SetTargetPrice(ctx, other, item.ID, &price); !xerror.Is(err, xerror.CodeItemNotFound) {
		t.Fatalf("他人の商品: %v", err)
	}
	for _, bad := range []int{0, -1, 100_000_001} {
		if _, err := SetTargetPrice(ctx, uid, item.ID, &bad); !xerror.Is(err, xerror.CodeInvalidInput) {
			t.Fatalf("%d: %v", bad, err)
		}
	}
	if _, err := SetTargetPrice(ctx, uid, item.ID, &price); err != nil {
		t.Fatal(err)
	}
	list, err := FetchItemList(ctx, uid)
	if err != nil || list[0].TargetPrice == nil || *list[0].TargetPrice != 800 {
		t.Fatalf("一覧: %+v %v", list, err)
	}
	got, err := SetTargetPrice(ctx, uid, item.ID, nil)
	if err != nil || got.TargetPrice != nil {
		t.Fatalf("未設定に戻す: %+v %v", got, err)
	}
}
