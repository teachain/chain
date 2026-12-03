package handler

import (
	"net/http"

	"chain/backend/internal/model"
	"chain/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// Login handles POST /api/auth/login.
func (h *Handler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "请输入用户名和密码")
		return
	}
	res, err := h.svc.Auth.Login(req)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}
	response.OK(c, res)
}
