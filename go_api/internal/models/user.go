package models

import (
	"gorm.io/gorm"
)

// ผู้ใช้/เจ้าหน้าที่/admin
type User struct {
	gorm.Model
	Name         string `gorm:"not null"`
	Email        string `gorm:"unique;not null"`
	PasswordHash string `gorm:"not null;select:false" json:"-"`
	Role         string `gorm:"not null;select:false" `
	DepartmentID uint   `gorm:"index"`
	Department   Department
	IsActive     bool `gorm:"default:true" json:"is_active"`
}
