package models

import (
	"gorm.io/gorm"
)

type Setting struct {
	gorm.Model
	Key         string `gorm:"uniqueIndex;not null"` // เช่น 'site_name', 'allow_registration'
	Value       string `gorm:"type:text"`            // เก็บเป็น string หรือ JSON string
	Description string // คำอธิบายว่าค่านี้ใช้ทำอะไร
	Group       string // จัดกลุ่ม เช่น 'General', 'Email', 'Security'
}

// TableName กำหนดชื่อตารางในฐานข้อมูล
func (Setting) TableName() string {
	return "settings"
}
