// Package web 提供嵌入 Go 可执行文件的 Bluebell 首页和静态资源。
package web

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed index.html assets/*
var content embed.FS

// Register 将前端和 API 放在同一服务地址下，便于本地运行及容器部署。
func Register(router *gin.Engine) {
	assets, err := fs.Sub(content, "assets")
	if err != nil {
		panic(err)
	}
	router.StaticFS("/static", http.FS(assets))
	router.GET("/", func(c *gin.Context) {
		index, err := content.ReadFile("index.html")
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", index)
	})
}
