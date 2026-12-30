package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/kikudesuyo/economEye/api/entity"
	"github.com/kikudesuyo/economEye/api/library"
	"github.com/kikudesuyo/economEye/api/testutil"
	"gorm.io/gorm"
)

func setup(t *testing.T) (*gorm.DB, *testutil.FakeYahoo) {
	t.Helper()
	db := testutil.NewDB(t)
	fake := &testutil.FakeYahoo{Func: testutil.FixedHit(1000)}
	library.SetYahoo(fake)
	t.Cleanup(func() { library.SetYahoo(nil) })
	return db, fake
}

func newUser(t *testing.T, db *gorm.DB, email string) string {
	t.Helper()
	u := &entity.User{Email: email, PasswordHash: "!"}
	if err := db.Create(u).Error; err != nil {
		t.Fatal(err)
	}
	return u.ID
}

func jan(i int) string { return fmt.Sprintf("%013d", i) }

func postItem(t *testing.T, userID, janCode, cond string) (*entity.ItemResponse, error) {
	t.Helper()
	return CreateItem(context.Background(), userID, &entity.PostItemRequest{JanCode: janCode, ItemName: "name", Condition: cond})
}

func timeNow() time.Time { return time.Now() }
