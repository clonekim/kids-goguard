package main

import (
	"log/slog"
	"os"
	"os/user"
	"window-monitor/internal/database"
	"window-monitor/internal/monitor"
	"window-monitor/internal/server"
)

const (
	defaultPort = 8080
	defaultDB   = "monitor.db"
)

func main() {
	// 로거 초기화
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	// 1. 데이터베이스 초기화
	if err := database.Initialize(defaultDB); err != nil {
		slog.Error("Failed to initialize database", "error", err)
		os.Exit(1)
	}

	// 2. 부팅 세션 생성
	currentUser := getCurrentUser()
	session, err := database.CreateBootSession(currentUser)
	if err != nil {
		slog.Error("Failed to create boot session", "error", err)
		os.Exit(1)
	}

	// 3. WebSocket 브로드캐스트 채널 생성
	broadcastChan := make(chan string, 100)

	// 4. WebSocket Hub 생성 및 실행
	hub := server.NewHub(broadcastChan)
	go hub.Run()

	// 5. 프로세스 모니터 생성 및 실행
	mon := monitor.NewMonitor(session.ID, broadcastChan)
	go mon.Start()

	// 6. HTTP 서버 시작 (블로킹)
	if err := server.Start(defaultPort, hub); err != nil {
		slog.Error("Server error", "error", err)
		os.Exit(1)
	}
}

// getCurrentUser - 현재 사용자명 조회
func getCurrentUser() string {
	currentUser, err := user.Current()
	if err != nil {
		return "unknown"
	}
	return currentUser.Username
}
