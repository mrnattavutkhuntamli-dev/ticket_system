package models

import "gorm.io/gorm"

//หมวดหมู่ เช่น IT, Network
type Category struct {
	gorm.Model
	Name        string `gorm:"not null"`
	Description string
}
