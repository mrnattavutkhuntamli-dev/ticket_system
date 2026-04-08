package services

import (
	"fmt"
	"helpdesk/internal/database"
	"helpdesk/internal/handlers/reports/dtos"
	"helpdesk/internal/models"
	"math"
	"strconv"
	"time"

	"gorm.io/gorm"
)

func ReportOnMonth(startDate time.Time, endDate time.Time, page, limit int) (*dtos.ReportResultM, error) {
	var (
		ticketList   []dtos.ResTicketList
		totalRecords int64
	)

	// ---- Constants (magic number) ----
	const (
		StatusOpen       = 1
		StatusInProgress = 2
		StatusResolved   = 3
		StatusClosed     = 4
		StatusOnHold     = 5
	)

	// ---- Sanitize Pagination ----
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit

	// ---- Base Query ----
	baseQuery := database.DB.Table("tickets").
		Where("tickets.created_at >= ? AND tickets.created_at < ?", startDate, endDate).
		Where("tickets.deleted_at IS NULL")

	// ---- 1. Count ----
	if err := baseQuery.
		Session(&gorm.Session{}).
		Count(&totalRecords).Error; err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(totalRecords) / float64(limit)))
	if totalPages == 0 {
		totalPages = 1
	}

	// ---- 2. Main Data Query ----
	if err := baseQuery.
		Session(&gorm.Session{}).
		Select(`
			tickets.id, tickets.title, tickets.description, tickets.created_at, tickets.closed_at,
			categories.name AS category_name,
			users.name AS user_name,
			u_dept.name AS user_department_name,
			assignees.name AS assignee_name,
			a_dept.name AS assignee_department_name,
			priority.name AS priority_name,
			status.name AS status_name,
			status.colorstatus AS status_color,
			status.icon AS status_icon
		`).
		Joins("LEFT JOIN categories ON categories.id = tickets.category_id").
		Joins("LEFT JOIN users ON users.id = tickets.user_id").
		Joins("LEFT JOIN departments AS u_dept ON u_dept.id = users.department_id").
		Joins("LEFT JOIN users AS assignees ON assignees.id = tickets.assigned_to").
		Joins("LEFT JOIN departments AS a_dept ON a_dept.id = assignees.department_id").
		Joins("LEFT JOIN priority ON priority.id = tickets.priority_id").
		Joins("LEFT JOIN status ON status.id = tickets.status_id").
		Order("tickets.created_at DESC").
		Offset(offset).
		Limit(limit).
		Scan(&ticketList).Error; err != nil {
		return nil, err
	}

	// ---- 3. Summary Query (by status_id, NOT name) ----
	type StatusSummaryRow struct {
		StatusID int `gorm:"column:status_id"`
		Count    int `gorm:"column:count"`
	}

	var summaryResults []StatusSummaryRow

	if err := database.DB.
		Table("tickets").
		Select("tickets.status_id as status_id, COUNT(tickets.id) as count").
		Where("tickets.created_at >= ? AND tickets.created_at < ?", startDate, endDate).
		Where("tickets.deleted_at IS NULL").
		Group("tickets.status_id").
		Scan(&summaryResults).Error; err != nil {
		return nil, err
	}

	// ---- 4. Default Summary ----
	counts := map[string]int{
		"TotalRecords": int(totalRecords),
		"TotalPages":   totalPages,
		"CurrentPage":  page,
		"Limit":        limit,
		"open":         0,
		"in_progress":  0,
		"resolved":     0,
		"closed":       0,
		"on_hold":      0,
	}

	// ---- 5. Map Summary Safely ----
	for _, res := range summaryResults {
		switch res.StatusID {
		case StatusOpen:
			counts["open"] = res.Count
		case StatusInProgress:
			counts["in_progress"] = res.Count
		case StatusResolved:
			counts["resolved"] = res.Count
		case StatusClosed:
			counts["closed"] = res.Count
		case StatusOnHold:
			counts["on_hold"] = res.Count
		}
	}

	return &dtos.ReportResultM{
		Tickets: ticketList,
		Summary: counts,
	}, nil
}

