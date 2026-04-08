package handlers

import (
	"errors"
	"helpdesk/internal/handlers/department/dtos"
	"helpdesk/internal/services"
	"helpdesk/internal/utils"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

var validate = validator.New() // global validator

func GetDepartment(c *fiber.Ctx) error {

	// 1.รับค่า Query Params เดิม
	queryID := c.Query("id")
	queryName := c.Query("name")
	queryDescription := c.Query("Descripton")

	// 2 รัับค่า Pagination Parameters ใหม่
	page, _ := strconv.Atoi(c.Query("page", "1"))    // กำหนดค่าเริ่มต้นเป็น 1
	limit, _ := strconv.Atoi(c.Query("limit", "10")) // กำหนดค่าแสดงข้อมูลไม่เกิน 10 กรณีที่ไม่มีค่า

	// 3. ตรวจสอบความถูกต้องขง ID ก่อนส่งไป Service เหมือนเดิม
	if queryID != "" {
		if _, err := strconv.ParseUint(queryID, 10, 64); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid user ID format in query",
			})
		}
	}

	// 4 โยนงานไป Service Layer ส่ง page limit อื่นๆ
	paginationResult, err := services.GetDepartmentAll(queryID, queryName, queryDescription, page, limit)
	// 5. จัดการ Error จาก Service Layer
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch users due to server error"})
	}

	// 6. จัดการกรณีไม่พบข้อมูล (No Content / Not Found)
	// ถ้ามีการระบุเงื่อนไขการค้นหา และไม่พบข้อมูล
	if (queryID != "" || queryName != "" || queryDescription != "") && paginationResult.TotalRecords == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User not found with the specified criteria"})
	}

	// 7. คืนค่า HTTP Response (ส่ง PaginationResult ทั้งก้อน)
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":  "Departments List Data",
		"response": paginationResult, // ⬅️ ส่ง struct ที่มี Pagination Info กลับไป
	})

}

func CreateDepartment(c *fiber.Ctx) error {
	inputReq := new(dtos.ReqDepartment)

	if err := c.BodyParser(inputReq); err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"error":   "Invalid request frmat or data type mismatch",
			"details": err.Error(),
		})
	}

	// Validate ก่อนส่งข้อมูล
	if err := validate.Struct(inputReq); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": utils.ValidationError(err),
		})
	}

	createdDepartment, err := services.CreateDepartment(inputReq)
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
		"message":  "Register Department successfully!",
		"response": createdDepartment,
	})

}

func Updated(c *fiber.Ctx) error {
	// รับค่า Params id ที่ถูกส่งมา
	deptID := c.Params("id")

	//แปลง string จาก Params ให้เป็น unit ด้วย strconv.Atoi
	id, err := strconv.Atoi(deptID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid department id formart",
		})
	}
	// รับค่าจาก dtos ที่
	deptInput := new(dtos.ReqUpdateDept)
	if err := c.BodyParser(&deptInput); err != nil {
		// 400 Bad Request
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request format or data type mismatch",
			"details": err.Error(),
		})
	}

	// Validate ก่อนส่งข้อมูล
	if err := validate.Struct(deptInput); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": utils.ValidationError(err),
		})
	}

	deptUpdate, err := services.UpdateDept(uint(id), deptInput)
	if err != nil {
		// 5. จัดการ Error เฉพาะทาง (Specific Error Handling)

		// 5.1 🚨 จัดการ Name ซ้ำ (Conflict Error)
		if errors.Is(err, errors.New("department name is already registered")) {
			// ให้ส่ง HTTP 409 Conflict กลับไป ซึ่งเหมาะสมกับ Business Logic นี้
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error":   "Department creation failed",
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
		"response": deptUpdate,
	})
}

func DeleteDept(c *fiber.Ctx) error {
	// 1.ดึงค่า id จากผู้ใช้ url parameter
	deptId := c.Params("id")

	// 2. ⚠️ แก้ไข: ตรวจสอบว่ามี ID ถูกส่งมาหรือไม่ และแปลงเป็นตัวเลข
	if deptId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Department ID is required in the path",
		})
	}

	id, err := strconv.Atoi(deptId)

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid department id formart",
		})
	}

	// 3.🚀 เรียกใช้ Service Layer เพื่อดำเนินการลบ
	err = services.DeptDelete(uint(id))
	if err != nil {
		// 4.1 🚫 จัดการ User Not Found
		if errors.Is(err, errors.New("department  not found")) {
			// 404 Not Found: ไม่พบผู้ใช้คนนี้
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"message": "Department not found",
			})
		}

		// 4.2 🛑 จัดการ Error อื่นๆ (Internal Server Error)
		// เช่น DB Connection Error, Foreign Key Constraint Violation (ถ้ามีการลบ)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete Department due to server error",
			"details": err.Error(),
		})
	}

	// 5. ส่งค่า response กลับไปว่าลบข้อมูลสำเร็จ
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Delete department successfully!",
	})
}
