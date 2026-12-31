package service

import (
	"context"
	"errors"
	"regexp"
	"time"

	"github.com/kikudesuyo/economEye/api/entity"
	"github.com/kikudesuyo/economEye/api/library"
	"github.com/kikudesuyo/economEye/api/repository"
	"github.com/kikudesuyo/economEye/api/xerror"
)

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// FetchItemList は自分の商品を作成順で返す
func FetchItemList(ctx context.Context, userID string) ([]entity.ItemResponse, error) {
	db := library.GetDB(ctx)
	items, err := repository.FetchItemListByUserID(db, userID)
	if err != nil {
		return nil, err
	}
	return buildItemResponseList(db, items)
}

// CreateItem は商品を登録する。重複と上限は Yahoo を呼ぶ前と、登録のトランザクション内で確認する
func CreateItem(ctx context.Context, userID string, req *entity.PostItemRequest) (*entity.ItemResponse, error) {
	db := library.GetDB(ctx)
	if err := checkRegistrable(db, userID, req); err != nil {
		return nil, err
	}

	yahoo := library.GetYahoo()
	if yahoo == nil {
		return nil, xerror.UnknownServerErr(errors.New("yahoo client is not initialized"))
	}
	hit, err := yahoo.Lookup(ctx, req.JanCode, req.Condition)
	if err != nil {
		return nil, xerror.UpstreamErr(err)
	}
	if hit == nil {
		return nil, xerror.ItemNotFoundErr()
	}

	tx := repository.BeginTx(db)
	defer repository.RollbackTx(tx)
	// 同時登録で上限超過や重複が起きないよう、ユーザー行をロックして調べ直す
	if err := repository.LockUserByID(tx, userID); err != nil {
		if xerror.Is(err, xerror.CodeDBRecordNotFound) {
			return nil, xerror.UnauthorizedErr(errors.New("user not found"))
		}
		return nil, err
	}
	if err := checkRegistrable(tx, userID, req); err != nil {
		return nil, err
	}
	item := &entity.Item{
		UserID:     userID,
		JanCode:    &req.JanCode,
		ItemName:   req.ItemName,
		Condition:  req.Condition,
		ImageURL:   hit.ImageURL,
		URL:        hit.URL,
		TrackYahoo: true,
	}
	if err := repository.CreateItem(tx, item); err != nil {
		if xerror.Is(err, xerror.CodeDBDuplicateEntry) {
			return nil, xerror.DuplicateItemErr()
		}
		return nil, err
	}
	price := hit.Price
	if _, err := repository.CreateItemPrice(tx, &entity.ItemPrice{
		ItemID:    item.ID,
		PriceDate: library.TodayJST(time.Now()),
		Price:     &price,
	}); err != nil {
		return nil, err
	}
	// コミット後に失敗して「作成済みなのに 500」とならないよう、レスポンスはコミット前に組み立てる
	resp, err := buildItemResponse(tx, item)
	if err != nil {
		return nil, err
	}
	if err := repository.CommitTx(tx); err != nil {
		return nil, err
	}
	return resp, nil
}

// checkRegistrable は重複 (先) と 30 件上限を確認する
func checkRegistrable(db library.IDB, userID string, req *entity.PostItemRequest) error {
	dup, err := repository.ExistsItem(db, userID, req.JanCode, req.Condition)
	if err != nil {
		return err
	}
	if dup {
		return xerror.DuplicateItemErr()
	}
	n, err := repository.CountItemByUserID(db, userID, true)
	if err != nil {
		return err
	}
	if n >= entity.ItemLimit {
		return xerror.ItemLimitErr()
	}
	return nil
}

// UpdateItemName は自分の商品の名前を変える。他人の商品や不正な ID は item_not_found
func UpdateItemName(ctx context.Context, userID, id string, req *entity.PatchItemRequest) (*entity.ItemResponse, error) {
	if !uuidRe.MatchString(id) {
		return nil, xerror.ItemNotFoundErr()
	}
	db := library.GetDB(ctx)
	rows, err := repository.UpdateItemName(db, userID, id, req.ItemName)
	if err != nil {
		return nil, err
	}
	if rows == 0 {
		return nil, xerror.ItemNotFoundErr()
	}
	item, err := repository.GetItemByID(db, userID, id)
	if err != nil {
		if xerror.Is(err, xerror.CodeDBRecordNotFound) {
			return nil, xerror.ItemNotFoundErr()
		}
		return nil, err
	}
	return buildItemResponse(db, item)
}

