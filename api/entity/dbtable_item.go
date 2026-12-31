package entity

import "time"

const (
	ConditionNew  = "new"
	ConditionUsed = "used"
	ConditionBoth = "both"

	ItemLimit = 30
)

type Item struct {
	ID        string  `gorm:"column:id;primaryKey;default:gen_random_uuid()"`
	UserID    string  `gorm:"column:user_id"`
	JanCode   *string `gorm:"column:jan_code"`
	ItemName  string  `gorm:"column:item_name"`
	Condition string  `gorm:"column:condition"`
	ImageURL  string  `gorm:"column:image_url"`
	URL       string  `gorm:"column:url"`
	// TrackYahoo は Yahoo で毎日価格を取るか。作成時に必ず指定する
	TrackYahoo bool `gorm:"column:track_yahoo"`
	// PurchasedAt があれば購入済み。価格の取得と記録の対象外で、上限にも数えない
	PurchasedAt *time.Time `gorm:"column:purchased_at"`
	// CheckedAt は出品を最後に確認した日時 (出品が無かった場合も入る)
	CheckedAt *time.Time `gorm:"column:checked_at"`
	// TargetPrice は何円なら買うかの目安。nil は未設定
	TargetPrice *int      `gorm:"column:target_price"`
	CreatedAt   time.Time `gorm:"column:created_at;->"`
}

func (Item) TableName() string { return "items" }

// ItemPrice は 1 商品 1 日 1 行。Price が nil の日は Yahoo に商品が無かった日
type ItemPrice struct {
	ItemID    string    `gorm:"column:item_id;primaryKey"`
	PriceDate time.Time `gorm:"column:price_date;primaryKey"`
	Price     *int      `gorm:"column:price"`
}

func (ItemPrice) TableName() string { return "item_prices" }
