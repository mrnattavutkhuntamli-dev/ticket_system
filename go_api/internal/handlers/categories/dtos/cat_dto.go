package dtos

import "helpdesk/internal/models"

type ReqCreateCat struct {
	Name        string `json:"name"  validate:"required"`
	Description string `json:"description" validate:"omitempty"`
}

type ReqUpdateCat struct {
	Name        *string `json:"name" validate:"omitempty"`
	Description *string `json:"description" validate:"omitempty"`
}

type CatPaginationResult struct {
	Categories   []models.Category `json:"categories"`
	TotalRecords int64             `json:"totalRecords"`
	TotalPages   int               `json:"totalPages"`
	CurrentPage  int               `json:"currentPage"`
	Limit        int               `json:"limit"`
}
