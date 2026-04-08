package models

import (
	"gorm.io/gorm"
)

// แผนก
type Department struct {
	gorm.Model
	Name        string `gorm:"unique:not null"`
	Description string
}
