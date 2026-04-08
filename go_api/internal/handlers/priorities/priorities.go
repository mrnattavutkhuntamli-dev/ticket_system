package handlers

import (
	"errors"
	"helpdesk/internal/handlers/priorities/dtos"
	"helpdesk/internal/services"
	"helpdesk/internal/utils"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

var validate = validator.New() // global validator

func GetPriorities(c *fiber.Ctx) error {
	//1. รับ params สำหรับค้นหา name
	querySearch := c.Query("search")

	// 2.รับค่า Pagination Parameters ใหม่
	page, _ := strconv.Atoi(c.Query("page", "1"))    // Default page 1
	limit, _ := strconv.Atoi(c.Query("limit", "10")) // Default limit 10

	// 3. ตรวจสอบความถูกต้องขง ID ก่อนส่งไป Service เหมือนเดิม

	// 4 โยนงานไป Service Layer ส่ง page limit อื่นๆ
	paginationResult, err := services.GetPriorities(querySearch, page, limit)
	// 5. จัดการ Error จาก Service Layer
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch priorities due to server error"})
	}

	// 7. คืนค่า HTTP Response (ส่ง PaginationResult ทั้งก้อน)
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":  "Priorities List Data",
		"response": paginationResult, // ⬅️ ส่ง struct ที่มี Pagination Info กลับไป
	})
}

func CreatePrioritie(c *fiber.Ctx) error {
	// 1. สร้าง Instance ของ DTO (ต้องใช้ Pointer)
	ReqInput := new(dtos.ReqCreatePrio)
	// 2. Parse/Bind JSON Body เข้าสู่ userInput
	if err := c.BodyParser(ReqInput); err != nil {
		// 400 Bad Request: ถ้า JSON ผิดรูปแบบ หรือ Field ไม่ตรง
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request format or data type mismatch",
			"details": err.Error(),
		})
	}

	// Validate ก่อนส่งข้อมูล
	if err := validate.Struct(ReqInput); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": utils.ValidationError(err),
		})
	}

	// 4. เรียกใช้ Service เพื่อประมวลผล (Hashing & DB Saving)
	createdPrioritie, err := services.CreatePrioritie(ReqInput)
	if err != nil {
		// 5. จัดการ Error เฉพาะทาง (Specific Error Handling)

		// 5.1 🚨 จัดการ Email ซ้ำ (Conflict Error)
		if errors.Is(err, errors.New("name is already registered")) {
			// ให้ส่ง HTTP 409 Conflict กลับไป ซึ่งเหมาะสมกับ Business Logic นี้
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error":   "Priorities creation failed",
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
	// 6. ส่ง Response กลับไป
	// 201 Created: ส่งข้อมูลผู้ใช้ที่ถูกสร้าง (ซึ่งไม่มี PasswordHash แล้ว)
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message":  "Register successfully!",
		"response": createdPrioritie,
	})
}

func UpdatePrioritie(c *fiber.Ctx) error {
	// รับค่า id
	PrioID := c.Params("id")

	// แปลง string จาก params ให้เป็น unit ด้วย strconv.Atoi() หรือ strconv.ParseUint()
	id, err := strconv.Atoi(PrioID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"erro": "Invalid priorities ID formart",
		})
	}

	ReqInput := new(dtos.ReqUpdatePrio)

	if err := c.BodyParser(&ReqInput); err != nil {
		// 400 Bad Request: ถ้า JSON ผิดรูปแบบ หรือ Field ไม่ตรง
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request format or data type mismatch",
			"details": err.Error(),
		})
	}

	// Validate ก่อนส่งข้อมูล
	if err := validate.Struct(ReqInput); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": utils.ValidationError(err),
		})
	}

	updatePrioritie, err := services.UpdatePrioritie(uint(id), ReqInput)

	if err != nil {
		// 5. จัดการ Error เฉพาะทาง (Specific Error Handling)

		// 5.1 🚨 จัดการ Email ซ้ำ (Conflict Error)
		if errors.Is(err, errors.New("name is already registered")) {
			// ให้ส่ง HTTP 409 Conflict กลับไป ซึ่งเหมาะสมกับ Business Logic นี้
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error":   "Priorities creation failed",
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
		"message":  "Updated successfully!",
		"response": updatePrioritie,
	})
}

func DeletePrioritie(c *fiber.Ctx) error {
	// 1. ดึงค่า id ของผู้ใช้จาก URL parameter
	PrioIDStr := c.Params("id") // c.Params() คืนค่า string

	// 2. ⚠️ แก้ไข: ตรวจสอบว่ามี ID ถูกส่งมาหรือไม่ และแปลงเป็นตัวเลข
	if PrioIDStr == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Priorities ID is required in the path",
		})
	}

	id, err := strconv.ParseUint(PrioIDStr, 10, 64)
	if err != nil {
		// 400 Bad Request: ถ้า ID ที่ส่งมาไม่ใช่ตัวเลข
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid priorities ID format",
		})
	}

	// 3. 🚀 เรียกใช้ Service Layer เพื่อดำเนินการลบ
	err = services.DeletePrioritie(uint(id)) // ส่ง ID ที่เป็นตัวเลขไป

	// 4. จัดการ Error จาก Service Layer
	if err != nil {
		// 4.1 🚫 จัดการ User Not Found
		if errors.Is(err, errors.New("user not found")) {
			// 404 Not Found: ไม่พบผู้ใช้คนนี้
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"message": "Prioritie not found",
			})
		}

		// 4.2 🛑 จัดการ Error อื่นๆ (Internal Server Error)
		// เช่น DB Connection Error, Foreign Key Constraint Violation (ถ้ามีการลบ)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete prioritie due to server error",
			"details": err.Error(),
		})
	}

	// 5. ส่งค่า response กลับไปว่าลบข้อมูลสำเร็จ
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Delete Prioritie successfully!",
	})
}
