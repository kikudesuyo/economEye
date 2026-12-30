package entity

import "time"

const (
	ConditionNew  = "new"
	ConditionUsed = "used"
	ConditionBoth = "both"

	ItemLimit = 30
)

type Item struct {
	ID        string    `gorm:"column:id;primaryKey;default:gen_random_uuid()"`
	UserID    string    `gorm:"column:user_id"`
	JanCode   *string   `gorm:"column:jan_code"`
	ItemName  string    `gorm:"column:item_name"`
	Condition string    `gorm:"column:condition"`
	ImageURL  string    `gorm:"column:image_url"`
	URL       string    `gorm:"column:url"`
	CreatedAt time.Time `gorm:"column:created_at;->"`
}

func (Item) TableName() string { return "items" }

// ItemPrice は 1 商品 1 日 1 行。Price が nil の日は Yahoo に商品が無かった日
type ItemPrice struct {
	ItemID    string    `gorm:"column:item_id;primaryKey"`
	PriceDate time.Time `gorm:"column:price_date;primaryKey"`
	Price     *int      `gorm:"column:price"`
}

func (ItemPrice) TableName() string { return "item_prices" }
