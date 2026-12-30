package xerror

import (
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestCauseHidesDriverErrorBody(t *testing.T) {
	pg := &pgconn.PgError{
		Code:    "28P01",
		Message: `password authentication failed for user "secret_user"`,
		Detail:  "host db.internal.example",
	}
	got := Cause(UnknownServerErr(fmt.Errorf("wrap: %w", pg)))
	if got != "database error: pg code 28P01" {
		t.Fatalf("got %q", got)
	}

	// pgconn 由来でない原因はそのまま出す
	if got := Cause(UnknownServerErr(errors.New("plain cause"))); got != "plain cause" {
		t.Fatalf("got %q", got)
	}
}

func TestDBErrorSummaryKindOnly(t *testing.T) {
	op := &net.OpError{Op: "dial", Net: "tcp", Addr: &net.TCPAddr{IP: net.IPv4(10, 1, 2, 3), Port: 5432}, Err: errors.New("connection refused")}
	got := DBErrorSummary(fmt.Errorf("failed to connect to host=10.1.2.3 user=app: %w", op))
	if got != "database error: *errors.errorString" {
		t.Fatalf("got %q", got)
	}
	for _, bad := range []string{"10.1.2.3", "app", "refused"} {
		if strings.Contains(got, bad) {
			t.Fatalf("%q leaked in %q", bad, got)
		}
	}
}
