package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// TestAuthAbortsOnInvalidToken 验证认证失败时：
// 1. 处理链被中止，业务 handler 不会执行（不泄露数据）
// 2. 响应体是单个合法的信封 JSON（前端 res.json() 必须能解析出 code=401 才会跳登录页）
func TestAuthAbortsOnInvalidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handlerRan := false
	r := gin.New()
	r.Use(Auth("test-secret"))
	r.GET("/api/stats", func(c *gin.Context) {
		handlerRan = true
		c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": "sensitive"})
	})

	req := httptest.NewRequest(http.MethodGet, "/api/stats", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
	if handlerRan {
		t.Fatal("handler ran after auth failure: middleware did not abort the chain")
	}

	var envelope struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("body is not a single valid JSON envelope: %v; body=%q", err, w.Body.String())
	}
	if envelope.Code != http.StatusUnauthorized {
		t.Fatalf("envelope code = %d, want 401; body=%q", envelope.Code, w.Body.String())
	}
}
