package middleware

import (
	"errors"
	"net/http"
	"time"

	"github.com/kikudesuyo/economEye/api/entity"
	"github.com/kikudesuyo/economEye/api/library"
	"github.com/kikudesuyo/economEye/api/service"
	"github.com/kikudesuyo/economEye/api/xerror"
)

// RequireAuth はセッション Cookie の JWT を検証し、ユーザー ID を context に入れる。失敗は 401 unauthorized
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(service.CookieName)
		if err != nil {
			entity.NewErrorResponse(xerror.UnauthorizedErr(errors.New("no session cookie"))).Render(w)
			return
		}
		userID, err := service.ParseToken(c.Value, library.Env("JWT_SECRET"), time.Now())
		if err != nil {
			entity.NewErrorResponse(xerror.UnauthorizedErr(err)).Render(w)
			return
		}
		next.ServeHTTP(w, r.WithContext(library.CtxSetUserID(r.Context(), userID)))
	})
}
