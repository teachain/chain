package handler

import (
	"net/http"

	"chain/backend/internal/model"
	"chain/backend/internal/repository"
	"chain/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// ListReceivers handles GET /api/receivers.
func (h *Handler) ListReceivers(c *gin.Context) {
	var q repository.PageQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	items, total, err := h.svc.Receivers.List(q)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, pageResult(q, items, total))
}

// CreateReceiver handles POST /api/receivers.
func (h *Handler) CreateReceiver(c *gin.Context) {
	var req model.ReceiverRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	rc, err := h.svc.Receivers.Create(req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, rc)
}
