package dtos

import "helpdesk/internal/models"

type ReqStatus struct {
	Name          string `json:"name"  validate:"required"`         // ชื่อสถานะที่แสดงผล (เช่น Open, In Progress)
	Icon          string `json:"icon"  validate:"omitempty"`        // ไอคอนที่ใช้แสดงสถานะ (เช่น ชื่อคลาสไอคอนหรือ URL)
	Colorstatus   string `json:"colorstatus"  validate:"omitempty"` // สีที่ใช้แสดงสถานะ (เช่น สีพื้นหลังหรือสีข้อความ)
	SystemCode    int    `json:"systemCode" validate:"required"`    // รหัสย่อสำหรับใช้ในโค้ด (เช่น OPEN, CLOSED)
	CanBeReopened bool   `json:"canBeReopened" default:"false"`     // กำหนดว่าตั๋วในสถานะนี้สามารถเปิดใหม่ได้หรือไม่
	Description   string `json:"description" validate:"omitempty"`  // คำอธิบายเพิ่มเติมเกี่ยวกับสถานะ
}

type ReqUpdateStatus struct {
	Name          *string `json:"name"  validate:"omitempty"`         // ชื่อสถานะที่แสดงผล (เช่น Open, In Progress)
	Icon          *string `json:"icon"  validate:"omitempty"`         // ไอคอนที่ใช้แสดงสถานะ (เช่น ชื่อคลาสไอคอนหรือ URL)
	Colorstatus   *string `json:"colorstatus"  validate:"omitempty"`  // สีที่ใช้แสดงสถานะ (เช่น สีพื้นหลังหรือสีข้อความ)
	SystemCode    *int    `json:"systemCode" validate:"omitempty"`    // รหัสย่อสำหรับใช้ในโค้ด (เช่น OPEN, CLOSED)
	CanBeReopened *bool   `json:"canBeReopened" validate:"omitempty"` // กำหนดว่าตั๋วในสถานะนี้สามารถเปิดใหม่ได้หรือไม่
	Description   *string `json:"description" validate:"omitempty"`   // คำอธิบายเพิ่มเติมเกี่ยวกับสถานะ
}

type StatusPaginationResult struct {
	Status       []models.Status `json:"statuses"`
	TotalRecords int64           `json:"totalRecords"`
	TotalPages   int             `json:"totalPages"`
	CurrentPage  int             `json:"currentPage"`
	Limit        int             `json:"limit"`
}
