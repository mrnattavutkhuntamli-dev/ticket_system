package handlers

import (
	"fmt"
	"helpdesk/internal/handlers/ticket/dtos"
	"helpdesk/internal/services"
	"helpdesk/internal/utils"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

var validate = validator.New() // global validator

func GetTickets(c *fiber.Ctx) error {
	// 1. รับค่า Query Parameters เดิม
	querySearch := c.Query("search")
	queryStatus := c.Query("status")
	queryPriority := c.Query("priority")
	// 2. 📥 รับค่า Pagination Parameters ใหม

	page, _ := strconv.Atoi(c.Query("page", "1"))    // Default page 1
	limit, _ := strconv.Atoi(c.Query("limit", "10")) // Default limit 10

	// 3. ตรวจสอบความถูกต้องของ ID ก่อนส่งไป Service (เหมือนเดิม)
	fmt.Println("Search:", querySearch)
	fmt.Println("Page:", page)
	fmt.Println("Limit:", limit)

	// 4. 🚀 โยนงานไป Service Layer (ส่ง page, limit เพิ่ม)
	tickets, err := services.GetTickets(querySearch, queryStatus, queryPriority, page, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch tickets",
		})
	}

	if (querySearch != "") && tickets.TotalRecords == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User not found with the specified criteria"})
	}
	return c.JSON(fiber.Map{
		"message":  "Tickets List Data",
		"response": tickets, // ⬅️ ส่ง struct ที่มี Pagination Info กลับไป
	})
}

func GetofficerTickets(c *fiber.Ctx) error {
	querySearch := c.Query("search")
	queryStatus := c.Query("status")

	// ใน Controller GetUserTickets
	rawUserID := c.Locals("user_id")
	var userID uint

	switch v := rawUserID.(type) {
	case uint:
		userID = v
	case float64:
		userID = uint(v)
	default:
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized: Invalid User ID type",
		})
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "100"))

	tickets, err := services.GetTicketsServiceOfficer(querySearch, queryStatus, userID, page, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch tickets",
		})
	}
	if (querySearch != "") && tickets.TotalRecords == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User not found with the specified criteria"})
	}
	return c.JSON(fiber.Map{
		"message":  "Tickets List Data",
		"response": tickets, // ⬅️ ส่ง struct ที่มี Pagination Info กลับไป
	})

}

func GetUserTickets(c *fiber.Ctx) error {
	querySearch := c.Query("search")
	queryStatus := c.Query("status")

	// ใน Controller GetUserTickets
	rawUserID := c.Locals("user_id")
	var userID uint

	switch v := rawUserID.(type) {
	case uint:
		userID = v
	case float64:
		userID = uint(v)
	default:
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized: Invalid User ID type",
		})
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "100"))

	tickets, err := services.GetUserTicketsService(querySearch, queryStatus, userID, page, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch tickets",
		})
	}
	if (querySearch != "") && tickets.TotalRecords == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User not found with the specified criteria"})
	}
	return c.JSON(fiber.Map{
		"message":  "Tickets List Data",
		"response": tickets, // ⬅️ ส่ง struct ที่มี Pagination Info กลับไป
	})

}

func GetTicketByID(c *fiber.Ctx) error {
	idParam := c.Params("id")
	ticketID, err := strconv.Atoi(idParam)

	if err != nil || ticketID <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid ticket ID. ID must be a positive integer",
		})
	}

	if ticketID <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Ticket ID must be a positive integer"})
	}
	_, ticketDTO, err := services.GetTicketByID(uint(ticketID))
	if err != nil {
		// เช็คว่า Error เกิดจากหาข้อมูลไม่เจอหรือไม่
		if err == gorm.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "Ticket not found",
			})
		}
		// Error อื่นๆ เช่น Database Connection
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch ticket",
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":  "Ticket Details fetched successfully",
		"response": ticketDTO,
	})
}

func GetTotalTickets(c *fiber.Ctx) error {
	total, err := services.GetTotalTickets()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch total tickets",
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Total tickets fetched successfully",
		"total":   total,
	})
}

func CreateTicket(c *fiber.Ctx) error {
	// 1. ผูกข้อมูลจาก HTTP Request Body ไปยัง Struct
	req := new(dtos.ReqCreateTicket)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	// 2. ตรวจสอบความถูกต้องของข้อมูล (Validation)
	if err := validate.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			fiber.Map{
				"error":   "Validation failed",
				"details": utils.ValidationError(err),
			})
	}

	userID, ok := c.Locals("user_id").(uint) // แปลงจาก interface{} เป็น string ก่อน
	if !ok {
		// ถ้า Assert ไม่ผ่าน ลองเช็คว่าเป็น int หรือไม่ (ขึ้นอยู่กับ middleware ของคุณ)
		// หรือส่ง error กลับไป
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid User ID type"})
	}

	// 3. 🚀 โยนงานไป Service Layer
	createdTicket, err := services.CreateTicket(req, userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(
			fiber.Map{
				"error":   "Failed to create ticket",
				"details": err.Error(),
			})
	}
	// -- แสดงข้อมูล เฉพาะการสร้าง Ticket สำเร็จ --
	response := dtos.ReqCreateTicket{
		ID:          createdTicket.ID,
		Title:       createdTicket.Title,
		Description: createdTicket.Description,
		CategoryID:  createdTicket.CategoryID,
		PriorityID:  createdTicket.PriorityID,
		StatusID:    createdTicket.StatusID,
		UserID:      createdTicket.UserID,
		CreatedAt:   createdTicket.CreatedAt,
	}
	// 4. ส่งกลับ HTTP Response
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message":  "Ticket created successfully",
		"response": response,
	})
}

func UpdateTicket(c *fiber.Ctx) error {
	tickId := c.Params("id")
	id, err := strconv.Atoi(tickId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid status ID format",
		})
	}

	TicketInput := new(dtos.ReqUpdateTicket)
	if err := c.BodyParser(TicketInput); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Cannot parse JSON input",
			"details": err.Error(),
		})
	}

	if err := validate.Struct(TicketInput); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": utils.ValidationError(err),
		})
	}

	updatedticket, err := services.UpdateTicket(uint(id), TicketInput)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to update status",
			"details": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":  "Update Status Success",
		"response": updatedticket,
	})
}

func DeleTickets(c *fiber.Ctx) error {
	ticketID := c.Params("id")
	id, err := strconv.Atoi(ticketID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid ticket ID format ",
			"details": err.Error(),
		})
	}

	results := services.DeleteTickets(uint(id))
	if results != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to delete Tickets",
			"details": results.Error(),
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "delete success",
	})

}
