package handler

import (
	"net/http"

	"chain/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// Stats handles GET /api/stats.
func (h *Handler) Stats(c *gin.Context) {
	stats, err := h.svc.Stats.Count(userID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, stats)
}
