package dtos

import (
	"helpdesk/internal/models"
	"time"
)

type ReqCreateTicket struct {
	ID          uint      `json:"id"`
	Title       string    `json:"title" validate:"required"`
	Description string    `json:"description" validate:"required"`
	CategoryID  uint      `json:"category_id" validate:"required"`
	PriorityID  uint      `json:"priority_id" validate:"required"`
	StatusID    uint      `json:"status_id" validate:"required"`
	UserID      uint      `json:"user_id" validate:"omitempty"`
	CreatedAt   time.Time `json:"created_at" validate:"omitempty"`
}

type ReqUpdateTicket struct {
	Title       *string `json:"title" validate:"omitempty"`
	Description *string `json:"description" validate:"omitempty"`
	AssignedTo  *uint   `json:"assigned_to" validate:"omitempty"`
	CategoryID  *uint   `json:"category_id" validate:"omitempty"`
	PriorityID  *uint   `json:"priority_id" validate:"omitempty"`
	StatusID    *uint   `json:"status_id" validate:"omitempty"`
}

type TicketPaginationResult struct {
	Tickets      []models.Ticket `json:"tickets"`
	TotalRecords int64           `json:"totalRecords"`
	TotalPages   int             `json:"totalPages"`
	CurrentPage  int             `json:"currentPage"`
	Limit        int             `json:"limit"`
}

type ResTicketList struct {
	ID           uint      `json:"id"`
	Title        string    `json:"title"`
	Requester    string    `json:"requester"`
	Description  string    `json:"description"`
	PriorityID   int       `json:"priority_ID"`
	PriorityName string    `json:"priority_name"`
	PriorityIcon string    `json:"priority_icon"`
	StatusID     int       `json:"status_id"`
	StatusName   string    `json:"status_name"`
	StatusIcon   string    `json:"status_icon"`
	CategoryID   int       `json:"category_id"`
	CategoryName string    `json:"category_name"`
	AssignedToId int       `json:"assigned_to_id"`
	AssignedTo   string    `json:"assigned_to"`
	CreatedAt    time.Time `json:"date"`
}

type TicketPaginationResponse struct {
	Tickets      []ResTicketList `json:"tickets"`
	TotalRecords int64           `json:"total_records"`
	TotalPages   int             `json:"total_pages"`
	CurrentPage  int             `json:"current_page"`
	Limit        int             `json:"limit"`
}
