package models

import (
	"time"

	"gorm.io/gorm"
)

// LoginLog
type LoginLog struct {
	// GORM Fields: ID, CreatedAt, UpdatedAt, DeletedAt
	gorm.Model

	// UserID: ID ของผู้ใช้ที่พยายามเข้าสู่ระบบ (ถ้า Login สำเร็จ)
	// ถ้าไม่พบผู้ใช้ (User Not Found) ค่านี้อาจเป็น 0 หรือถูกละเว้น
	UserID uint `gorm:"index"`

	// IPAddress: ที่อยู่ IP ของผู้ที่พยายาม Login
	IPAddress string `gorm:"type:varchar(45)"`

	// Status: สถานะของการพยายาม Login ("SUCCESS" หรือ "FAILURE")
	Status string `gorm:"type:varchar(10);not null"`

	// UserAgent: ข้อมูล Browser และ OS/Device (เช่น Chrome on Windows, Safari on iOS)
	UserAgent string `gorm:"type:varchar(512)"` // เพิ่ม Field ใหม่

	// AttemptTime: เวลาที่เกิดเหตุการณ์
	AttemptTime time.Time
}
