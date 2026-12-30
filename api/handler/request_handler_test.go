package handler

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/kikudesuyo/economEye/api/xerror"
)

func TestRenderErrorLogsNoDriverBody(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	pg := &pgconn.PgError{Code: "08006", Message: "connection to host db.internal.example user secret_user failed"}
	// repository を通らずドライバのエラーが直接来ても、本文は出ない
	req := httptest.NewRequest(http.MethodGet, "/api/items", nil)
	renderError(httptest.NewRecorder(), req, xerror.UnknownServerErr(pg))

	out := buf.String()
	if !strings.Contains(out, "pg code 08006") {
		t.Fatalf("log = %s", out)
	}
	for _, bad := range []string{"db.internal.example", "secret_user"} {
		if strings.Contains(out, bad) {
			t.Fatalf("%q leaked: %s", bad, out)
		}
	}
}
