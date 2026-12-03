// Package response provides reusable HTTP response helpers.
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// OK writes data as a 200 JSON response.
func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, data)
}

// Error writes an error message as a JSON response with the given status.
func Error(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}
