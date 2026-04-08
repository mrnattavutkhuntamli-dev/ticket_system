package handlers

import (
	"errors"
	"helpdesk/internal/handlers/user/dtos"
	"helpdesk/internal/services"
	"helpdesk/internal/utils"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

var validate = validator.New() // global validator

// GetUsers เป็น Handler function ที่รับ HTTP Request เพื่อดึงข้อมูลผู้ใช้
// รองรับการค้นหาด้วย Query Parameter: id, name, และ email
func GetUsers(c *fiber.Ctx) error {
	// 1. รับค่า Query Parameters เดิม
	querySearch := c.Query("search")
	queryIsActive := c.Query("is_active")

	queryRole := c.Query("role")
	queryDepartmentId := c.Query("department_id")

	// 2. 📥 รับค่า Pagination Parameters ใหม่
	page, _ := strconv.Atoi(c.Query("page", "1"))    // Default page 1
	limit, _ := strconv.Atoi(c.Query("limit", "10")) // Default limit 10

	// 3. ตรวจสอบความถูกต้องของ ID ก่อนส่งไป Service (เหมือนเดิม)

	// 4. 🚀 โยนงานไป Service Layer (ส่ง page, limit เพิ่ม)
	paginationResult, err := services.GetUsers(querySearch, queryIsActive, queryRole, queryDepartmentId, page, limit)

	// 5. จัดการ Error จาก Service Layer
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch users due to server error"})
	}

	// 6. จัดการกรณีไม่พบข้อมูล (No Content / Not Found)
	// ถ้ามีการระบุเงื่อนไขการค้นหา และไม่พบข้อมูล
	if (querySearch != "" || queryDepartmentId != "") && paginationResult.TotalRecords == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User not found with the specified criteria"})
	}

	// 7. คืนค่า HTTP Response (ส่ง PaginationResult ทั้งก้อน)
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":  "Users List Data",
		"response": paginationResult, // ⬅️ ส่ง struct ที่มี Pagination Info กลับไป
	})
}
func GetOfficer(c *fiber.Ctx) error {
	results, err := services.Getofficers()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":  "Failed to fetch users due to server error",
			"detail": err.Error(),
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":  "Officer List Data",
		"response": results,
	})
}
func GetUserByID(c *fiber.Ctx) error {
	// รับค่า id
	userID := c.Params("id")
	// แปลง string จาก params ให้เป็น unit ด้วย strconv.Atoi() หรือ strconv.ParseUint()
	id, err := strconv.Atoi(userID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid user ID formart",
		})
	}

	user, err := services.GetUserByID(uint(id))
	if err != nil {
		if errors.Is(err, errors.New("user not found")) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "User not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch user due to server error",
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":  "User Data",
		"response": user,
	})
}

func CreateUser(c *fiber.Ctx) error {
	// 1. สร้าง Instance ของ DTO (ต้องใช้ Pointer)
	userInput := new(dtos.UserCreateRequest)
	// 2. Parse/Bind JSON Body เข้าสู่ userInput

	if err := c.BodyParser(userInput); err != nil {
		// 400 Bad Request: ถ้า JSON ผิดรูปแบบ หรือ Field ไม่ตรง
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request format or data type mismatch",
			"details": err.Error(),
		})
	}

	// Validate ก่อนส่งข้อมูล
	if err := validate.Struct(userInput); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": utils.ValidationError(err),
		})
	}

	// 4. เรียกใช้ Service เพื่อประมวลผล (Hashing & DB Saving)
	createdUser, err := services.CreateUser(userInput)
	if err != nil {
		// 5. จัดการ Error เฉพาะทาง (Specific Error Handling)

		// 5.1 🚨 จัดการ Email ซ้ำ (Conflict Error)
		if errors.Is(err, errors.New("email is already registered")) {
			// ให้ส่ง HTTP 409 Conflict กลับไป ซึ่งเหมาะสมกับ Business Logic นี้
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error":   "User creation failed",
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
		"response": createdUser,
	})
}

func UpdateUser(c *fiber.Ctx) error {
	// รับค่า id
	userID := c.Params("id")

	// แปลง string จาก params ให้เป็น unit ด้วย strconv.Atoi() หรือ strconv.ParseUint()
	id, err := strconv.Atoi(userID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"erro": "Invalid user ID formart",
		})
	}

	UserInput := new(dtos.UserUpdateRequest)

	if err := c.BodyParser(&UserInput); err != nil {
		// 400 Bad Request: ถ้า JSON ผิดรูปแบบ หรือ Field ไม่ตรง
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request format or data type mismatch",
			"details": err.Error(),
		})
	}

	// Validate ก่อนส่งข้อมูล
	if err := validate.Struct(UserInput); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": utils.ValidationError(err),
		})
	}

	updateUser, err := services.UpdateUser(uint(id), UserInput)

	if err != nil {
		// 5. จัดการ Error เฉพาะทาง (Specific Error Handling)

		// 5.1 🚨 จัดการ Email ซ้ำ (Conflict Error)
		if errors.Is(err, errors.New("email is already registered")) {
			// ให้ส่ง HTTP 409 Conflict กลับไป ซึ่งเหมาะสมกับ Business Logic นี้
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error":   "User creation failed",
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
		"response": updateUser,
	})
}

func ActivateUser(c *fiber.Ctx) error {
	userID := c.Params("id")

	id, err := strconv.Atoi(userID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid user ID format",
		})
	}

	// เรียกใช้ Service ที่ทำ Unscoped Restore
	updatedUser, err := services.RestoreUser(uint(id))

	if err != nil {
		// กรณีไม่พบ user
		if err.Error() == "user not found" {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "User not found or ID is incorrect",
			})
		}
		// กรณี error อื่นๆ
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Internal server error occurred during restoration",
			"details": err.Error(),
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "User restored and activated successfully!",
		"user":    updatedUser,
	})
}
func DeleteUser(c *fiber.Ctx) error {
	// 1. ดึงค่า id ของผู้ใช้จาก URL parameter
	userIDStr := c.Params("id") // c.Params() คืนค่า string

	// 2. ⚠️ แก้ไข: ตรวจสอบว่ามี ID ถูกส่งมาหรือไม่ และแปลงเป็นตัวเลข
	if userIDStr == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "User ID is required in the path",
		})
	}

	id, err := strconv.ParseUint(userIDStr, 10, 64)
	if err != nil {
		// 400 Bad Request: ถ้า ID ที่ส่งมาไม่ใช่ตัวเลข
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid user ID format",
		})
	}

	// 3. 🚀 เรียกใช้ Service Layer เพื่อดำเนินการลบ
	err = services.DeleteUser(uint(id)) // ส่ง ID ที่เป็นตัวเลขไป

	// 4. จัดการ Error จาก Service Layer
	if err != nil {
		// 4.1 🚫 จัดการ User Not Found
		if errors.Is(err, errors.New("user not found")) {
			// 404 Not Found: ไม่พบผู้ใช้คนนี้
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"message": "User not found",
			})
		}

		// 4.2 🛑 จัดการ Error อื่นๆ (Internal Server Error)
		// เช่น DB Connection Error, Foreign Key Constraint Violation (ถ้ามีการลบ)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete user due to server error",
			"details": err.Error(),
		})
	}

	// 5. ส่งค่า response กลับไปว่าลบข้อมูลสำเร็จ
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Delete user successfully!",
	})

}
