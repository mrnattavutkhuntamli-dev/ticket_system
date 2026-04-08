package models

import (
	"gorm.io/gorm"
)

// ลำดับความสำคัญ
type Priority struct {
	gorm.Model           // เพิ่ม ID, CreatedAt, UpdatedAt, DeletedAt
	Name          string `gorm:"not null"` // ชื่อความสำคัญ (เช่น Low, Medium, High)
	Weight        int    `gorm:"not null"` // ค่าน้ำหนักความสำคัญ (เช่น 1, 2, 3)
	Icon          string `gorm:"type:varchar(100)"`
	Description   string `gorm:"type:text"`
	CanBeReopened bool   `gorm:"not null;default:true"` // กำหนดว่าตั๋วในสถานะนี้สามารถเปิดใหม่ได้หรือไม่
}

func (Priority) TableName() string {
	return "priority" // บังคับให้ใช้ชื่อตารางเป็น 'priority'
}
