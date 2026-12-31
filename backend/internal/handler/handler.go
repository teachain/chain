package handler

import (
	"errors"
	"strconv"

	"chain/backend/internal/model"
	"chain/backend/internal/repository"
	"chain/backend/internal/service"

	"github.com/gin-gonic/gin"
)

// Handler holds dependencies for all HTTP handlers.
type Handler struct {
	svc *service.Services
}

// New creates a Handler with its services.
func New(svc *service.Services) *Handler {
	return &Handler{svc: svc}
}

// pathID parses the ":id" path parameter.
func pathID(c *gin.Context) (uint, error) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return 0, errors.New("无效的 ID")
	}
	return uint(id), nil
}

// userID 返回认证中间件注入的当前登录用户 ID。
func userID(c *gin.Context) uint {
	if v, ok := c.Get("userID"); ok {
		if id, ok := v.(uint); ok {
			return id
		}
	}
	return 0
}

// pageResult wraps list results with normalized pagination metadata.
func pageResult[T any](q repository.PageQuery, items []T, total int64) model.PageResult[T] {
	page, pageSize := q.Page, q.PageSize
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}
	return model.PageResult[T]{Items: items, Total: total, Page: page, PageSize: pageSize}
}
