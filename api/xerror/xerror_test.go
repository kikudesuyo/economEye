package xerror

import (
	"errors"
	"net/http"
	"testing"
)

func TestStatusAndCode(t *testing.T) {
	cases := []struct {
		err    error
		code   string
		status int
	}{
		{InvalidInputErr(errors.New("x")), "invalid_input", http.StatusBadRequest},
		{InvalidCredentialsErr(), "invalid_credentials", http.StatusUnauthorized},
		{UnauthorizedErr(nil), "unauthorized", http.StatusUnauthorized},
		{ItemNotFoundErr(), "item_not_found", http.StatusNotFound},
		{EmailTakenErr(), "email_taken", http.StatusConflict},
		{DuplicateItemErr(), "duplicate_item", http.StatusConflict},
		{ItemLimitErr(), "item_limit", http.StatusTooManyRequests},
		{UpstreamErr(errors.New("x")), "upstream_error", http.StatusBadGateway},
		{UnknownServerErr(errors.New("x")), "internal_error", http.StatusInternalServerError},
		// 内部コードと素のエラーは internal_error として出す
		{DBDuplicateEntryErr(errors.New("x")), "internal_error", http.StatusInternalServerError},
		{DBRecordNotFoundErr(errors.New("x")), "internal_error", http.StatusInternalServerError},
		{errors.New("plain"), "internal_error", http.StatusInternalServerError},
	}
	for _, c := range cases {
		if got := GetStringCode(c.err); got != c.code {
			t.Errorf("code = %s, want %s", got, c.code)
		}
		if got := GetHTTPErrorCode(c.err); got != c.status {
			t.Errorf("%s status = %d, want %d", c.code, got, c.status)
		}
	}
}

func TestMessageHidesCause(t *testing.T) {
	err := UnknownServerErr(errors.New("password=secret host=db"))
	if msg := GetErrorMessage(err); msg != "内部エラー" {
		t.Fatalf("message = %q", msg)
	}
	if !Is(DBDuplicateEntryErr(errors.New("x")), CodeDBDuplicateEntry) {
		t.Fatal("Is failed")
	}
}
