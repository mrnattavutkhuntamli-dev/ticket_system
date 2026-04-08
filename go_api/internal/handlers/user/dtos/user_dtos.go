package dtos

import (
	"helpdesk/internal/models"
	"time"
)

type UserCreateRequest struct {
	Name         string `json:"name" validate:"required"`
	Email        string `json:"email" validate:"required,email"`
	Password     string `json:"password" validate:"required,min=6"` // รับ Raw Password
	Role         string `json:"role" `
	DepartmentID uint   `json:"departmentId" validate:"required"`
}

type UserUpdateRequest struct {
	// ไม่มี required tag เพราะ Field ทั้งหมดเป็น Optional (Patch Update)
	Name         *string `json:"name" validate:"omitempty"`
	Password     *string `json:"password" `
	Role         *string `json:"role" validate:"omitempty"`
	DepartmentID *uint   `json:"departmentId" validate:"omitempty"`

	// Field ที่เป็น Pointer และมีค่าเป็น nil จะถูกข้ามการตรวจสอบ
	// Tag 'omitempty' หมายถึง: ถ้าค่าที่ชี้อยู่ (De-referenced Value) เป็น Zero Value ให้ข้ามการตรวจสอบ
	// สำหรับ Pointer ถ้าค่าเป็น nil จะข้ามการตรวจสอบโดยอัตโนมัติอยู่แล้ว แต่ใส่ omitempty ไว้เพื่อความชัดเจน
}

type UserCombinedResponse struct {
	ID           uint              `json:"id"`
	Name         string            `json:"name"`
	Email        string            `json:"email"`
	Role         string            `json:"role"`
	IsActive     bool              `json:"is_active"`
	DepartmentID uint              `json:"department_id"` // เพิ่ม ID
	Department   models.Department `json:"department"`    // เพิ่ม Department model/DTO
	// 💡 เปลี่ยนเป็น time.Time เพื่อการประมวลผลที่ดีกว่า
	CreatedAt time.Time `json:"created_at"`
	// 💡 (ทางเลือก) เพิ่มวันที่อัปเดต
	UpdatedAt time.Time `json:"updated_at"`
}

// PaginationResult เป็น struct สำหรับเก็บข้อมูลผลลัพธ์พร้อม Pagination
type PaginationResult struct {
	Users        []models.User `json:"users"`
	TotalRecords int64         `json:"totalRecords"`
	TotalPages   int           `json:"totalPages"`
	CurrentPage  int           `json:"currentPage"`
	Limit        int           `json:"limit"`
}
type OfficerResponse struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
	Total int64  `json:"total"`
}
