package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/kikudesuyo/economEye/api/entity"
	"github.com/kikudesuyo/economEye/api/library"
	"github.com/kikudesuyo/economEye/api/repository"
	"github.com/kikudesuyo/economEye/api/xerror"
)

// UpdateInterval は Yahoo の「1 秒 1 リクエスト」に対する間隔
const UpdateInterval = 1100 * time.Millisecond

// PriceUpdateResult は価格更新の結果
type PriceUpdateResult struct {
	Total   int
	Updated int
	Failed  int
}

// UpdateAllPrices は date (日本時間の日) の価格がまだ無い商品を作成順に 1 件ずつ更新する。
// 何度実行しても同じ日の行は増えない。1 件の失敗では止めず、失敗は Failed に数える。
// ログに出すのは商品 ID だけ (URL と appid は出さない)。
func UpdateAllPrices(ctx context.Context, yahoo library.YahooLookup, date time.Time, interval time.Duration) (PriceUpdateResult, error) {
	var res PriceUpdateResult
	db := library.GetDB(ctx)
	items, err := repository.FetchItemListWithoutPrice(db, date)
	if err != nil {
		return res, err
	}
	res.Total = len(items)

	for i, item := range items {
		if i > 0 && interval > 0 {
			select {
			case <-ctx.Done():
				res.Failed += len(items) - i
				return res, ctx.Err()
			case <-time.After(interval):
			}
		}
		updated, err := updateItemPrice(ctx, db, yahoo, item, date)
		if err != nil {
			res.Failed++
			slog.Error("price update failed", "item_id", item.ID, "cause", xerror.Cause(err))
			continue
		}
		if updated {
			res.Updated++
		}
	}
	return res, nil
}

func updateItemPrice(ctx context.Context, db library.IDB, yahoo library.YahooLookup, item entity.Item, date time.Time) (bool, error) {
	hit, err := yahoo.Lookup(ctx, *item.JanCode, item.Condition)
	if err != nil {
		return false, xerror.UpstreamErr(err)
	}
	row := &entity.ItemPrice{ItemID: item.ID, PriceDate: date}
	url := ""
	if hit != nil {
		price := hit.Price
		row.Price = &price
		url = hit.URL
	}

	tx := repository.BeginTx(db)
	defer repository.RollbackTx(tx)
	inserted, err := repository.CreateItemPrice(tx, row)
	if err != nil {
		return false, err
	}
	if !inserted {
		return false, nil
	}
	// 該当なしの日は url を空にする
	if err := repository.UpdateItemURL(tx, item.ID, url); err != nil {
		return false, err
	}
	if err := repository.CommitTx(tx); err != nil {
		return false, err
	}
	return true, nil
}
