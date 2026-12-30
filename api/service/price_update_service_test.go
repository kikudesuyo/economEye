package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/kikudesuyo/economEye/api/entity"
	"github.com/kikudesuyo/economEye/api/library"
	"github.com/kikudesuyo/economEye/api/testutil"
	"gorm.io/gorm"
)

func ptr(s string) *string { return &s }

func seedItems(t *testing.T, db *gorm.DB, uid string, n int) []entity.Item {
	t.Helper()
	items := make([]entity.Item, n)
	for i := range items {
		items[i] = entity.Item{UserID: uid, JanCode: ptr(jan(i + 1)), ItemName: "n", Condition: "new", URL: "old-url", TrackYahoo: true}
		if err := db.Create(&items[i]).Error; err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Millisecond) // created_at を分ける
	}
	return items
}

func priceRows(t *testing.T, db *gorm.DB, itemID string) []entity.ItemPrice {
	t.Helper()
	var rows []entity.ItemPrice
	if err := db.Where("item_id = ?", itemID).Order("price_date").Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	return rows
}

var day = time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)

func TestUpdateAllPricesIdempotent(t *testing.T) {
	db, fake := setup(t)
	uid := newUser(t, db, "a@example.com")
	items := seedItems(t, db, uid, 3)
	fake.Func = testutil.FixedHit(500)
	ctx := context.Background()

	res, err := UpdateAllPrices(ctx, fake, day, 0)
	if err != nil || res.Total != 3 || res.Updated != 3 || res.Failed != 0 {
		t.Fatalf("first: %+v %v", res, err)
	}
	// 2 回目は対象なし。Yahoo も呼ばない
	calls := fake.CallCount()
	res, err = UpdateAllPrices(ctx, fake, day, 0)
	if err != nil || res.Total != 0 || res.Updated != 0 {
		t.Fatalf("second: %+v %v", res, err)
	}
	if fake.CallCount() != calls {
		t.Fatal("yahoo called again for the same day")
	}
	for _, it := range items {
		rows := priceRows(t, db, it.ID)
		if len(rows) != 1 || rows[0].Price == nil || *rows[0].Price != 500 {
			t.Fatalf("rows = %+v", rows)
		}
		var got entity.Item
		db.Take(&got, "id = ?", it.ID)
		if got.URL != "https://example.test/item/"+*it.JanCode {
			t.Fatalf("url = %q", got.URL)
		}
	}

	// 翌日は 1 行増える
	next := day.AddDate(0, 0, 1)
	res, _ = UpdateAllPrices(ctx, fake, next, 0)
	if res.Updated != 3 {
		t.Fatalf("next day: %+v", res)
	}
	if rows := priceRows(t, db, items[0].ID); len(rows) != 2 {
		t.Fatalf("rows = %d", len(rows))
	}
}

func TestUpdateAllPricesPartialFailure(t *testing.T) {
	db, fake := setup(t)
	uid := newUser(t, db, "a@example.com")
	items := seedItems(t, db, uid, 4)
	failJan := *items[1].JanCode
	noHitJan := *items[2].JanCode
	fake.Func = func(janCode, cond string) (*library.YahooHit, error) {
		switch janCode {
		case failJan:
			return nil, errors.New("boom")
		case noHitJan:
			return nil, nil
		}
		return testutil.FixedHit(700)(janCode, cond)
	}
	ctx := context.Background()

	res, err := UpdateAllPrices(ctx, fake, day, 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 4 || res.Updated != 3 || res.Failed != 1 {
		t.Fatalf("res = %+v", res)
	}
	// 失敗した商品は行が無い (残りは処理されている)
	if rows := priceRows(t, db, items[1].ID); len(rows) != 0 {
		t.Fatalf("failed item has rows: %+v", rows)
	}
	if rows := priceRows(t, db, items[3].ID); len(rows) != 1 {
		t.Fatal("item after failure was skipped")
	}
	// 該当なしは price NULL、url は空
	rows := priceRows(t, db, items[2].ID)
	if len(rows) != 1 || rows[0].Price != nil {
		t.Fatalf("no-hit rows = %+v", rows)
	}
	var noHit entity.Item
	db.Take(&noHit, "id = ?", items[2].ID)
	if noHit.URL != "" {
		t.Fatalf("no-hit url = %q", noHit.URL)
	}

	// 再実行すると失敗した 1 件だけが対象
	fake.Func = testutil.FixedHit(800)
	res, _ = UpdateAllPrices(ctx, fake, day, 0)
	if res.Total != 1 || res.Updated != 1 || res.Failed != 0 {
		t.Fatalf("rerun = %+v", res)
	}
	if rows := priceRows(t, db, items[1].ID); len(rows) != 1 || *rows[0].Price != 800 {
		t.Fatalf("rows = %+v", rows)
	}
}

func TestUpdateAllPricesInterval(t *testing.T) {
	db, fake := setup(t)
	uid := newUser(t, db, "a@example.com")
	seedItems(t, db, uid, 3)
	start := time.Now()
	res, _ := UpdateAllPrices(context.Background(), fake, day, 50*time.Millisecond)
	if res.Updated != 3 {
		t.Fatalf("res = %+v", res)
	}
	// 3 件なら間隔は 2 回
	if d := time.Since(start); d < 100*time.Millisecond {
		t.Fatalf("elapsed %v, interval not applied", d)
	}
}

func TestUpdateAllPricesCanceled(t *testing.T) {
	db, fake := setup(t)
	uid := newUser(t, db, "a@example.com")
	seedItems(t, db, uid, 3)
	ctx, cancel := context.WithCancel(context.Background())
	fake.Func = func(janCode, cond string) (*library.YahooHit, error) {
		cancel()
		return testutil.FixedHit(1)(janCode, cond)
	}
	res, err := UpdateAllPrices(ctx, fake, day, time.Hour)
	if err == nil {
		t.Fatal("expected cancel error")
	}
	if res.Failed == 0 {
		t.Fatalf("res = %+v", res)
	}
}

func TestUpdateAllPricesAlreadyInsertedByOthers(t *testing.T) {
	// 取得後に別プロセスが同じ日の行を入れた場合は、重複させず updated に数えない
	db, fake := setup(t)
	uid := newUser(t, db, "a@example.com")
	items := seedItems(t, db, uid, 1)
	fake.Func = func(janCode, cond string) (*library.YahooHit, error) {
		p := 1
		db.Create(&entity.ItemPrice{ItemID: items[0].ID, PriceDate: day, Price: &p})
		return testutil.FixedHit(2)(janCode, cond)
	}
	res, err := UpdateAllPrices(context.Background(), fake, day, 0)
	if err != nil || res.Updated != 0 || res.Failed != 0 {
		t.Fatalf("res = %+v %v", res, err)
	}
	rows := priceRows(t, db, items[0].ID)
	if len(rows) != 1 || *rows[0].Price != 1 {
		t.Fatalf("rows = %+v", rows)
	}
}
