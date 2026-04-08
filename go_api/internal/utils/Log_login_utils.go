package utils

import (
	"fmt"
	"helpdesk/internal/models" // เก็บไว้
	"time"

	"gorm.io/gorm" // เพิ่มอันนี้เข้ามาแทน database
)

// เพิ่มพารามิเตอร์ db *gorm.DB เข้าไปตัวแรก
func LogLoginAttempt(db *gorm.DB, userID uint, ipAddress string, userAgent string, status bool) error {
	logStatus := "FAILURE"
	if status {
		logStatus = "SUCCESS"
	}

	loginLog := models.LoginLog{
		UserID:      userID,
		IPAddress:   ipAddress,
		UserAgent:   userAgent,
		Status:      logStatus,
		AttemptTime: time.Now(),
	}

	// ใช้ db ที่ส่งเข้ามาบันทึกข้อมูล
	result := db.Create(&loginLog)

	if result.Error != nil {
		fmt.Printf("Error logging login attempt: %v\n", result.Error)
		return result.Error
	}

	return nil
}