func ReportOnYear(year int) (*dtos.YearlyReportResponse, error) {
	// 1. สร้าง Map เพื่อเก็บชื่อเดือน (Helper)
	monthNames := []string{
		"มกราคม", "กุมภาพันธ์", "มีนาคม", "เมษายน", "พฤษภาคม", "มิถุนายน",
		"กรกฎาคม", "สิงหาคม", "กันยายน", "ตุลาคม", "พฤศจิกายน", "ธันวาคม",
	}

	// 2. สร้าง Map สำหรับเตรียมข้อมูล 12 เดือนไว้รอ (Index 1-12)
	// การใช้ Map จะทำให้เราเอาข้อมูลจาก DB มา "หยอด" ตาม key ได้ง่าย
	reportMap := make(map[int]dtos.MonthlyReportStats)
	for i := 1; i <= 12; i++ {
		reportMap[i] = dtos.MonthlyReportStats{
			MonthIndex: i,
			MonthName:  monthNames[i-1], // ถ้าใน struct มี field ชื่อนี้
		}
	}

	// 3. ดึงข้อมูลจาก Database
	var dbResults []dtos.MonthlyReportStats
	err := database.DB.Model(&models.Ticket{}).
		Select(`
            EXTRACT(MONTH FROM created_at) as month_index,
            COUNT(*) as total_tickets,
            COUNT(*) FILTER (WHERE status_id = 1) as open, 
            COUNT(*) FILTER (WHERE status_id = 2) as in_progress,
            COUNT(*) FILTER (WHERE status_id = 3) as resolved,
            COUNT(*) FILTER (WHERE status_id = 4) as closed,
            COUNT(*) FILTER (WHERE status_id = 5) as on_hold,
            COUNT(*) FILTER (WHERE status_id != 3 AND status_id != 4) as pending,
            COALESCE(ROUND(AVG(EXTRACT(EPOCH FROM (closed_at - created_at))/3600) FILTER (WHERE closed_at IS NOT NULL)::numeric, 2), 0) as avg_time
        `).
		Where("EXTRACT(YEAR FROM created_at) = ? AND deleted_at IS NULL", year).
		Group("EXTRACT(MONTH FROM created_at)").
		Scan(&dbResults).Error

	if err != nil {
		return nil, err
	}

	// 4. นำผลลัพธ์จาก DB มา Update ลงใน Map
	for _, res := range dbResults {
		// อัปเดตข้อมูลเดือนที่มีใน DB เข้าไปใน Map
		entry := reportMap[res.MonthIndex]
		res.MonthName = entry.MonthName // รักษาชื่อเดือนไว้
		reportMap[res.MonthIndex] = res
	}

	// 5. แปลง Map กลับเป็น Slice เพื่อเรียงลำดับ 1-12
	finalMonthlyData := make([]dtos.MonthlyReportStats, 12)
	var yearlySummary dtos.YearlySummary

	for i := 1; i <= 12; i++ {
		m := reportMap[i]
		finalMonthlyData[i-1] = m

		// คำนวณ Summary ไปด้วยในตัว
		yearlySummary.TotalTickets += m.TotalTickets
		yearlySummary.Open += m.Open
		yearlySummary.Inprogress += m.InProgress
		yearlySummary.Resolved += m.Resolved
		yearlySummary.Pending += m.Pending
		yearlySummary.Onhold += m.OnHold
		yearlySummary.Close += m.Closed
		yearlySummary.AvgTimeAllYear += m.AvgTime
	}

	// คำนวณค่าเฉลี่ยปี (หารด้วย 12 หรือจำนวนเดือนที่มีข้อมูลจริงตาม Logic ธุรกิจ)
	if yearlySummary.TotalTickets > 0 {
		// แนะนำ: หารด้วยจำนวนเดือนที่มีข้อมูลจริง (dbResults) จะแม่นยำกว่าหาร 12 เสมอ
		yearlySummary.AvgTimeAllYear = yearlySummary.AvgTimeAllYear / float64(len(dbResults))
	}

	return &dtos.YearlyReportResponse{
		Year:          year,
		YearName:      fmt.Sprintf("ปี %d", year+543), // ตัวอย่างการทำ YearName
		MonthlyData:   finalMonthlyData,
		YearlySummary: yearlySummary,
	}, nil
}

