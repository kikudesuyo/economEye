package repository

import (
	"github.com/kikudesuyo/economEye/api/entity"
	"github.com/kikudesuyo/economEye/api/library"
	"gorm.io/gorm/clause"
)

// CreateListing は出品を追加する。同じ記録がすでにあれば何もせず false を返す
func CreateListing(db library.IDB, l *entity.Listing) (bool, error) {
	res := library.NewSession(db).Clauses(clause.OnConflict{DoNothing: true}).Create(l)
	if res.Error != nil {
		return false, handleDatabaseError(res.Error)
	}
	return res.RowsAffected == 1, nil
}

// FetchListingListByItemIDs は出品を確認日時の昇順で返す
func FetchListingListByItemIDs(db library.IDB, itemIDs []string) ([]entity.Listing, error) {
	var list []entity.Listing
	if len(itemIDs) == 0 {
		return list, nil
	}
	err := library.NewSession(db).Where("item_id IN ?", itemIDs).
		Order("observed_at, id").Find(&list).Error
	return list, handleDatabaseError(err)
}

// ExistsItemByName は ISBN が無い本の重複確認
func ExistsItemByName(db library.IDB, userID, name string) (bool, error) {
	var n int64
	err := library.NewSession(db).Model(&entity.Item{}).
		Where("user_id = ? AND jan_code IS NULL AND item_name = ?", userID, name).
		Count(&n).Error
	return n > 0, handleDatabaseError(err)
}
