// Package web embeds the built frontend SPA and serves it through Gin.
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"

	"chain/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

//go:embed all:dist
var distFS embed.FS

// Register mounts the embedded SPA on the engine.
//
// 非 /api/ 开头且未命中文件的路径统一回退到 index.html，
// 以支持前端 history 模式路由（如 /dashboard、/login）。
func Register(r *gin.Engine) {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		panic(err)
	}
	fileServer := http.FileServer(http.FS(sub))

	r.NoRoute(func(c *gin.Context) {
		// API 未命中路由时返回 JSON 404
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			response.Error(c, http.StatusNotFound, "接口不存在")
			return
		}
		// 命中静态文件则直接返回（js/css/图标等）
		name := strings.TrimPrefix(c.Request.URL.Path, "/")
		if name != "" {
			if st, err := fs.Stat(sub, name); err == nil && !st.IsDir() {
				fileServer.ServeHTTP(c.Writer, c.Request)
				return
			}
		}
		// 其余路径回退 index.html
		data, err := fs.ReadFile(sub, "index.html")
		if err != nil {
			c.String(http.StatusNotFound, "frontend not built")
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", data)
	})
}
