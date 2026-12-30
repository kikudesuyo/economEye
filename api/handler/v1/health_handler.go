package v1

import (
	"net/http"

	"github.com/kikudesuyo/economEye/api/entity"
	"github.com/kikudesuyo/economEye/api/handler"
)

// HandleHealth は GET /api/health
func HandleHealth(r *http.Request, _ map[string]interface{}) (handler.Renderer, error) {
	return entity.NewNullResponse(), nil
}