func TicketSearch(start time.Time, end time.Time, page int, limit int) ([]dtos.ResTicketList, int64, error) {
	var tickets []dtos.ResTicketList
	var total int64

	// คำนวณจุดเริ่มต้นของแถว (Offset)
	offset := (page - 1) * limit

	// สร้าง Query พื้นฐาน
	query := database.DB.Table("tickets").
		Select(`
			tickets.id, 
			tickets.title, 
			tickets.description, 
			tickets.created_at, 
			tickets.closed_at,
			categories.name as category_name,
			users.name as user_name,
			departments.name as user_department_name,
			assignees.name as assignee_name,
			status.name as status_name,
			status.Colorstatus as status_color,
			status.Icon as status_icon
		`).
		Joins("LEFT JOIN categories ON categories.id = tickets.category_id").
		Joins("LEFT JOIN users ON users.id = tickets.user_id").
		Joins("LEFT JOIN departments ON departments.id = users.department_id").      // Join ผ่าน User ของคนแจ้ง
		Joins("LEFT JOIN users AS assignees ON assignees.id = tickets.assigned_to"). // เปลี่ยนเป็น assigned_to ตาม Model
		Joins("LEFT JOIN status ON status.id = tickets.status_id").
		Where("tickets.created_at BETWEEN ? AND ?", start, end).
		Where("tickets.deleted_at IS NULL") // กรองตัวที่ถูกลบออก (gorm.Model)

	// 1. นับจำนวน Record ทั้งหมดก่อนทำ Pagination
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 2. ดึงข้อมูลจริงตาม Limit และ Offset
	err := query.Order("tickets.created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&tickets).Error

	return tickets, total, err
}

func TicketExportData(start time.Time, end time.Time) ([]dtos.ResTicketList, error) {
	var tickets []dtos.ResTicketList

	// ใช้ Logic เดียวกับ TicketSearch แต่ตัด Limit และ Offset ออก
	err := database.DB.Table("tickets").
		Select(`
            tickets.id, 
            tickets.title, 
            tickets.created_at, 
            users.name as user_name,
            departments.name as user_department_name,
            assignees.name as assignee_name,
            status.name as status_name
        `).
		Joins("LEFT JOIN users ON users.id = tickets.user_id").
		Joins("LEFT JOIN departments ON departments.id = users.department_id").
		Joins("LEFT JOIN users AS assignees ON assignees.id = tickets.assigned_to").
		Joins("LEFT JOIN status ON status.id = tickets.status_id").
		Where("tickets.created_at BETWEEN ? AND ?", start, end).
		Where("tickets.deleted_at IS NULL").
		Order("tickets.created_at DESC").
		Find(&tickets).Error

	return tickets, err
}

func GetDashboardAnalytics(yearStr string) (dtos.DashboardDTO, error) {
	var data dtos.DashboardDTO
	db := database.DB

	// 1. จัดการวันที่แบบ Auto (ปีปัจจุบัน)
	var start, end time.Time
	targetYear := time.Now().Year()
	if yearStr != "" {
		if y, err := strconv.Atoi(yearStr); err == nil {
			targetYear = y
		}
	}
	start = time.Date(targetYear, 1, 1, 0, 0, 0, 0, time.Local)
	end = time.Date(targetYear, 12, 31, 23, 59, 59, 0, time.Local)

	// 2. สรุปยอด Cards (เน้นสถานะงาน)

	var userCount int64
	db.Model(&models.User{}).Count(&userCount)
	data.Summary.UsercalCount = int(userCount)

	// Tickets Solved
	db.Model(&models.Ticket{}).
		Joins("JOIN status ON status.id = tickets.status_id").
		Where("status.name IN ?", []string{"Resolved", "Closed"}).
		Where("tickets.created_at BETWEEN ? AND ?", start, end).
		Count(&data.Summary.TicketsSolved)

	// Critical Count
	db.Model(&models.Ticket{}).
		Joins("JOIN priority ON priority.id = tickets.priority_id").
		Joins("JOIN status ON status.id = tickets.status_id").
		Where("priority.name = ? AND status.name NOT IN ?", "High", []string{"Resolved", "Closed"}).
		Where("tickets.created_at BETWEEN ? AND ?", start, end).
		Count(&data.Summary.CriticalCount)

	// Satisfaction Rate
	db.Model(&models.Ticket{}).
		Where("rating > 0 AND created_at BETWEEN ? AND ?", start, end).
		Select("COALESCE(AVG(rating), 0)").
		Row().Scan(&data.Summary.SatisfactionRate)

	// 3. เวลาเฉลี่ย (PostgreSQL Syntax)
	var avgRespSec, avgResoSec float64
	db.Model(&models.Ticket{}).
		Select("COALESCE(AVG(EXTRACT(EPOCH FROM (assigned_at - created_at))), 0)").
		Where("assigned_at IS NOT NULL AND created_at BETWEEN ? AND ?", start, end).
		Row().Scan(&avgRespSec)

	db.Model(&models.Ticket{}).
		Select("COALESCE(AVG(EXTRACT(EPOCH FROM (resolved_at - assigned_at))), 0)").
		Where("assigned_at IS NOT NULL AND resolved_at IS NOT NULL AND created_at BETWEEN ? AND ?", start, end).
		Row().Scan(&avgResoSec)

	data.Summary.AvgResponseTime = formatDuration(avgRespSec)
	data.Summary.AvgResolutionTime = formatDuration(avgResoSec)

	// 4. สถิติแยกตาม Category (คืนค่า CategoryStats ไม่ให้เป็น null)
	db.Table("tickets").
		Select("categories.name, count(tickets.id) as count, (count(tickets.id) * 100.0 / NULLIF((select count(*) from tickets where created_at BETWEEN ? AND ?), 0)) as percentage", start, end).
		Joins("JOIN categories ON categories.id = tickets.category_id").
		Where("tickets.created_at BETWEEN ? AND ?", start, end).
		Group("categories.name").
		Scan(&data.CategoryStats)

	// 5. Daily Trend (คืนค่า DailyTrend ไม่ให้เป็น null)
	db.Table("tickets").
		Select("TO_CHAR(created_at, 'YYYY-MM-DD') as date, count(id) as count").
		Where("created_at BETWEEN ? AND ?", start, end).
		Group("date").
		Order("date ASC").
		Scan(&data.DailyTrend)
		// 6. สถิติแยกตามแผนก (Department Stats)
	db.Table("tickets").
		Select("departments.name, count(tickets.id) as count, (count(tickets.id) * 100.0 / NULLIF((select count(*) from tickets where created_at BETWEEN ? AND ?), 0)) as percentage", start, end).
		Joins("JOIN users ON users.id = tickets.user_id").
		Joins("JOIN departments ON departments.id = users.department_id").
		Where("tickets.created_at BETWEEN ? AND ?", start, end).
		Group("departments.name").
		Scan(&data.DepartmentStats)

	return data, nil
}

func GetDashboardAnalyticsById(yearStr string, userID uint) (dtos.DashboardByIdDTO, error) {
	// 1. Initial Data & Null Safety (ป้องกัน JSON คืนค่า null สำหรับ array)
	data := dtos.DashboardByIdDTO{
		CategoryStats: []dtos.CategoryStat{},
		DailyTrend:    []dtos.DailyTrend{},
	}
	db := database.DB

	// 2. จัดการช่วงเวลา (Time Range)
	targetYear := time.Now().Year()
	if y, err := strconv.Atoi(yearStr); err == nil {
		targetYear = y
	}
	// ใช้เวลาเริ่มและจบปีแบบครอบคลุม
	start := time.Date(targetYear, 1, 1, 0, 0, 0, 0, time.Local)
	end := time.Date(targetYear, 12, 31, 23, 59, 59, 999999999, time.Local)

	// 3. สร้าง Base Query สำหรับ Ticket ของ User นี้
	// ระบุ tickets. เพื่อป้องกัน Error: column reference "created_at" is ambiguous
	userTicketsBase := db.Model(&models.Ticket{}).
		Where("tickets.user_id = ? AND tickets.created_at BETWEEN ? AND ?", userID, start, end)

	// --- 4. สรุปยอด Cards (Summary) ---

	// นับจำนวน User ทั้งหมดในระบบ (Global)
	var userCount int64
	db.Model(&models.User{}).Count(&userCount)
	data.Summary.UsercalCount = int(userCount)

	// Tickets ที่ User คนนี้ทำสำเร็จแล้ว
	userTicketsBase.Session(&gorm.Session{}).
		Joins("JOIN status ON status.id = tickets.status_id").
		Where("status.name IN ?", []string{"Resolved", "Closed"}).
		Count(&data.Summary.TicketsSolved)

	// งานด่วน (High Priority) ที่ยังปิดไม่ลง
	userTicketsBase.Session(&gorm.Session{}).
		Joins("JOIN priority ON priority.id = tickets.priority_id").
		Joins("JOIN status ON status.id = tickets.status_id").
		Where("priority.name = ? AND status.name NOT IN ?", "High", []string{"Resolved", "Closed"}).
		Count(&data.Summary.CriticalCount)

	// คะแนนความพึงพอใจเฉลี่ย
	userTicketsBase.Session(&gorm.Session{}).
		Where("rating > 0").
		Select("COALESCE(AVG(rating), 0)").
		Row().Scan(&data.Summary.SatisfactionRate)

	// --- 5. Performance Metrics (PostgreSQL Syntax) ---
	var avgRespSec, avgResoSec float64

	// เวลาตอบกลับเฉลี่ย (Response Time)
	userTicketsBase.Session(&gorm.Session{}).
		Select("COALESCE(AVG(EXTRACT(EPOCH FROM (assigned_at - created_at))), 0)").
		Where("assigned_at IS NOT NULL").
		Row().Scan(&avgRespSec)

	// เวลาแก้ไขปัญหาเฉลี่ย (Resolution Time)
	userTicketsBase.Session(&gorm.Session{}).
		Select("COALESCE(AVG(EXTRACT(EPOCH FROM (resolved_at - assigned_at))), 0)").
		Where("assigned_at IS NOT NULL AND resolved_at IS NOT NULL").
		Row().Scan(&avgResoSec)

	data.Summary.AvgResponseTime = formatDuration(avgRespSec)
	data.Summary.AvgResolutionTime = formatDuration(avgResoSec)

	// --- 6. Stats & Trends ---

	// นับจำนวน Ticket ทั้งหมดของ User ในปีนี้เพื่อคำนวณ %
	var totalTickets int64
	userTicketsBase.Session(&gorm.Session{}).Count(&totalTickets)

	if totalTickets > 0 {
		// Category Stats
		db.Table("tickets").
			Select("categories.name, count(tickets.id) as count, (count(tickets.id) * 100.0 / ?) as percentage", totalTickets).
			Joins("JOIN categories ON categories.id = tickets.category_id").
			Where("tickets.user_id = ? AND tickets.created_at BETWEEN ? AND ?", userID, start, end).
			Where("tickets.deleted_at IS NULL").
			Group("categories.name").
			Scan(&data.CategoryStats)
	}

	// Daily Trend
	db.Table("tickets").
		Select("TO_CHAR(tickets.created_at, 'YYYY-MM-DD') as date, count(tickets.id) as count").
		Where("tickets.user_id = ? AND tickets.created_at BETWEEN ? AND ?", userID, start, end).
		Where("tickets.deleted_at IS NULL").
		Group("date").
		Order("date ASC").
		Scan(&data.DailyTrend)

	return data, nil
}

func GetDashboardAnalyticsByIdOfficer(yearStr string, userID uint) (dtos.DashboardByIdDTO, error) {
	// 1. Initial Data & Null Safety (ป้องกัน JSON คืนค่า null สำหรับ array)
	data := dtos.DashboardByIdDTO{
		CategoryStats: []dtos.CategoryStat{},
		DailyTrend:    []dtos.DailyTrend{},
	}
	db := database.DB

	// 2. จัดการช่วงเวลา (Time Range)
	targetYear := time.Now().Year()
	if y, err := strconv.Atoi(yearStr); err == nil {
		targetYear = y
	}
	// ใช้เวลาเริ่มและจบปีแบบครอบคลุม
	start := time.Date(targetYear, 1, 1, 0, 0, 0, 0, time.Local)
	end := time.Date(targetYear, 12, 31, 23, 59, 59, 999999999, time.Local)

	// 3. สร้าง Base Query สำหรับ Ticket ของ User นี้
	// ระบุ tickets. เพื่อป้องกัน Error: column reference "created_at" is ambiguous
	userTicketsBase := db.Model(&models.Ticket{}).
		Where("tickets.assigned_to = ? AND tickets.created_at BETWEEN ? AND ?", userID, start, end)

	// --- 4. สรุปยอด Cards (Summary) ---

	// นับจำนวน User ทั้งหมดในระบบ (Global)
	var userCount int64
	db.Model(&models.User{}).Count(&userCount)
	data.Summary.UsercalCount = int(userCount)

	// Tickets ที่ User คนนี้ทำสำเร็จแล้ว
	userTicketsBase.Session(&gorm.Session{}).
		Joins("JOIN status ON status.id = tickets.status_id").
		Where("status.name IN ?", []string{"Resolved", "Closed"}).
		Count(&data.Summary.TicketsSolved)

	// งานด่วน (High Priority) ที่ยังปิดไม่ลง
	userTicketsBase.Session(&gorm.Session{}).
		Joins("JOIN priority ON priority.id = tickets.priority_id").
		Joins("JOIN status ON status.id = tickets.status_id").
		Where("priority.name = ? AND status.name NOT IN ?", "High", []string{"Resolved", "Closed"}).
		Count(&data.Summary.CriticalCount)

	// คะแนนความพึงพอใจเฉลี่ย
	userTicketsBase.Session(&gorm.Session{}).
		Where("rating > 0").
		Select("COALESCE(AVG(rating), 0)").
		Row().Scan(&data.Summary.SatisfactionRate)

	// --- 5. Performance Metrics (PostgreSQL Syntax) ---
	var avgRespSec, avgResoSec float64

	// เวลาตอบกลับเฉลี่ย (Response Time)
	userTicketsBase.Session(&gorm.Session{}).
		Select("COALESCE(AVG(EXTRACT(EPOCH FROM (assigned_at - created_at))), 0)").
		Where("assigned_at IS NOT NULL").
		Row().Scan(&avgRespSec)

	// เวลาแก้ไขปัญหาเฉลี่ย (Resolution Time)
	userTicketsBase.Session(&gorm.Session{}).
		Select("COALESCE(AVG(EXTRACT(EPOCH FROM (resolved_at - assigned_at))), 0)").
		Where("assigned_at IS NOT NULL AND resolved_at IS NOT NULL").
		Row().Scan(&avgResoSec)

	data.Summary.AvgResponseTime = formatDuration(avgRespSec)
	data.Summary.AvgResolutionTime = formatDuration(avgResoSec)

	// --- 6. Stats & Trends ---

	// นับจำนวน Ticket ทั้งหมดของ User ในปีนี้เพื่อคำนวณ %
	var totalTickets int64
	userTicketsBase.Session(&gorm.Session{}).Count(&totalTickets)

	if totalTickets > 0 {
		// Category Stats
		db.Table("tickets").
			Select("categories.name, count(tickets.id) as count, (count(tickets.id) * 100.0 / ?) as percentage", totalTickets).
			Joins("JOIN categories ON categories.id = tickets.category_id").
			Where("tickets.assigned_to = ? AND tickets.created_at BETWEEN ? AND ?", userID, start, end).
			Where("tickets.deleted_at IS NULL").
			Group("categories.name").
			Scan(&data.CategoryStats)
	}

	// Daily Trend
	db.Table("tickets").
		Select("TO_CHAR(tickets.created_at, 'YYYY-MM-DD') as date, count(tickets.id) as count").
		Where("tickets.assigned_to = ? AND tickets.created_at BETWEEN ? AND ?", userID, start, end).
		Where("tickets.deleted_at IS NULL").
		Group("date").
		Order("date ASC").
		Scan(&data.DailyTrend)

	return data, nil
}

// formatDuration เปลี่ยนวินาทีเป็น h/m ที่อ่านง่าย
func formatDuration(seconds float64) string {
	if seconds <= 0 {
		return "-"
	}
	h := int(seconds) / 3600
	m := (int(seconds) % 3600) / 60
	if h > 0 {
		return fmt.Sprintf("%dh %dm", h, m)
	}
	return fmt.Sprintf("%dm", m)
}
