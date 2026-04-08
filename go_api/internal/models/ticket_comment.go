package models

import (
	"gorm.io/gorm"
)

// คอมเมนต์ในตั๋ว
type TicketComment struct {
	gorm.Model      // เพิ่ม ID, CreatedAt, UpdatedAt, DeletedAt
	TicketID   uint `gorm:"not null;index"` // คอมเมนต์เป็นของตั๋วไหน (เพิ่ม Index)
	UserID     uint `gorm:"not null;index"` // ใครเป็นคนเขียนคอมเมนต์ (เพิ่ม Index)

	// เนื้อหา
	Message string `gorm:"type:text;not null"` // ใช้ type:text หากข้อความอาจยาว

	// ความสัมพันธ์ (Relationships)
	Ticket Ticket
	User   User
}
