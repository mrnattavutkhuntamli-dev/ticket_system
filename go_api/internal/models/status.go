package models

import (
	"gorm.io/gorm"
)

// สถานะ เช่น open, progress
type Status struct {
	gorm.Model // เพิ่ม ID, CreatedAt, UpdatedAt, DeletedAt
	// Display Fields
	Name          string `gorm:"not null"`              // ชื่อสถานะที่แสดงผล (เช่น Open, In Progress)
	Icon          string `gorm:"type:varchar(100)"`     // ไอคอนที่ใช้แสดงสถานะ (เช่น ชื่อคลาสไอคอนหรือ URL)
	Colorstatus   string `gorm:"type:varchar(60)"`      // สีที่ใช้แสดงสถานะ (เช่น สีพื้นหลังหรือสีข้อความ)
	SystemCode    int    `gorm:"not null;uniqueIndex"`  // รหัสย่อสำหรับใช้ในโค้ด (เช่น 1,2)
	CanBeReopened bool   `gorm:"not null;default:true"` // กำหนดว่าตั๋วในสถานะนี้สามารถเปิดใหม่ได้หรือไม่
	Description   string `gorm:"type:text"`             // คำอธิบายเพิ่มเติมเกี่ยวกับสถานะ
}

// TableName กำหนดชื่อตารางที่ต้องการให้ GORM ใช้
// เพื่อป้องกันไม่ให้ GORM ตั้งชื่อตารางเป็นพหูพจน์ (statuses)
func (Status) TableName() string {
	return "status" // บังคับให้ใช้ชื่อตารางเป็น 'status'
}
