package monitor

import (
	"fmt"
	"log/slog"
	"os/user"
	"sync"
	"time"
	"window-monitor/internal/database"
	"window-monitor/internal/windowsapi"
)

type Monitor struct {
	sessionID        uint
	trackedProcesses map[uint32]string
	mu               sync.RWMutex
	broadcastChan    chan string
}

// NewMonitor - 새 모니터 생성
func NewMonitor(sessionID uint, broadcastChan chan string) *Monitor {
	return &Monitor{
		sessionID:        sessionID,
		trackedProcesses: make(map[uint32]string),
		broadcastChan:    broadcastChan,
	}
}

// Start - 모니터링 시작
func (m *Monitor) Start() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	slog.Info("Process monitoring started")

	for range ticker.C {
		m.checkProcesses()
	}
}

// checkProcesses - 프로세스 변경 감지
func (m *Monitor) checkProcesses() {
	processes, err := windowsapi.GetRunningProcesses()
	if err != nil {
		slog.Error("Error getting processes", "error", err)
		return
	}

	currentProcesses := make(map[uint32]string)
	currentUser := getUsername()

	// 새로 시작된 프로세스 감지
	for _, process := range processes {
		currentProcesses[process.PID] = process.Name

		m.mu.RLock()
		_, exists := m.trackedProcesses[process.PID]
		m.mu.RUnlock()

		if !exists && process.Name != "" {
			// 새 프로세스 기록
			record, err := database.RecordProcessStart(
				m.sessionID,
				process.Name,
				process.PID,
				currentUser,
			)
			if err == nil {
				msg := fmt.Sprintf("Process started: %s (PID: %d, ID: %d)",
					process.Name, process.PID, record.ID)
				slog.Info("Process started", "name", process.Name, "pid", process.PID, "record_id", record.ID)

				// WebSocket으로 브로드캐스트
				select {
				case m.broadcastChan <- msg:
				default:
				}
			}
		}
	}

	// 종료된 프로세스 감지
	m.mu.RLock()
	for pid, name := range m.trackedProcesses {
		if _, exists := currentProcesses[pid]; !exists {
			// 프로세스 종료 기록
			if err := database.RecordProcessEnd(pid); err == nil {
				msg := fmt.Sprintf("Process ended: %s (PID: %d)", name, pid)
				slog.Info("Process ended", "name", name, "pid", pid)

				// WebSocket으로 브로드캐스트
				select {
				case m.broadcastChan <- msg:
				default:
				}
			}
		}
	}
	m.mu.RUnlock()

	// 추적 목록 업데이트
	m.mu.Lock()
	m.trackedProcesses = currentProcesses
	m.mu.Unlock()
}

// getUsername - 현재 사용자명 조회
func getUsername() string {
	currentUser, err := user.Current()
	if err != nil {
		return "unknown"
	}
	return currentUser.Username
}
