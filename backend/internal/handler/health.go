package handler

import (
	"github.com/gin-gonic/gin"

	"chain/backend/pkg/response"
)

// Health handles GET /api/health.
func (h *Handler) Health(c *gin.Context) {
	response.OK(c, h.svc.Health.Check())
}
