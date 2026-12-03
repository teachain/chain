package handler

import (
	"github.com/gin-gonic/gin"

	"chain/backend/pkg/response"
)

// Hello handles GET /api/hello.
func (h *Handler) Hello(c *gin.Context) {
	response.OK(c, h.svc.Hello.Greet())
}
