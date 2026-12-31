package router

import (
	"chain/backend/internal/handler"
	"chain/backend/internal/middleware"
	"chain/backend/internal/web"

	"github.com/gin-gonic/gin"
)

// New creates the Gin engine with middleware and all routes registered.
func New(h *handler.Handler, authSecret string) *gin.Engine {
	r := gin.Default()
	r.Use(middleware.CORS())

	// 内嵌前端 SPA（构建产物见 internal/web/dist）
	web.Register(r)

	// Public endpoints.
	r.GET("/api/health", h.Health)
	r.GET("/api/hello", h.Hello)
	r.POST("/api/auth/login", h.Login)

	// Admin endpoints require a bearer token.
	admin := r.Group("/api")
	admin.Use(middleware.Auth(authSecret))
	{
		admin.GET("/stats", h.Stats)
		admin.GET("/balance", h.AddressBalance)
		admin.GET("/tx", h.TxDetail)

		admin.GET("/users", h.ListUsers)
		admin.POST("/users", h.CreateUser)
		admin.PUT("/users/:id", h.UpdateUser)
		admin.DELETE("/users/:id", h.DeleteUser)

		admin.GET("/wallets", h.ListWallets)
		admin.POST("/wallets", h.CreateWallet)
		admin.POST("/wallets/generate", h.GenerateWallet)
		admin.POST("/wallets/import-private-key", h.ImportPrivateKey)
		admin.PUT("/wallets/:id", h.UpdateWallet)
		admin.DELETE("/wallets/:id", h.DeleteWallet)
		admin.GET("/wallets/:id/balance", h.WalletBalance)

		admin.GET("/nodes", h.ListNodes)
		admin.POST("/nodes", h.CreateNode)
		admin.PUT("/nodes/:id", h.UpdateNode)
		admin.DELETE("/nodes/:id", h.DeleteNode)

		admin.GET("/transfers", h.ListTransfers)
		admin.POST("/transfers", h.CreateTransfer)
		admin.POST("/transfers/send", h.SendTransfer)

		admin.GET("/receivers", h.ListReceivers)
		admin.POST("/receivers", h.CreateReceiver)
	}

	return r
}
