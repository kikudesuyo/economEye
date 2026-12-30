package repository

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/kikudesuyo/economEye/api/xerror"
	"gorm.io/gorm"
)

func TestHandleDatabaseErrorDropsDriverBody(t *testing.T) {
	secretBody := `password authentication failed for user "secret_user" host db.internal.example`

	pg := &pgconn.PgError{Code: "28P01", Message: secretBody}
	err := handleDatabaseError(fmt.Errorf("wrap: %w", pg))
	if got := xerror.Cause(err); got != "database error: pg code 28P01" {
		t.Fatalf("cause = %q", got)
	}
	if xerror.GetStringCode(err) != "internal_error" {
		t.Fatalf("code = %s", xerror.GetStringCode(err))
	}

	// pgconn 以外のエラーは種類だけ
	err = handleDatabaseError(errors.New(secretBody))
	if got := xerror.Cause(err); got != "database error: *errors.errorString" || strings.Contains(got, "secret_user") {
		t.Fatalf("cause = %q", got)
	}

	// 一意制約違反は DBDuplicateEntry のまま (本文は持たない)
	dup := handleDatabaseError(&pgconn.PgError{Code: "23505", Message: "duplicate key value (a@example.com)"})
	if !xerror.Is(dup, xerror.CodeDBDuplicateEntry) || strings.Contains(xerror.Cause(dup), "example.com") {
		t.Fatalf("dup = %v / %q", dup, xerror.Cause(dup))
	}

	if !xerror.Is(handleDatabaseError(gorm.ErrRecordNotFound), xerror.CodeDBRecordNotFound) {
		t.Fatal("not found")
	}
	if handleDatabaseError(nil) != nil {
		t.Fatal("nil")
	}
}
