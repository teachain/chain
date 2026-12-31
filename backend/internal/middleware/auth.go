package middleware

import (
	"net/http"
	"strings"

	"chain/backend/internal/auth"
	"chain/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// Auth requires a valid bearer token and stores the user ID in the context.
func Auth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		token, ok := strings.CutPrefix(header, "Bearer ")
		if !ok || token == "" {
			response.Error(c, http.StatusUnauthorized, "未登录或登录已过期")
			c.Abort()
			return
		}
		userID, err := auth.Verify(token, secret)
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "登录已过期，请重新登录")
			c.Abort()
			return
		}
		c.Set("userID", userID)
		c.Next()
	}
}
