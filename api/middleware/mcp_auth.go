package middleware

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"

	"github.com/kikudesuyo/economEye/api/entity"
	"github.com/kikudesuyo/economEye/api/library"
	"github.com/kikudesuyo/economEye/api/repository"
	"github.com/kikudesuyo/economEye/api/xerror"
)

// minMCPTokenBytes より短いトークンは設定ミスとして無効にする
const minMCPTokenBytes = 32

// RequireMCPToken は固定トークンを確認し、MCP_USER_EMAIL のユーザーとして通す。未設定なら MCP は無効 (404)
func RequireMCPToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		want, email := library.Env("MCP_TOKEN"), library.Env("MCP_USER_EMAIL")
		if len(want) < minMCPTokenBytes || email == "" {
			entity.NewErrorResponse(xerror.NotFoundErr()).Render(w)
			return
		}
		scheme, got, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		a, b := sha256.Sum256([]byte(got)), sha256.Sum256([]byte(want))
		if !strings.EqualFold(scheme, "Bearer") || subtle.ConstantTimeCompare(a[:], b[:]) != 1 {
			entity.NewErrorResponse(xerror.UnauthorizedErr(errors.New("bad mcp token"))).Render(w)
			return
		}
		user, err := repository.GetUserByEmail(library.GetDB(r.Context()), strings.ToLower(strings.TrimSpace(email)))
		if err != nil {
			entity.NewErrorResponse(err).Render(w)
			return
		}
		next.ServeHTTP(w, r.WithContext(library.CtxSetUserID(r.Context(), user.ID)))
	})
}
