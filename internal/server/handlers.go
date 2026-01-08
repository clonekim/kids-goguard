package server

import (
	"net/http"
	"window-monitor/internal/database"
	"window-monitor/internal/models"
	"window-monitor/internal/windowsapi"

	"github.com/gin-gonic/gin"
)

// GetUptime - 시스템 가동 시간 조회
func GetUptime(c *gin.Context) {
	uptime := windowsapi.GetUptimeSeconds()
	c.JSON(http.StatusOK, models.UptimeResponse{
		UptimeSeconds: uptime,
	})
}

// GetProcesses - 실행 중인 프로세스 목록
func GetProcesses(c *gin.Context) {
	processes, err := windowsapi.GetRunningProcesses()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.ProcessListResponse{
		Processes: processes,
	})
}

// Shutdown - 시스템 종료
func Shutdown(c *gin.Context) {
	if err := windowsapi.Shutdown(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Shutdown initiated",
	})
}

// Reboot - 시스템 재부팅
func Reboot(c *gin.Context) {
	if err := windowsapi.Reboot(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Reboot initiated",
	})
}

// GetRecentProcessRecords - 최근 프로세스 기록 조회
func GetRecentProcessRecords(c *gin.Context) {
	records, err := database.GetRecentProcesses(100)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, records)
}

// GetBootSessions - 부팅 세션 목록 조회
func GetBootSessions(c *gin.Context) {
	sessions, err := database.GetBootSessions(50)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, sessions)
}
