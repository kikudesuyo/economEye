package repository

import (
	"github.com/kikudesuyo/economEye/api/entity"
	"github.com/kikudesuyo/economEye/api/library"
	"gorm.io/gorm/clause"
)

// CreateUser はユーザーを追加する。メール重複は DBDuplicateEntry
func CreateUser(db library.IDB, user *entity.User) error {
	return handleDatabaseError(library.NewSession(db).Create(user).Error)
}

func GetUserByEmail(db library.IDB, email string) (*entity.User, error) {
	var user entity.User
	if err := library.NewSession(db).Where("email = ?", email).Take(&user).Error; err != nil {
		return nil, handleDatabaseError(err)
	}
	return &user, nil
}

func GetUserByID(db library.IDB, id string) (*entity.User, error) {
	var user entity.User
	if err := library.NewSession(db).Where("id = ?", id).Take(&user).Error; err != nil {
		return nil, handleDatabaseError(err)
	}
	return &user, nil
}

// LockUserByID はユーザー行を FOR UPDATE でロックする (同じユーザーの商品登録を直列にする)
func LockUserByID(db library.IDB, id string) error {
	var user entity.User
	err := library.NewSession(db).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", id).Take(&user).Error
	return handleDatabaseError(err)
}
