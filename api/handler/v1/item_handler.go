package v1

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/kikudesuyo/economEye/api/entity"
	"github.com/kikudesuyo/economEye/api/handler"
	"github.com/kikudesuyo/economEye/api/library"
	"github.com/kikudesuyo/economEye/api/service"
	"github.com/kikudesuyo/economEye/api/xerror"
)

func userIDFrom(r *http.Request) (string, error) {
	userID, ok := library.CtxGetUserID(r.Context())
	if !ok {
		return "", xerror.UnauthorizedErr(errors.New("no user in context"))
	}
	return userID, nil
}

// HandleGetItemList は GET /api/items
func HandleGetItemList(r *http.Request, _ map[string]interface{}) (handler.Renderer, error) {
	userID, err := userIDFrom(r)
	if err != nil {
		return nil, err
	}
	items, err := service.FetchItemList(r.Context(), userID)
	if err != nil {
		return nil, err
	}
	return entity.NewListResponse(items), nil
}

// HandlePostItem は POST /api/items
func HandlePostItem(r *http.Request, requestData map[string]interface{}) (handler.Renderer, error) {
	userID, err := userIDFrom(r)
	if err != nil {
		return nil, err
	}
	var req entity.PostItemRequest
	if err := handler.ValidatePublicRequest(requestData, &req); err != nil {
		return nil, err
	}
	item, err := service.AddItem(r.Context(), userID, req.JanCode, req.ItemName, req.Condition, false)
	if err != nil {
		return nil, err
	}
	return entity.NewObjectResponse(item).WithStatus(http.StatusCreated), nil
}

// HandlePatchItem は PATCH /api/items/{id}
func HandlePatchItem(r *http.Request, requestData map[string]interface{}) (handler.Renderer, error) {
	userID, err := userIDFrom(r)
	if err != nil {
		return nil, err
	}
	var req entity.PatchItemRequest
	if err := handler.ValidatePublicRequest(requestData, &req); err != nil {
		return nil, err
	}
	item, err := service.UpdateItemName(r.Context(), userID, chi.URLParam(r, "id"), &req)
	if err != nil {
		return nil, err
	}
	return entity.NewObjectResponse(item), nil
}

// HandleDeleteItem は DELETE /api/items/{id}
func HandleDeleteItem(r *http.Request, _ map[string]interface{}) (handler.Renderer, error) {
	userID, err := userIDFrom(r)
	if err != nil {
		return nil, err
	}
	id := chi.URLParam(r, "id")
	if err := service.DeleteItem(r.Context(), userID, id); err != nil {
		return nil, err
	}
	return entity.NewObjectResponse(map[string]string{"id": id}), nil
}

// HandlePutPurchased は PUT /api/items/{id}/purchased
func HandlePutPurchased(r *http.Request, requestData map[string]interface{}) (handler.Renderer, error) {
	userID, err := userIDFrom(r)
	if err != nil {
		return nil, err
	}
	var req entity.PutPurchasedRequest
	if err := handler.ValidatePublicRequest(requestData, &req); err != nil {
		return nil, err
	}
	item, err := service.SetPurchased(r.Context(), userID, chi.URLParam(r, "id"), *req.Purchased, time.Now())
	if err != nil {
		return nil, err
	}
	return entity.NewObjectResponse(item), nil
}

// HandlePutTargetPrice は PUT /api/items/{id}/target-price
func HandlePutTargetPrice(r *http.Request, requestData map[string]interface{}) (handler.Renderer, error) {
	userID, err := userIDFrom(r)
	if err != nil {
		return nil, err
	}
	var req entity.PutTargetPriceRequest
	if err := handler.ValidatePublicRequest(requestData, &req); err != nil {
		return nil, err
	}
	item, err := service.SetTargetPrice(r.Context(), userID, chi.URLParam(r, "id"), req.TargetPrice)
	if err != nil {
		return nil, err
	}
	return entity.NewObjectResponse(item), nil
}
