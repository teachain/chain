package handler

import (
	"errors"
	"net/http"

	"chain/backend/internal/model"
	"chain/backend/internal/repository"
	"chain/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// ListTransfers handles GET /api/transfers.
func (h *Handler) ListTransfers(c *gin.Context) {
	var q repository.PageQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	items, total, err := h.svc.Transfers.List(userID(c), q)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, pageResult(q, items, total))
}

// CreateTransfer handles POST /api/transfers.
func (h *Handler) CreateTransfer(c *gin.Context) {
	var req model.TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	t, err := h.svc.Transfers.Create(userID(c), req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, t)
}

// SendTransfer handles POST /api/transfers/send（真实上链转账）.
func (h *Handler) SendTransfer(c *gin.Context) {
	var req model.SendTransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	t, err := h.svc.Transfers.Send(userID(c), req)
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(c, http.StatusNotFound, "钱包或节点不存在")
		return
	}
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, t)
}
