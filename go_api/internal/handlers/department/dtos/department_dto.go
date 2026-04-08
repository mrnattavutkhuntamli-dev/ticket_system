package dtos

import "helpdesk/internal/models"

type ReqDepartment struct {
	Name        string `json:"name"  validate:"required"`
	Description string `json:"description" validate:"omitempty"`
}

type ReqUpdateDept struct {
	Name        *string `json:"name" validate:"omitempty"`
	Description *string `json:"description" validate:"omitempty"`
}

// PaginationResult เป็น struct สำหรับเก็บข้อมูลผลลัพธ์พร้อม Pagination
type DepartmentPaginationResult struct {
	Department   []models.Department `json:"departments"`
	TotalRecords int64               `json:"totalRecords"`
	TotalPages   int                 `json:"totalPages"`
	CurrentPage  int                 `json:"currentPage"`
	Limit        int                 `json:"limit"`
}
