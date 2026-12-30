package entity

import (
	"errors"
	"regexp"
	"strings"

	"github.com/kikudesuyo/economEye/api/xerror"
)

var janCodeRe = regexp.MustCompile(`^[0-9]{13}$`)

// PostItemRequest は POST /api/items
type PostItemRequest struct {
	JanCode   string `json:"jan_code"`
	ItemName  string `json:"item_name"`
	Condition string `json:"condition"`
}

func (r *PostItemRequest) ValidateAndParse() error {
	r.ItemName = strings.TrimSpace(r.ItemName)
	if !janCodeRe.MatchString(r.JanCode) {
		return xerror.InvalidInputErr(errors.New("jan_code format"))
	}
	if r.ItemName == "" {
		return xerror.InvalidInputErr(errors.New("item_name empty"))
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
	r.ItemName = strings.TrimSpace(r.ItemName)
	if r.ItemName == "" {
		return xerror.InvalidInputErr(errors.New("item_name empty"))
	}
	return nil
}

type PriceResponse struct {
	Date  string `json:"date"` // YYYY/MM/DD
	Value *int   `json:"value"`
}

// ItemResponse は画面に返す Item。prices は日付の昇順
type ItemResponse struct {
	ID        string          `json:"id"`
	JanCode   string          `json:"jan_code"`
	ItemName  string          `json:"item_name"`
	Condition string          `json:"condition"`
	ImageURL  string          `json:"image_url"`
	URL       string          `json:"url"`
	Prices    []PriceResponse `json:"prices"`
}
