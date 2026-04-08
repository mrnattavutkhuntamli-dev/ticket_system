package handlers

import (
	"bytes"
	"errors"
	"fmt"
	"helpdesk/internal/handlers/reports/dtos"
	"helpdesk/internal/services"
	"helpdesk/internal/utils"
	"math"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/xuri/excelize/v2"
)

var validate = validator.New() // global validator
func GetReportOnMonth(c *fiber.Ctx) error {
	payload := new(dtos.SearchPayload)

	if err := c.QueryParser(payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "รูปแบบข้อมูล JSON ไม่ถูกต้อง",
			"details": err.Error(),
		})
	}
	if err := validate.Struct(payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": utils.ValidationError(err),
		})
	}

	month, errM := strconv.Atoi(payload.Month)
	year, errY := strconv.Atoi(payload.Year)

	page, _ := strconv.Atoi(c.Query("page", "1"))     // Default page 1
	limit, _ := strconv.Atoi(c.Query("limit", "100")) // Default limit 10

	if errM != nil || errY != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "เดือนและปีต้องเป็นตัวเลขเท่านั้น (เช่น '1', '2026')",
		})
	}
	//คำนวณช่วงเวลา (เริ่มจากวันที่ 1 ของเดือน จนถึงวันที่ 1 ของเดือนถัดไป)
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	endDate := startDate.AddDate(0, 1, 0)
	results, err := services.ReportOnMonth(startDate, endDate, page, limit)
	if err != nil {
		if errors.Is(err, errors.New("name is already registered")) {
			// ให้ส่ง HTTP 409 Conflict กลับไป ซึ่งเหมาะสมกับ Business Logic นี้
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error":   "ไม่สามารถดึงข้อมูลรายงานได้",
				"details": err.Error(),
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Internal server error occurred during user creation",
			"details": err.Error(),
		})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message":  "successfully!",
		"response": results,
	})
}

func GetReportOnYear(c *fiber.Ctx) error {
	payload := new(dtos.SearchPayloadYear)

	// 1. Parse Query Params
	if err := c.QueryParser(payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "รูปแบบข้อมูลไม่ถูกต้อง",
			"details": err.Error(),
		})
	}

	// 2. Validate Struct (เช่น เช็คว่าส่ง Year มาไหม)
	if err := validate.Struct(payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": utils.ValidationError(err),
		})
	}

	// 3. แปลงค่า Year และตรวจสอบทันที (สำคัญ!)
	year, errY := strconv.Atoi(payload.Year)
	if errY != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "ปีต้องเป็นตัวเลขเท่านั้น (เช่น '2026')",
		})
	}

	// 4. เรียก Service เพื่อดึงรายงาน
	results, err := services.ReportOnYear(year)
	if err != nil {
		// จัดการ Error ตาม Business Logic ของรายงาน
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "เกิดข้อผิดพลาดในการดึงข้อมูลรายงาน",
			"details": err.Error(),
		})
	}

	// 5. ส่งผลลัพธ์กลับ
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":  "Report of year",
		"response": results,
	})
}

func GetTicketSearch(c *fiber.Ctx) error {
	// 1. รับค่าจาก Query
	startDateStr := c.Query("start")
	endDateStr := c.Query("end")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "100"))

	if startDateStr == "" || endDateStr == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "กรุณาระบุวันที่"})
	}

	// 2. Parse วันที่ (ค.ศ. 2006-01-02)
	layout := "2006-01-02"
	start, errS := time.ParseInLocation(layout, startDateStr, time.Local)
	end, errE := time.ParseInLocation(layout, endDateStr, time.Local)

	if errS != nil || errE != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "รูปแบบวันที่ไม่ถูกต้อง"})
	}

	// 3. ตรวจสอบเงื่อนไข "ไม่เกิน 3 เดือน"
	// ใช้ AddDate(ปี, เดือน, วัน) เพื่อความแม่นยำตามปฏิทิน
	maxAllowedEnd := start.AddDate(0, 3, 0)
	if end.After(maxAllowedEnd) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "ไม่อนุญาตให้ค้นหาข้อมูลเกินช่วง 3 เดือน",
		})
	}

	// ตรวจสอบกรณีเลือกวันย้อนกลับ
	if end.Before(start) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "วันที่เริ่มต้นต้องไม่อยู่หลังวันที่สิ้นสุด"})
	}

	// ปรับ end ให้เป็นเวลา 23:59:59 เพื่อให้คลุมข้อมูลทั้งวัน
	end = time.Date(end.Year(), end.Month(), end.Day(), 23, 59, 59, 0, time.Local)

	// 4. เรียก Service (ส่งค่าไป Query)
	results, total, err := services.TicketSearch(start, end, page, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// 5. ส่ง Response กลับพร้อมข้อมูล Pagination
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "successfully!",
		"response": fiber.Map{
			"tickets": results,
			"pagination": fiber.Map{
				"total_records": total,
				"current_page":  page,
				"total_pages":   math.Ceil(float64(total) / float64(limit)),
				"limit":         limit,
			},
		},
	})
}

