package entity

import "time"

// SourceMercari は MCP で販売元を省略したときの値
const SourceMercari = "mercari"

// Listing は外部で見つけた出品 1 件
type Listing struct {
	ID         string    `gorm:"column:id;primaryKey;default:gen_random_uuid()"`
	ItemID     string    `gorm:"column:item_id"`
	Source     string    `gorm:"column:source"`
	Price      int       `gorm:"column:price"`
	URL        string    `gorm:"column:url"`
	Title      string    `gorm:"column:title"`
	ObservedAt time.Time `gorm:"column:observed_at"`
}

func (Listing) TableName() string { return "listings" }

// ListingResponse は画面と MCP に返す出品
type ListingResponse struct {
	Source     string `json:"source"`
	Price      int    `json:"price"`
	URL        string `json:"url"`
	Title      string `json:"title"`
	ObservedAt string `json:"observed_at"` // RFC 3339 (日本時間)
}
