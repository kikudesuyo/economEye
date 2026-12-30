package v1

import (
	"net/http"

	"errors"
	"github.com/kikudesuyo/economEye/api/entity"
	"github.com/kikudesuyo/economEye/api/handler"
	"github.com/kikudesuyo/economEye/api/library"
	"github.com/kikudesuyo/economEye/api/service"
	"github.com/kikudesuyo/economEye/api/xerror"
)

// HandleSignup は POST /api/auth/signup
func HandleSignup(r *http.Request, requestData map[string]interface{}) (handler.Renderer, error) {
	var req entity.PostSignupRequest
	if err := handler.ValidatePublicRequest(requestData, &req); err != nil {
		return nil, err
	}
	res, err := service.Signup(r.Context(), &req)
	if err != nil {
		return nil, err
	}
	return entity.NewObjectResponse(entity.AuthResponse{Email: res.Email}).
		WithStatus(http.StatusCreated).
		WithCookie(sessionCookie(r, res.Token)), nil
}

// HandleLogin は POST /api/auth/login
func HandleLogin(r *http.Request, requestData map[string]interface{}) (handler.Renderer, error) {
	var req entity.PostLoginRequest
	if err := handler.ValidatePublicRequest(requestData, &req); err != nil {
		return nil, err
	}
	res, err := service.Login(r.Context(), &req)
	if err != nil {
		return nil, err
	}
	return entity.NewObjectResponse(entity.AuthResponse{Email: res.Email}).
		WithCookie(sessionCookie(r, res.Token)), nil
}

// HandleLogout は POST /api/auth/logout (Cookie を消す)
func HandleLogout(r *http.Request, _ map[string]interface{}) (handler.Renderer, error) {
	return entity.NewNullResponse().WithCookie(clearedSessionCookie(r)), nil
}

// HandleMe は GET /api/auth/me
func HandleMe(r *http.Request, _ map[string]interface{}) (handler.Renderer, error) {
	userID, ok := library.CtxGetUserID(r.Context())
	if !ok {
		return nil, xerror.UnauthorizedErr(errors.New("no user in context"))
	}
	me, err := service.GetMe(r.Context(), userID)
	if err != nil {
		return nil, err
	}
	return entity.NewObjectResponse(me), nil
}
