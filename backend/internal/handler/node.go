package handler

import (
	"errors"
	"net/http"

	"chain/backend/internal/model"
	"chain/backend/internal/repository"
	"chain/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// ListNodes handles GET /api/nodes.
func (h *Handler) ListNodes(c *gin.Context) {
	var q repository.PageQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	items, total, err := h.svc.Nodes.List(userID(c), q)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, pageResult(q, items, total))
}

// CreateNode handles POST /api/nodes.
func (h *Handler) CreateNode(c *gin.Context) {
	var req model.NodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	n, err := h.svc.Nodes.Create(userID(c), req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, n)
}

// UpdateNode handles PUT /api/nodes/:id.
func (h *Handler) UpdateNode(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	var req model.NodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	n, err := h.svc.Nodes.Update(userID(c), id, req)
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(c, http.StatusNotFound, "记录不存在")
		return
	}
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, n)
}

// DeleteNode handles DELETE /api/nodes/:id.
func (h *Handler) DeleteNode(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.Nodes.Delete(userID(c), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "记录不存在")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, gin.H{"deleted": true})
}
