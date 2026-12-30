package service

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/kikudesuyo/economEye/api/entity"
	"github.com/kikudesuyo/economEye/api/library"
	"github.com/kikudesuyo/economEye/api/xerror"
)

func TestCreateItemAndList(t *testing.T) {
	db, _ := setup(t)
	uid := newUser(t, db, "a@example.com")

	item, err := postItem(t, uid, jan(1), "new")
	if err != nil {
		t.Fatal(err)
	}
	if item.JanCode != jan(1) || item.Condition != "new" || item.URL == "" || item.ImageURL == "" {
		t.Fatalf("item = %+v", item)
	}
	if len(item.Prices) != 1 || item.Prices[0].Value == nil || *item.Prices[0].Value != 1000 {
		t.Fatalf("prices = %+v", item.Prices)
	}
	wantDate := library.FormatDate(library.TodayJST(timeNow()))
	if item.Prices[0].Date != wantDate {
		t.Fatalf("date = %s want %s", item.Prices[0].Date, wantDate)
	}

	if _, err := postItem(t, uid, jan(2), "both"); err != nil {
		t.Fatal(err)
	}
	list, err := FetchItemList(context.Background(), uid)
	if err != nil || len(list) != 2 {
		t.Fatalf("list = %v %v", list, err)
	}
	if list[0].JanCode != jan(1) || list[1].JanCode != jan(2) {
		t.Fatal("not in creation order")
	}

	// 他のユーザーには見えない
	other := newUser(t, db, "b@example.com")
	list, _ = FetchItemList(context.Background(), other)
	if len(list) != 0 {
		t.Fatal("other user's items visible")
	}
}

func TestCreateItemDuplicate(t *testing.T) {
	db, fake := setup(t)
	uid := newUser(t, db, "a@example.com")
	if _, err := postItem(t, uid, jan(1), "new"); err != nil {
		t.Fatal(err)
	}
	before := fake.CallCount()
	_, err := postItem(t, uid, jan(1), "new")
	if !xerror.Is(err, xerror.CodeDuplicateItem) {
		t.Fatalf("err = %v", err)
	}
	if fake.CallCount() != before {
		t.Fatal("yahoo called before duplicate check")
	}
	// 状態が違えば別の商品
	if _, err := postItem(t, uid, jan(1), "used"); err != nil {
		t.Fatal(err)
	}
	// 別ユーザーなら同じ商品も登録できる
	other := newUser(t, db, "b@example.com")
	if _, err := postItem(t, other, jan(1), "new"); err != nil {
		t.Fatal(err)
	}
}

func TestCreateItemLimit(t *testing.T) {
	db, fake := setup(t)
	uid := newUser(t, db, "a@example.com")
	for i := 0; i < entity.ItemLimit; i++ {
		if _, err := postItem(t, uid, jan(i), "new"); err != nil {
			t.Fatalf("item %d: %v", i, err)
		}
	}
	before := fake.CallCount()
	_, err := postItem(t, uid, jan(1000), "new")
	if !xerror.Is(err, xerror.CodeItemLimit) {
		t.Fatalf("err = %v", err)
	}
	if fake.CallCount() != before {
		t.Fatal("yahoo called before limit check")
	}
	// 重複は 30 件上限より先に判定する
	_, err = postItem(t, uid, jan(0), "new")
	if !xerror.Is(err, xerror.CodeDuplicateItem) {
		t.Fatalf("duplicate at limit: err = %v", err)
	}
}

func TestCreateItemConcurrentLimit(t *testing.T) {
	db, _ := setup(t)
	uid := newUser(t, db, "a@example.com")
	for i := 0; i < entity.ItemLimit-2; i++ {
		if _, err := postItem(t, uid, jan(i), "new"); err != nil {
			t.Fatal(err)
		}
	}
	var wg sync.WaitGroup
	results := make([]error, 8)
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, results[i] = postItem(t, uid, jan(500+i), "new")
		}()
	}
	wg.Wait()
	ok, limited := 0, 0
	for _, err := range results {
		switch {
		case err == nil:
			ok++
		case xerror.Is(err, xerror.CodeItemLimit):
			limited++
		default:
			t.Fatalf("unexpected: %v", err)
		}
	}
	if ok != 2 || limited != 6 {
		t.Fatalf("ok=%d limited=%d", ok, limited)
	}
	var n int64
	db.Model(&entity.Item{}).Where("user_id = ?", uid).Count(&n)
	if n != entity.ItemLimit {
		t.Fatalf("count = %d", n)
	}
}

func TestCreateItemConcurrentDuplicate(t *testing.T) {
	db, _ := setup(t)
	uid := newUser(t, db, "a@example.com")
	var wg sync.WaitGroup
	results := make([]error, 5)
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, results[i] = postItem(t, uid, jan(1), "new")
		}()
	}
	wg.Wait()
	ok := 0
	for _, err := range results {
		if err == nil {
			ok++
		} else if !xerror.Is(err, xerror.CodeDuplicateItem) {
			t.Fatalf("unexpected: %v", err)
		}
	}
	if ok != 1 {
		t.Fatalf("ok = %d", ok)
	}
}

func TestCreateItemYahooResults(t *testing.T) {
	db, fake := setup(t)
	uid := newUser(t, db, "a@example.com")

	fake.Func = func(string, string) (*library.YahooHit, error) { return nil, nil }
	if _, err := postItem(t, uid, jan(1), "new"); !xerror.Is(err, xerror.CodeItemNotFound) {
		t.Fatalf("no hit: err = %v", err)
	}
	fake.Func = func(string, string) (*library.YahooHit, error) { return nil, errors.New("boom") }
	if _, err := postItem(t, uid, jan(1), "new"); !xerror.Is(err, xerror.CodeUpstream) {
		t.Fatalf("upstream: err = %v", err)
	}
	var n int64
	db.Model(&entity.Item{}).Count(&n)
	if n != 0 {
		t.Fatal("item created despite yahoo failure")
	}
}

func TestCreateItemUnknownUser(t *testing.T) {
	setup(t)
	_, err := postItem(t, "00000000-0000-0000-0000-000000000000", jan(1), "new")
	if !xerror.Is(err, xerror.CodeUnauthorized) {
		t.Fatalf("err = %v", err)
	}
}

func TestUpdateItemName(t *testing.T) {
	db, _ := setup(t)
	uid := newUser(t, db, "a@example.com")
	other := newUser(t, db, "b@example.com")
	item, _ := postItem(t, uid, jan(1), "new")

	got, err := UpdateItemName(context.Background(), uid, item.ID, &entity.PatchItemRequest{ItemName: "renamed"})
	if err != nil || got.ItemName != "renamed" || len(got.Prices) != 1 {
		t.Fatalf("got %+v %v", got, err)
	}
	// 他人の商品
	_, err = UpdateItemName(context.Background(), other, item.ID, &entity.PatchItemRequest{ItemName: "x"})
	if !xerror.Is(err, xerror.CodeItemNotFound) {
		t.Fatalf("other user: err = %v", err)
	}
	// 存在しない ID と UUID 形式でない ID
	for _, id := range []string{"00000000-0000-0000-0000-000000000000", "abc", "' OR 1=1 --"} {
		_, err = UpdateItemName(context.Background(), uid, id, &entity.PatchItemRequest{ItemName: "x"})
		if !xerror.Is(err, xerror.CodeItemNotFound) {
			t.Fatalf("id %q: err = %v", id, err)
		}
	}
}
