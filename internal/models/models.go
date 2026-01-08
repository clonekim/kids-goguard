package models

import (
	"time"
)

// BootSession - 부팅 세션 기록
type BootSession struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	BootTime     time.Time  `json:"boot_time"`
	ShutdownTime *time.Time `json:"shutdown_time,omitempty"`
	Username     string     `json:"username"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// ProcessRecord - 프로세스 실행 기록
type ProcessRecord struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	SessionID   uint       `gorm:"index" json:"session_id"`
	ProcessName string     `json:"process_name"`
	ProcessID   uint32     `json:"process_id"`
	Username    string     `json:"username"`
	StartTime   time.Time  `json:"start_time"`
	EndTime     *time.Time `json:"end_time,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// ProcessInfo - 실시간 프로세스 정보
type ProcessInfo struct {
	PID  uint32 `json:"pid"`
	Name string `json:"name"`
	Path string `json:"path"`
}

// UptimeResponse - 가동시간 응답
type UptimeResponse struct {
	UptimeSeconds uint64 `json:"uptime_seconds"`
}

// ProcessListResponse - 프로세스 목록 응답
type ProcessListResponse struct {
	Processes []ProcessInfo `json:"processes"`
}