package service

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/kikudesuyo/economEye/api/entity"
	"github.com/kikudesuyo/economEye/api/library"
	"github.com/kikudesuyo/economEye/api/repository"
	"github.com/kikudesuyo/economEye/api/xerror"
)

const (
	// MaxListingsPerCall は 1 回で記録できる出品の数
	MaxListingsPerCall = 50
	maxListingURLLen   = 1000
	maxListingTitleLen = 200
)

var sourceRe = regexp.MustCompile(`^[a-z0-9_]{1,30}$`)

// ListingInput は記録する出品 1 件。ObservedAt は RFC 3339 か YYYY-MM-DD、空なら現在
type ListingInput struct {
	Source     string
	Price      int
	URL        string
	Title      string
	ObservedAt string
}

// RecordListings は自分の本に出品を記録し、新しく追加した件数を返す。1 件でも不正なら何も追加しない
func RecordListings(ctx context.Context, userID, itemID string, in []ListingInput, now time.Time) (int, error) {
	if !uuidRe.MatchString(itemID) {
		return 0, xerror.ItemNotFoundErr()
	}
	// 0 件は「調べたが出品が無かった」の記録
	if len(in) > MaxListingsPerCall {
		return 0, xerror.InvalidInputErr(errors.New("listings count"))
	}
	rows := make([]entity.Listing, len(in))
	for i, l := range in {
		row, err := parseListing(l, now)
		if err != nil {
			return 0, err
		}
		row.ItemID = itemID
		rows[i] = row
	}

	db := library.GetDB(ctx)
	item, err := repository.GetItemByID(db, userID, itemID)
	if err != nil {
		if xerror.Is(err, xerror.CodeDBRecordNotFound) {
			return 0, xerror.ItemNotFoundErr()
		}
		return 0, err
	}
	if item.PurchasedAt != nil {
		return 0, xerror.ItemPurchasedErr()
	}
	tx := repository.BeginTx(db)
	defer repository.RollbackTx(tx)
	added := 0
	for i := range rows {
		ok, err := repository.CreateListing(tx, &rows[i])
		if err != nil {
			return 0, err
		}
		if ok {
			added++
		}
	}
	if err := repository.UpdateItemCheckedAt(tx, itemID, now); err != nil {
		return 0, err
	}
	if err := repository.CommitTx(tx); err != nil {
		return 0, err
	}
	return added, nil
}

func parseListing(l ListingInput, now time.Time) (entity.Listing, error) {
	bad := func(msg string) (entity.Listing, error) {
		return entity.Listing{}, xerror.InvalidInputErr(errors.New(msg))
	}
	if !sourceRe.MatchString(l.Source) {
		return bad("source")
	}
	if l.Price < 0 || l.Price > 100_000_000 {
		return bad("price")
	}
	u, err := url.Parse(l.URL)
	// 画面でリンクにするので https だけを受け付ける
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || len(l.URL) > maxListingURLLen {
		return bad("url")
	}
	title := strings.TrimSpace(l.Title)
	if utf8.RuneCountInString(title) > maxListingTitleLen || strings.ContainsRune(title, 0) {
		return bad("title")
	}
	at := now
	if l.ObservedAt != "" {
		at, err = time.Parse(time.RFC3339, l.ObservedAt)
		if err != nil {
			at, err = time.ParseInLocation("2006-01-02", l.ObservedAt, library.JST)
		}
		if err != nil || at.After(now.Add(24*time.Hour)) {
			return bad("observed_at")
		}
	}
	return entity.Listing{
		Source: l.Source, Price: l.Price, URL: l.URL, Title: title,
		ObservedAt: at.Truncate(time.Second),
	}, nil
}

// AddItem は商品を登録する。trackYahoo なら画面からの登録と同じ (ISBN か JAN が必須)。
// そうでなければ Yahoo を呼ばず、ほかの販売元の出品を記録するためだけの商品にする
func AddItem(ctx context.Context, userID, janCode, name, condition string, trackYahoo bool) (*entity.ItemResponse, error) {
	req := &entity.PostItemRequest{JanCode: janCode, ItemName: name, Condition: condition}
	if janCode == "" && trackYahoo {
		return nil, xerror.InvalidInputErr(errors.New("jan_code required"))
	}
	if err := req.ValidateAndParse(); err != nil {
		return nil, err
	}
	if trackYahoo {
		return CreateItem(ctx, userID, req)
	}

	tx := repository.BeginTx(library.GetDB(ctx))
	defer repository.RollbackTx(tx)
	if err := repository.LockUserByID(tx, userID); err != nil {
		return nil, err
	}
	item := &entity.Item{UserID: userID, ItemName: req.ItemName, Condition: req.Condition}
	var dup bool
	var err error
	if janCode != "" {
		item.JanCode = &janCode
		dup, err = repository.ExistsItem(tx, userID, janCode, req.Condition)
	} else {
		dup, err = repository.ExistsItemByName(tx, userID, req.ItemName)
	}
	if err != nil {
		return nil, err
	}
	if dup {
		return nil, xerror.DuplicateItemErr()
	}
	n, err := repository.CountItemByUserID(tx, userID, false)
	if err != nil {
		return nil, err
	}
	if n >= entity.ItemLimit {
		return nil, xerror.ItemLimitErr()
	}
	if err := repository.CreateItem(tx, item); err != nil {
		return nil, err
	}
	resp, err := buildItemResponse(tx, item)
	if err != nil {
		return nil, err
	}
	if err := repository.CommitTx(tx); err != nil {
		return nil, err
	}
	return resp, nil
}
