package handler

import (
	"errors"
	"net/http"

	"chain/backend/internal/model"
	"chain/backend/internal/repository"
	"chain/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// ListWallets handles GET /api/wallets.
func (h *Handler) ListWallets(c *gin.Context) {
	var q repository.PageQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	items, total, err := h.svc.Wallets.List(q)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, pageResult(q, items, total))
}

// CreateWallet handles POST /api/wallets.
func (h *Handler) CreateWallet(c *gin.Context) {
	var req model.WalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	w, err := h.svc.Wallets.Create(req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, w)
}

// UpdateWallet handles PUT /api/wallets/:id.
func (h *Handler) UpdateWallet(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	var req model.WalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	w, err := h.svc.Wallets.Update(id, req)
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(c, http.StatusNotFound, "记录不存在")
		return
	}
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, w)
}

// DeleteWallet handles DELETE /api/wallets/:id.
func (h *Handler) DeleteWallet(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.Wallets.Delete(id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "记录不存在")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, gin.H{"deleted": true})
}
