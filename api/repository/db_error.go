package repository

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/kikudesuyo/economEye/api/xerror"
	"gorm.io/gorm"
)

const pgUniqueViolation = "23505"

// handleDatabaseError は DB のエラーを xerror に変換する
func handleDatabaseError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return xerror.DBRecordNotFoundErr(err)
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
		return xerror.DBDuplicateEntryErr(err)
	}
	return xerror.UnknownDBInRepositoryErr(err)
}