func ExportTicketsExcel(c *fiber.Ctx) error {
	// 1. รับค่าวันที่เหมือนตอน Search
	startStr := c.Query("start")
	endStr := c.Query("end")

	start, _ := time.Parse("2006-01-02", startStr)
	end, _ := time.Parse("2006-01-02", endStr)
	// ปรับ end time ให้เป็นสิ้นสุดของวัน (23:59:59)
	end = end.Add(24 * time.Hour).Add(-time.Second)

	// 2. ดึงข้อมูล
	tickets, err := services.TicketExportData(start, end)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	// 3. สร้าง Excel
	f := excelize.NewFile()
	sheet := "Tickets"
	f.SetSheetName("Sheet1", sheet)

	// สร้าง Header
	headers := []string{"ID", "วันที่แจ้ง", "หัวข้อ", "ผู้แจ้ง", "แผนก", "ผู้รับผิดชอบ", "สถานะ"}
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, header)
	}

	// ใส่ข้อมูลลงแถวต่างๆ
	for i, t := range tickets {
		row := i + 2
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), t.ID)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), t.CreatedAt.Format("2006-01-02 15:04"))
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), t.Title)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), t.UserName)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", row), t.UserDepartmentName)
		f.SetCellValue(sheet, fmt.Sprintf("F%d", row), t.AssigneeName)
		f.SetCellValue(sheet, fmt.Sprintf("G%d", row), t.StatusName)
	}

	// 4. ตั้งค่า Header เพื่อให้ Browser รู้ว่าเป็นไฟล์ Excel
	c.Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=report-%s.xlsx", startStr))

	// เขียนไฟล์ลง Buffer แล้วส่งออกไป
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return c.Status(500).SendString(err.Error())
	}

	return c.Send(buf.Bytes())
}

func GetDashboardAnalytics(c *fiber.Ctx) error {
	// รับค่า year จาก query string (ถ้าไม่มี services จะใช้ปีปัจจุบันให้อัตโนมัติ)
	year := c.Query("year")

	// เรียก Service
	results, err := services.GetDashboardAnalytics(year)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "ไม่สามารถดึงข้อมูล Dashboard ได้",
			"details": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":  "successfully",
		"response": results,
	})
}

func GetByIdDashboardAnalytics(c *fiber.Ctx) error {
	// รับค่า year จาก query string (ถ้าไม่มี services จะใช้ปีปัจจุบันให้อัตโนมัติ)
	year := c.Query("year")
	userID := c.Locals("user_id").(uint)
	// เรียก Service
	results, err := services.GetDashboardAnalyticsById(year, userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "ไม่สามารถดึงข้อมูล Dashboard ได้",
			"details": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":  "successfully",
		"response": results,
	})
}

func GetByIdOfficerDashboardAnalytics(c *fiber.Ctx) error {
	// รับค่า year จาก query string (ถ้าไม่มี services จะใช้ปีปัจจุบันให้อัตโนมัติ)
	year := c.Query("year")
	assigned_to := c.Locals("user_id").(uint)
	// เรียก Service
	results, err := services.GetDashboardAnalyticsByIdOfficer(year, assigned_to)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "ไม่สามารถดึงข้อมูล Dashboard ได้",
			"details": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":  "successfully",
		"response": results,
	})
}
