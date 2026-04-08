package models

import (
	"time"

	"gorm.io/gorm"
)

// ตั๋วปัญหา

type Ticket struct {
	gorm.Model
	Title       string `gorm:"not null"`
	Description string

	// Relationship เดิม
	UserID     uint `gorm:"index"`
	User       User
	AssignedTo *uint `gorm:"index"`
	Assignee   *User `gorm:"foreignKey:AssignedTo"`

	// --- ฟิลด์ที่แนะนำให้เพิ่ม ---

	// 1. ประสิทธิภาพ (KPI/SLA)
	AssignedAt *time.Time // เวลาที่เริ่มมอบหมายงาน
	ResolvedAt *time.Time // เวลาที่ซ่อมเสร็จ (In Progress -> Resolved)
	ClosedAt   *time.Time // เวลาที่ปิดตั๋วถาวร

	// 2. การวิเคราะห์ (Analytics)
	Rating     int     `gorm:"default:0"` // คะแนนความพึงพอใจ 1-5
	Resolution string  // สรุปแนวทางการแก้ไขจากช่าง
	TotalCost  float64 `gorm:"default:0"` // ค่าใช้จ่ายที่เกิดขึ้น

	// 3. Metadata อื่นๆ
	Source string // ช่องทางแจ้ง: Web, Line, Call Center

	// ข้อมูลเดิม
	CategoryID  uint `gorm:"index"`
	Category    Category
	PriorityID  uint `gorm:"index"`
	Priority    Priority
	StatusID    uint `gorm:"index"`
	Status      Status
	Comments    []TicketComment
	Attachments []TicketAttachment
}
