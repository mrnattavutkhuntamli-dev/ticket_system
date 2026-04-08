package dtos

import "helpdesk/internal/models"

type ReqCreatePrio struct {
	Name          string `json:"name" validate:"required"`
	Weight        int    `json:"weight" validate:"required"`
	Icon          string `json:"icon"`
	Description   string `json:"description" validate:"required"`
	CanBeReopened bool   `json:"canBeReopened" default:"false"`
}

type ReqUpdatePrio struct {
	Name          *string `json:"name" validate:"omitempty"`
	Weight        *int    `json:"weight" validate:"omitempty"`
	Icon          *string `json:"icon" validate:"omitempty"`
	Description   *string `json:"description" validate:"omitempty"`
	CanBeReopened *bool   `json:"canBeReopened" validate:"omitempty"`
}

type PrioPaginationResult struct {
	Priorities   []models.Priority `json:"priorities"`
	TotalRecords int64             `json:"totalRecords"`
	TotalPages   int               `json:"totalPages"`
	CurrentPage  int               `json:"currentPage"`
	Limit        int               `json:"limit"`
}
