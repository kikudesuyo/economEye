package entity

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/kikudesuyo/economEye/api/xerror"
)

// maxItemNameLen は item_name の上限 (rune 数)
const maxItemNameLen = 200

var janCodeRe = regexp.MustCompile(`^[0-9]{13}$`)

// PostItemRequest は POST /api/items
type PostItemRequest struct {
	JanCode   string `json:"jan_code"`
	ItemName  string `json:"item_name"`
	Condition string `json:"condition"`
}

func (r *PostItemRequest) ValidateAndParse() error {
	if hasNUL(r.JanCode, r.ItemName, r.Condition) {
		return xerror.InvalidInputErr(errors.New("NUL character"))
	}
	r.ItemName = strings.TrimSpace(r.ItemName)
	// ISBN や JAN は任意
	if r.JanCode != "" && !janCodeRe.MatchString(r.JanCode) {
		return xerror.InvalidInputErr(errors.New("jan_code format"))
	}
	if err := validateItemName(r.ItemName); err != nil {
		return err
	}
	if r.Condition == "" {
		r.Condition = ConditionUsed
	}
	switch r.Condition {
	case ConditionNew, ConditionUsed, ConditionBoth:
	default:
		return xerror.InvalidInputErr(errors.New("condition value"))
	}
	return nil
}

// PatchItemRequest は PATCH /api/items/{id}
type PatchItemRequest struct {
	ItemName string `json:"item_name"`
}

func (r *PatchItemRequest) ValidateAndParse() error {
	if hasNUL(r.ItemName) {
		return xerror.InvalidInputErr(errors.New("NUL character"))
	}
	r.ItemName = strings.TrimSpace(r.ItemName)
	return validateItemName(r.ItemName)
}

// PutPurchasedRequest は PUT /api/items/{id}/purchased
type PutPurchasedRequest struct {
	Purchased *bool `json:"purchased"`
}

func (r *PutPurchasedRequest) ValidateAndParse() error {
	if r.Purchased == nil {
		return xerror.InvalidInputErr(errors.New("purchased required"))
	}
	return nil
}

// maxTargetPrice は目標価格の上限 (円)。列の型に収まる値にする
const maxTargetPrice = 100_000_000

// PutTargetPriceRequest は PUT /api/items/{id}/target-price。null は未設定に戻す
type PutTargetPriceRequest struct {
	TargetPrice *int `json:"target_price"`
}

func (r *PutTargetPriceRequest) ValidateAndParse() error {
	if r.TargetPrice != nil {
		return ValidateTargetPrice(*r.TargetPrice)
	}
	return nil
}

func ValidateTargetPrice(price int) error {
	if price < 1 || price > maxTargetPrice {
		return xerror.InvalidInputErr(errors.New("target_price out of range"))
	}
	return nil
}

// validateItemName は trim 済みの名前を検証する
func validateItemName(name string) error {
	if name == "" {
		return xerror.InvalidInputErr(errors.New("item_name empty"))
	}
	if utf8.RuneCountInString(name) > maxItemNameLen {
		return xerror.InvalidInputErr(errors.New("item_name too long"))
	}
	return nil
}

type PriceResponse struct {
	Date  string `json:"date"` // YYYY/MM/DD
	Value *int   `json:"value"`
}

// ItemResponse は画面に返す Item。prices は日付の昇順
type ItemResponse struct {
	ID          string            `json:"id"`
	JanCode     string            `json:"jan_code"`
	ItemName    string            `json:"item_name"`
	Condition   string            `json:"condition"`
	TrackYahoo  bool              `json:"track_yahoo"`
	Purchased   bool              `json:"purchased"`
	ImageURL    string            `json:"image_url"`
	URL         string            `json:"url"`
	Prices      []PriceResponse   `json:"prices"`
	Listings    []ListingResponse `json:"listings"`
	CheckedAt   string            `json:"checked_at,omitempty"` // RFC 3339
	TargetPrice *int              `json:"target_price,omitempty"`
}