// SetTargetPrice は目標価格を変える。nil は未設定に戻す。他人の商品や不正な ID は item_not_found
func SetTargetPrice(ctx context.Context, userID, id string, price *int) (*entity.ItemResponse, error) {
	if !uuidRe.MatchString(id) {
		return nil, xerror.ItemNotFoundErr()
	}
	if price != nil {
		if err := entity.ValidateTargetPrice(*price); err != nil {
			return nil, err
		}
	}
	db := library.GetDB(ctx)
	rows, err := repository.UpdateItemTargetPrice(db, userID, id, price)
	if err != nil {
		return nil, err
	}
	if rows == 0 {
		return nil, xerror.ItemNotFoundErr()
	}
	item, err := repository.GetItemByID(db, userID, id)
	if err != nil {
		if xerror.Is(err, xerror.CodeDBRecordNotFound) {
			return nil, xerror.ItemNotFoundErr()
		}
		return nil, err
	}
	return buildItemResponse(db, item)
}

// DeleteItem は自分の商品を削除する。他人の商品や不正な ID は item_not_found
func DeleteItem(ctx context.Context, userID, id string) error {
	if !uuidRe.MatchString(id) {
		return xerror.ItemNotFoundErr()
	}
	rows, err := repository.DeleteItem(library.GetDB(ctx), userID, id)
	if err != nil {
		return err
	}
	if rows == 0 {
		return xerror.ItemNotFoundErr()
	}
	return nil
}

// SetPurchased は購入済みにする、または戻す。戻すと上限に数えるので空きが必要
func SetPurchased(ctx context.Context, userID, id string, purchased bool, now time.Time) (*entity.ItemResponse, error) {
	if !uuidRe.MatchString(id) {
		return nil, xerror.ItemNotFoundErr()
	}
	tx := repository.BeginTx(library.GetDB(ctx))
	defer repository.RollbackTx(tx)
	if err := repository.LockUserByID(tx, userID); err != nil {
		return nil, err
	}
	item, err := repository.GetItemByID(tx, userID, id)
	if err != nil {
		if xerror.Is(err, xerror.CodeDBRecordNotFound) {
			return nil, xerror.ItemNotFoundErr()
		}
		return nil, err
	}
	// 同じ状態への変更は何もしない
	if purchased != (item.PurchasedAt != nil) {
		if purchased {
			item.PurchasedAt = &now
		} else {
			n, err := repository.CountItemByUserID(tx, userID, item.TrackYahoo)
			if err != nil {
				return nil, err
			}
			if n >= entity.ItemLimit {
				return nil, xerror.ItemLimitErr()
			}
			item.PurchasedAt = nil
		}
		if err := repository.UpdateItemPurchasedAt(tx, userID, id, item.PurchasedAt); err != nil {
			return nil, err
		}
	}
	resp, err := buildItemResponse(tx, item)
	if err != nil {
		return nil, err
	}
	if err := repository.CommitTx(tx); err != nil {
		return nil, err
	}
	return resp, nil
}

func buildItemResponse(db library.IDB, item *entity.Item) (*entity.ItemResponse, error) {
	list, err := buildItemResponseList(db, []entity.Item{*item})
	if err != nil {
		return nil, err
	}
	return &list[0], nil
}

func buildItemResponseList(db library.IDB, items []entity.Item) ([]entity.ItemResponse, error) {
	ids := make([]string, len(items))
	for i, it := range items {
		ids[i] = it.ID
	}
	prices, err := repository.FetchItemPriceListByItemIDs(db, ids)
	if err != nil {
		return nil, err
	}
	byItem := make(map[string][]entity.PriceResponse, len(items))
	for _, p := range prices {
		byItem[p.ItemID] = append(byItem[p.ItemID], entity.PriceResponse{
			Date:  library.FormatDate(p.PriceDate),
			Value: p.Price,
		})
	}
	listings, err := repository.FetchListingListByItemIDs(db, ids)
	if err != nil {
		return nil, err
	}
	listingsByItem := make(map[string][]entity.ListingResponse, len(items))
	for _, l := range listings {
		listingsByItem[l.ItemID] = append(listingsByItem[l.ItemID], entity.ListingResponse{
			Source: l.Source, Price: l.Price, URL: l.URL, Title: l.Title,
			ObservedAt: l.ObservedAt.In(library.JST).Format(time.RFC3339),
		})
	}
	out := make([]entity.ItemResponse, len(items))
	for i, it := range items {
		ps := byItem[it.ID]
		if ps == nil {
			ps = []entity.PriceResponse{}
		}
		ls := listingsByItem[it.ID]
		if ls == nil {
			ls = []entity.ListingResponse{}
		}
		janCode := ""
		if it.JanCode != nil {
			janCode = *it.JanCode
		}
		checkedAt := ""
		if it.CheckedAt != nil {
			checkedAt = it.CheckedAt.In(library.JST).Format(time.RFC3339)
		}
		out[i] = entity.ItemResponse{
			CheckedAt: checkedAt, TargetPrice: it.TargetPrice,
			ID: it.ID, JanCode: janCode, ItemName: it.ItemName, Condition: it.Condition, TrackYahoo: it.TrackYahoo, Purchased: it.PurchasedAt != nil,
			ImageURL: it.ImageURL, URL: it.URL, Prices: ps, Listings: ls,
		}
	}
	return out, nil
}
