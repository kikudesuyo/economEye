package route

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/kikudesuyo/economEye/api/entity"
	"github.com/kikudesuyo/economEye/api/handler"
	v1 "github.com/kikudesuyo/economEye/api/handler/v1"
	"github.com/kikudesuyo/economEye/api/mcpserver"
	"github.com/kikudesuyo/economEye/api/middleware"
	"github.com/kikudesuyo/economEye/api/xerror"
)

func handleFunc(fn handler.ProcessFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		handler.HandleRequestAndResponse(w, r, fn)
	}
}

// NewRouter は /api 配下のルーターを返す
func NewRouter() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recovery, middleware.RequestLog, middleware.BodyLimit)

	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		entity.NewErrorResponse(xerror.NotFoundErr()).Render(w)
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		entity.NewErrorResponse(xerror.MethodNotAllowedErr()).Render(w)
	})

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", handleFunc(v1.HandleHealth))
		r.With(middleware.RequireMCPToken).Handle("/mcp", mcpserver.NewHandler())

		r.Route("/auth", func(r chi.Router) {
			r.Post("/signup", handleFunc(v1.HandleSignup))
			r.Post("/login", handleFunc(v1.HandleLogin))
			r.Post("/logout", handleFunc(v1.HandleLogout))
			r.With(middleware.RequireAuth).Get("/me", handleFunc(v1.HandleMe))
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireAuth)
			r.Get("/items", handleFunc(v1.HandleGetItemList))
			r.Post("/items", handleFunc(v1.HandlePostItem))
			r.Patch("/items/{id}", handleFunc(v1.HandlePatchItem))
			r.Delete("/items/{id}", handleFunc(v1.HandleDeleteItem))
			r.Put("/items/{id}/purchased", handleFunc(v1.HandlePutPurchased))
			r.Put("/items/{id}/target-price", handleFunc(v1.HandlePutTargetPrice))
		})
	})
	return r
}
