package handlers

import (
	"errors"
	"helpdesk/internal/handlers/status/dtos"
	"helpdesk/internal/services"
	"helpdesk/internal/utils"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

var validate = validator.New() // global validator

func GetStatus(c *fiber.Ctx) error {

	querySearch := c.Query("search")

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	paginationResult, err := services.GetStatus(querySearch, page, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch status due to server error"})
	}

	if (querySearch != "") && paginationResult.TotalRecords == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Status not found with the specified criteria"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":  "Status List Data",
		"response": paginationResult,
	})
}

func CreateStatus(c *fiber.Ctx) error {
	// Implementation for creating status
	statusInput := new(dtos.ReqStatus)

	if err := c.BodyParser(statusInput); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request format or data type mismatch",
			"details": err.Error(),
		})
	}
	if err := validate.Struct(statusInput); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": utils.ValidationError(err),
		})
	}

	saveStatus, err := services.CreateStatus(statusInput)
	if err != nil {
		// 5. จัดการ Error เฉพาะทาง (Specific Error Handling)

		// 5.1 🚨 จัดการ Email ซ้ำ (Conflict Error)
		if errors.Is(err, errors.New("name is already registered")) {
			// ให้ส่ง HTTP 409 Conflict กลับไป ซึ่งเหมาะสมกับ Business Logic นี้
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error":   "Status creation failed",
				"details": err.Error(),
			})
		}

		// 5.2 🛑 จัดการ Error อื่นๆ (Internal Server Error)
		// เช่น Hashing Failed หรือ DB Connection Error
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Internal server error occurred during user creation",
			"details": err.Error(),
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":  "Create Status Success",
		"response": saveStatus,
	})
}
func UpdateStatus(c *fiber.Ctx) error {
	statusID := c.Params("id")
	id, err := strconv.Atoi(statusID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid status ID format",
		})
	}

	StatusInput := new(dtos.ReqUpdateStatus)

	// ✅ 1. ต้องมี BodyParser เพื่ออ่านค่าจาก JSON body
	if err := c.BodyParser(StatusInput); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Cannot parse JSON input",
			"details": err.Error(),
		})
	}

	// 2. Validate ข้อมูล (ถ้าใช้ Validator)
	if err := validate.Struct(StatusInput); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": utils.ValidationError(err),
		})
	}

	// 3. เรียก Service
	updatedStatus, err := services.UpdateStatus(uint(id), StatusInput)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to update status",
			"details": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":  "Update Status Success",
		"response": updatedStatus,
	})
}
func DeleteStatus(c *fiber.Ctx) error {
	// Implementation for deleting status
	Status_id := c.Params("id")
	id, err := strconv.Atoi(Status_id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid status ID format",
			"details": err.Error(),
		})
	}
	err = services.DeleteStatus(uint(id))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to delete status",
			"details": err.Error(),
		})
	}
	return nil
}
