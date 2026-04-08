package models

import (
	"gorm.io/gorm"
)

// ไฟล์แนบ
type TicketAttachment struct {
	gorm.Model // เพิ่ม ID, CreatedAt, UpdatedAt, DeletedAt

	TicketID uint `gorm:"not null;index"` // คอมเมนต์เป็นของตั๋วไหน (เพิ่ม Index)
	Ticket   Ticket

	FilePath string `gorm:"not null"`
	FileName string `gorm:"not null"`
}
