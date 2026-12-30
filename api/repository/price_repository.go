package repository

import (
	"github.com/kikudesuyo/economEye/api/entity"
	"github.com/kikudesuyo/economEye/api/library"
	"gorm.io/gorm/clause"
)

// CreateItemPrice は 1 日 1 行で価格を追加する。すでにある日は何もせず false を返す
func CreateItemPrice(db library.IDB, price *entity.ItemPrice) (bool, error) {
	res := library.NewSession(db).Clauses(clause.OnConflict{DoNothing: true}).Create(price)
	if res.Error != nil {
		return false, handleDatabaseError(res.Error)
	}
	return res.RowsAffected == 1, nil
}

// FetchItemPriceListByItemIDs は商品ごとの価格を日付の昇順で返す
func FetchItemPriceListByItemIDs(db library.IDB, itemIDs []string) ([]entity.ItemPrice, error) {
	var prices []entity.ItemPrice
	if len(itemIDs) == 0 {
		return prices, nil
	}
	err := library.NewSession(db).Where("item_id IN ?", itemIDs).
		Order("price_date, item_id").Find(&prices).Error
	return prices, handleDatabaseError(err)
}
