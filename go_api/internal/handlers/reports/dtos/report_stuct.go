package dtos

import (
	"time"
)

type SearchPayload struct {
	// แก้ไขให้เว้นวรรคระหว่าง json และ validate ให้ถูกต้อง
	Month string `json:"month" validate:"required"`

	// เพิ่มเครื่องหมาย " หลัง year และปิดท้ายด้วย `
	Year string `json:"year" validate:"required"`
}

type SearchPayloadYear struct {
	Year string `json:"year" validate:"required"`
}

type MonthlyReportStats struct {
	MonthIndex   int     `json:"month_index"`
	MonthName    string  `json:"month_name"` // เพิ่มบรรทัดนี้
	TotalTickets int     `json:"total_tickets"`
	Open         int     `json:"open"`
	InProgress   int     `json:"in_progress"`
	Resolved     int     `json:"resolved"`
	Closed       int     `json:"closed"`
	OnHold       int     `json:"on_hold"`
	Pending      int     `json:"pending"`
	AvgTime      float64 `json:"avg_time"` // ชั่วโมง
}

type YearlySummary struct {
	TotalTickets   int     `json:"total_tickets"`
	Open           int     `json:"open"`
	Resolved       int     `json:"resolved"`
	Inprogress     int     `json:"in_progress"`
	Pending        int     `json:"pending"`
	Onhold         int     `json:"on_hold"`
	Close          int     `json:"close"`
	AvgTimeAllYear float64 `json:"avg_time_all_year"`
}

type YearlyReportResponse struct {
	Year          int                  `json:"year"`
	YearName      string               `json:"year_name"`
	MonthlyData   []MonthlyReportStats `json:"monthly_data"`
	YearlySummary YearlySummary        `json:"yearly_summary"`
}

type ResTicketList struct {
	ID                     uint       `json:"id" gorm:"column:id"`
	Title                  string     `json:"title" gorm:"column:title"`
	Description            string     `json:"description" gorm:"column:description"`
	CreatedAt              time.Time  `json:"created_at" gorm:"column:created_at"`
	ClosedAt               *time.Time `json:"closed_at" gorm:"column:closed_at"`
	CategoryName           string     `json:"category_name" gorm:"column:category_name"`
	UserName               string     `json:"user_name" gorm:"column:user_name"`
	UserDepartmentName     string     `json:"user_department_name" gorm:"column:user_department_name"`
	AssigneeName           string     `json:"assignee_name" gorm:"column:assignee_name"`
	AssigneeDepartmentName string     `json:"assignee_department_name" gorm:"column:assignee_department_name"`
	PriorityName           string     `json:"priority_name" gorm:"column:priority_name"`
	StatusName             string     `json:"status_name" gorm:"column:status_name"`
	StatusColor            string     `json:"status_color" gorm:"column:status_color"`
	StatusIcon             string     `json:"status_icon" gorm:"column:status_icon"`
}

type ReportResultM struct {
	Tickets []ResTicketList `json:"tickets"`
	Summary map[string]int  `json:"summary"`
}

type TicketReport struct {
	ID         uint    `json:"id"`
	CreatedAt  string  `json:"created_at"`
	TicketID   string  `json:"ticket_id"`
	Subject    string  `json:"subject"`
	Requester  string  `json:"requester"`
	Status     string  `json:"status"`
	Assignee   string  `json:"assignee"`
	ResolvedAt *string `json:"resolved_at"`
}

type DepartmentStat struct {
	Name       string  `json:"name"`
	Count      int     `json:"count"`
	Percentage float64 `json:"percentage"`
}

type DashboardDTO struct {
	Summary struct {
		UsercalCount      int     `json:"usercal_count"`
		TicketsSolved     int64   `json:"tickets_solved"`
		AvgResponseTime   string  `json:"avg_response_time"`
		AvgResolutionTime string  `json:"avg_resolution_time"`
		SatisfactionRate  float64 `json:"satisfaction_rate"`
		CriticalCount     int64   `json:"critical_count"`
	} `json:"summary"`

	CategoryStats   []CategoryStat   `json:"category_stats"`
	DepartmentStats []DepartmentStat `json:"department_stats"` // เพิ่มส่วนนี้
	DailyTrend      []DailyTrend     `json:"daily_trend"`
}
type DashboardByIdDTO struct {
	Summary struct {
		UsercalCount      int     `json:"usercal_count"`
		TicketsSolved     int64   `json:"tickets_solved"`
		AvgResponseTime   string  `json:"avg_response_time"`
		AvgResolutionTime string  `json:"avg_resolution_time"`
		SatisfactionRate  float64 `json:"satisfaction_rate"`
		CriticalCount     int64   `json:"critical_count"`
	} `json:"summary"`

	CategoryStats []CategoryStat `json:"category_stats"`
	DailyTrend    []DailyTrend   `json:"daily_trend"`
}

type CategoryStat struct {
	Name       string  `json:"name"`
	Count      int     `json:"count"`
	Percentage float64 `json:"percentage"`
}

type DailyTrend struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}
