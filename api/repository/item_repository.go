package repository

import (
	"time"

	"github.com/kikudesuyo/economEye/api/entity"
	"github.com/kikudesuyo/economEye/api/library"
)

// CreateItem は商品を追加する。同じ (user, jan_code, condition) は DBDuplicateEntry
func CreateItem(db library.IDB, item *entity.Item) error {
	return handleDatabaseError(library.NewSession(db).Create(item).Error)
}

// GetItemByID は自分の商品を 1 件取得する
func GetItemByID(db library.IDB, userID, id string) (*entity.Item, error) {
	var item entity.Item
	err := library.NewSession(db).Where("id = ? AND user_id = ?", id, userID).Take(&item).Error
	if err != nil {
		return nil, handleDatabaseError(err)
	}
	return &item, nil
}

// FetchItemListByUserID は作成順の一覧
func FetchItemListByUserID(db library.IDB, userID string) ([]entity.Item, error) {
	var items []entity.Item
	err := library.NewSession(db).Where("user_id = ?", userID).Order("created_at, id").Find(&items).Error
	return items, handleDatabaseError(err)
}

// trackYahoo が同じ商品を数える (上限は別々)
func CountItemByUserID(db library.IDB, userID string, trackYahoo bool) (int64, error) {
	var n int64
	err := library.NewSession(db).Model(&entity.Item{}).Where("user_id = ? AND track_yahoo = ? AND purchased_at IS NULL", userID, trackYahoo).Count(&n).Error
	return n, handleDatabaseError(err)
}

func ExistsItem(db library.IDB, userID, janCode, condition string) (bool, error) {
	var n int64
	err := library.NewSession(db).Model(&entity.Item{}).
		Where("user_id = ? AND jan_code = ? AND condition = ?", userID, janCode, condition).
		Count(&n).Error
	return n > 0, handleDatabaseError(err)
}

// UpdateItemName は自分の商品の名前を変え、変えた行数を返す
func UpdateItemName(db library.IDB, userID, id, name string) (int64, error) {
	res := library.NewSession(db).Model(&entity.Item{}).
		Where("id = ? AND user_id = ?", id, userID).Update("item_name", name)
	return res.RowsAffected, handleDatabaseError(res.Error)
}

// UpdateItemURL は商品の URL を変える (価格更新)
func UpdateItemURL(db library.IDB, id, url string) error {
	return handleDatabaseError(library.NewSession(db).Model(&entity.Item{}).
		Where("id = ?", id).Update("url", url).Error)
}

// FetchItemListWithoutPrice は date の価格がまだ無い商品を作成順で返す
func FetchItemListWithoutPrice(db library.IDB, date time.Time) ([]entity.Item, error) {
	var items []entity.Item
	err := library.NewSession(db).
		Where("track_yahoo AND purchased_at IS NULL AND jan_code IS NOT NULL AND NOT EXISTS (SELECT 1 FROM item_prices p WHERE p.item_id = items.id AND p.price_date = ?)", date).
		Order("created_at, id").Find(&items).Error
	return items, handleDatabaseError(err)
}

// DeleteItem は自分の商品を消し、消した行数を返す。価格と出品は外部キーで一緒に消える
func DeleteItem(db library.IDB, userID, id string) (int64, error) {
	res := library.NewSession(db).Where("id = ? AND user_id = ?", id, userID).Delete(&entity.Item{})
	return res.RowsAffected, handleDatabaseError(res.Error)
}

// UpdateItemPurchasedAt は自分の商品の購入日時を変える。nil は未購入
func UpdateItemPurchasedAt(db library.IDB, userID, id string, at *time.Time) error {
	return handleDatabaseError(library.NewSession(db).Model(&entity.Item{}).
		Where("id = ? AND user_id = ?", id, userID).Update("purchased_at", at).Error)
}

// UpdateItemCheckedAt は出品を確認した日時を残す
func UpdateItemCheckedAt(db library.IDB, id string, at time.Time) error {
	return handleDatabaseError(library.NewSession(db).Model(&entity.Item{}).
		Where("id = ?", id).Update("checked_at", at).Error)
}

// UpdateItemTargetPrice は自分の商品の目標価格を変え、変えた行数を返す。nil は未設定
func UpdateItemTargetPrice(db library.IDB, userID, id string, price *int) (int64, error) {
	res := library.NewSession(db).Model(&entity.Item{}).
		Where("id = ? AND user_id = ?", id, userID).Update("target_price", price)
	return res.RowsAffected, handleDatabaseError(res.Error)
}
