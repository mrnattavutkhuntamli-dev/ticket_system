package handlers

import (
	"errors"
	"helpdesk/internal/handlers/categories/dtos"
	"helpdesk/internal/services"
	"helpdesk/internal/utils"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

var validate = validator.New() // global validator

func GetCat(c *fiber.Ctx) error {
	// 1. รับค่า Query Params  กรณีต้องการค้นหา
	queryID := c.Query("id")
	queryName := c.Query("name")
	queryDescription := c.Query("descripton")

	// 2. รับค่า Pagination Parameters ใหม่
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	// 3. ตรวจสอบ ID: ถ้ามี queryID ส่งมา ให้ตรวจสอบว่าเป็นตัวเลขที่ถูกต้องหรือไม่
	if queryID != "" {
		// พยายามแปลง queryID (string) เป็น uint64 เพื่อยืนยัน format
		if _, err := strconv.ParseUint(queryID, 10, 64); err != nil {
			// หากแปลงไม่ได้ (format ผิด) ให้คืนค่า HTTP 400 Bad Request
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid user ID format in query",
			})
		}
	}

	// โยนงานไป Service Layer ส่ง page limit อื่นๆ
	paginationResult, err := services.GetCat(queryID, queryName, queryDescription, page, limit)
	// 4. จัดการ Error จาก Service Layer
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch users due to server error",
		})
	}

	// 5. จัดการกรณีไม่พบข้อมูล (No Content / Not Found)
	// ถ้ามีการระบุเงื่อนไขการค้นหา และไม่พบข้อมูล
	if (queryID != "" || queryName != "" || queryDescription != "") && paginationResult.TotalRecords == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User not found with the specified criteria"})
	}

	// 7. คืนค่า HTTP Response (ส่ง PaginationResult ทั้งก้อน)
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":  "Categories List Data",
		"response": paginationResult, // ⬅️ ส่ง struct ที่มี Pagination Info กลับไป
	})

}

func CreateCat(c *fiber.Ctx) error {
	// 1.สร้าง Instance ของ DTO
	ReqInput := new(dtos.ReqCreateCat)

	// 2. Parse/Bind json body เข้าสู่ Req
	if err := c.BodyParser(ReqInput); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request format or data type mismatch",
			"details": err.Error(),
		})
	}

	// 3. Validate ก่อนส่งข้อมูลไปยัง Service
	if err := validate.Struct(ReqInput); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": utils.ValidationError(err),
		})
	}

	// 4.เรียกใช้ Service เพื่อประมวลผล
	CreateCat, err := services.CreateCat(ReqInput)
	if err != nil {
		// 5. จัดการ Error เฉพาะทาง (Specific Error Handling)

		// 5.1 🚨 จัดการ Email ซ้ำ (Conflict Error)
		if errors.Is(err, errors.New("name is already registered")) {
			// ให้ส่ง HTTP 409 Conflict กลับไป ซึ่งเหมาะสมกับ Business Logic นี้
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error":   "Categories creation failed",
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
		"response": CreateCat,
	})
}
func UpdatedCat(c *fiber.Ctx) error {
	// รับค่า Params id ที่ถูกส่งมา
	catID := c.Params("id")

	//แปลง string จาก Params ให้เป็น unit ด้วย strconv.Atoi
	id, err := strconv.Atoi(catID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid categories id formart",
		})
	}
	// รับค่าจาก dtos ที่
	catInput := new(dtos.ReqUpdateCat)
	if err := c.BodyParser(&catInput); err != nil {
		// 400 Bad Request
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request format or data type mismatch",
			"details": err.Error(),
		})
	}

	// Validate ก่อนส่งข้อมูล
	if err := validate.Struct(catInput); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": utils.ValidationError(err),
		})
	}

	catUpdate, err := services.UpdateCat(uint(id), catInput)
	if err != nil {
		// 5. จัดการ Error เฉพาะทาง (Specific Error Handling)

		// 5.1 🚨 จัดการ Name ซ้ำ (Conflict Error)
		if errors.Is(err, errors.New("categories name is already registered")) {
			// ให้ส่ง HTTP 409 Conflict กลับไป ซึ่งเหมาะสมกับ Business Logic นี้
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error":   "Categories creation failed",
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
		"response": catUpdate,
	})
}

func DeleteCat(c *fiber.Ctx) error {
	// 1.ดึงค่า id จากผู้ใช้ url parameter
	catId := c.Params("id")

	// 2. ⚠️ แก้ไข: ตรวจสอบว่ามี ID ถูกส่งมาหรือไม่ และแปลงเป็นตัวเลข
	if catId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Categories ID is required in the path",
		})
	}

	id, err := strconv.Atoi(catId)

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid categories id formart",
		})
	}

	// 3.🚀 เรียกใช้ Service Layer เพื่อดำเนินการลบ
	err = services.DeleteCat(uint(id))
	if err != nil {
		// 4.1 🚫 จัดการ User Not Found
		if errors.Is(err, errors.New("categories  not found")) {
			// 404 Not Found: ไม่พบผู้ใช้คนนี้
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"message": "Categories not found",
			})
		}

		// 4.2 🛑 จัดการ Error อื่นๆ (Internal Server Error)
		// เช่น DB Connection Error, Foreign Key Constraint Violation (ถ้ามีการลบ)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete categories due to server error",
			"details": err.Error(),
		})
	}

	// 5. ส่งค่า response กลับไปว่าลบข้อมูลสำเร็จ
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Delete categories successfully!",
	})
}
