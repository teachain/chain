// Package response provides reusable HTTP response helpers.
// 所有接口统一返回 {code, message, data} 信封格式：
// code=0 表示成功；非 0 表示错误码（与 HTTP 状态码保持一致）。
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// CodeSuccess 业务成功码
const CodeSuccess = 0

// Response 统一响应信封
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// OK writes a success envelope: {code: 0, message: "ok", data: ...}.
func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{Code: CodeSuccess, Message: "ok", Data: data})
}

// Error writes an error envelope; code mirrors the given HTTP status.
func Error(c *gin.Context, status int, message string) {
	c.JSON(status, Response{Code: status, Message: message, Data: nil})
}

// ErrorWithCode writes an error envelope with a custom business code
// while keeping the HTTP status.
func ErrorWithCode(c *gin.Context, httpStatus, code int, message string) {
	c.JSON(httpStatus, Response{Code: code, Message: message, Data: nil})
}
