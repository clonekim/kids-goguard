package database

import (
	"log/slog"
	"time"
	"window-monitor/internal/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// Initialize - 데이터베이스 초기화
func Initialize(dbPath string) error {
	var err error

	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return err
	}

	// 자동 마이그레이션
	err = DB.AutoMigrate(&models.BootSession{}, &models.ProcessRecord{})
	if err != nil {
		return err
	}

	slog.Info("Database initialized successfully")
	return nil
}

// CreateBootSession - 부팅 세션 생성
func CreateBootSession(username string) (*models.BootSession, error) {
	session := &models.BootSession{
		BootTime: time.Now(),
		Username: username,
	}

	result := DB.Create(session)
	if result.Error != nil {
		return nil, result.Error
	}

	slog.Info("Boot session created", "session_id", session.ID, "username", session.Username)
	return session, nil
}

// RecordProcessStart - 프로세스 시작 기록
func RecordProcessStart(sessionID uint, processName string, processID uint32, username string) (*models.ProcessRecord, error) {
	record := &models.ProcessRecord{
		SessionID:   sessionID,
		ProcessName: processName,
		ProcessID:   processID,
		Username:    username,
		StartTime:   time.Now(),
	}

	result := DB.Create(record)
	if result.Error != nil {
		return nil, result.Error
	}

	return record, nil
}

// RecordProcessEnd - 프로세스 종료 기록
func RecordProcessEnd(processID uint32) error {
	now := time.Now()
	result := DB.Model(&models.ProcessRecord{}).
		Where("process_id = ? AND end_time IS NULL", processID).
		Update("end_time", now)

	return result.Error
}

// GetRecentProcesses - 최근 프로세스 목록 조회
func GetRecentProcesses(limit int) ([]models.ProcessRecord, error) {
	var records []models.ProcessRecord
	result := DB.Order("start_time DESC").Limit(limit).Find(&records)
	return records, result.Error
}

// GetBootSessions - 부팅 세션 목록 조회
func GetBootSessions(limit int) ([]models.BootSession, error) {
	var sessions []models.BootSession
	result := DB.Order("boot_time DESC").Limit(limit).Find(&sessions)
	return sessions, result.Error
}
