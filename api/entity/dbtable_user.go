package entity

import "time"

type User struct {
	ID           string    `gorm:"column:id;primaryKey;default:gen_random_uuid()"`
	Email        string    `gorm:"column:email"`
	PasswordHash string    `gorm:"column:password_hash"`
	CreatedAt    time.Time `gorm:"column:created_at;->"`
}

func (User) TableName() string { return "users" }
