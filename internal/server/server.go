package server

import (
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed static
var staticFiles embed.FS

func SetupRouter(hub *Hub) *gin.Engine {
	router := gin.Default()

	// API 라우트
	api := router.Group("/api")
	{
		api.GET("/uptime", GetUptime)
		api.GET("/processes", GetProcesses)
		api.POST("/shutdown", Shutdown)
		api.POST("/reboot", Reboot)
		api.GET("/process-records", GetRecentProcessRecords)
		api.GET("/boot-sessions", GetBootSessions)
	}

	// WebSocket
	router.GET("/ws", hub.HandleWebSocket)

	// 정적 파일 임베딩 처리
	staticFS, err := fs.Sub(staticFiles, "static")
	if err == nil {
		router.StaticFS("/static", http.FS(staticFS))
	}

	// 루트 페이지 - index.html
	router.GET("/", func(c *gin.Context) {
		staticFS, _ := fs.Sub(staticFiles, "static")
		data, _ := fs.ReadFile(staticFS, "index.html")
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(http.StatusOK, string(data))
	})

	return router
}

func Start(port int, hub *Hub) error {
	router := SetupRouter(hub)
	addr := "0.0.0.0:" + fmt.Sprintf("%d", port)
	slog.Info("Server starting", "address", addr)
	return router.Run(addr)
}
