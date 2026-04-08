package handlers

import (
	"errors"
	"helpdesk/internal/database"
	dtos "helpdesk/internal/handlers/auth/dtos"
	"helpdesk/internal/models"
	"helpdesk/internal/utils"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

var validate = validator.New()

// -----------------------------------------------------
// Handler Definition and Constructor
// -----------------------------------------------------

// AuthHandler Struct: ใช้เก็บ JWT Secret Key
type AuthHandler struct {
	jwtSecret string
}

// NewAuthHandler: Constructor สำหรับสร้าง Handler
// ✅ FIX: เปลี่ยน Type ที่คืนค่าจาก fiber.Handler เป็น *AuthHandler
func NewAuthHandler(secret string) *AuthHandler {
	return &AuthHandler{
		jwtSecret: secret,
	}
}

// -----------------------------------------------------
// 🔑 Auth (Login) Handler
// -----------------------------------------------------

// Auth: ฟังก์ชันหลักในการจัดการ Login Request
func (h *AuthHandler) Auth(c *fiber.Ctx) error {
	// 1. สร้าง Instance ของ DTO และ Parse JSON Body
	ReqLogin := new(dtos.ReqLogin)
	if err := c.BodyParser(ReqLogin); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request format or data type mismatch",
			"details": err.Error(),
		})
	}

	// 2. Validate ข้อมูลเข้า
	if err := validate.Struct(ReqLogin); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": utils.ValidationError(err),
		})
	}

	// 3. ค้นหาผู้ใช้จากฐานข้อมูล
	var user models.User
	result := database.DB.Where("email = ?", ReqLogin.Email).First(&user)

	// 4. จัดการข้อผิดพลาดในการค้นหา
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": "Invalid credentials",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Database error",
			"details": result.Error.Error(),
		})
	}

	// 5. ตรวจสอบรหัสผ่าน
	if !utils.CheckPasswordHash(ReqLogin.Password, user.PasswordHash) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"message": "Invalid credentials",
		})
	}

	// 6. สร้าง JWT
	token, err := utils.CreateJWT(user, h.jwtSecret)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not create authentication token",
		})
	}

	// 6.5 ✅ บันทึก Log การเข้าสู่ระบบสำเร็จ (Success Log)
	utils.LogLoginAttempt(database.DB, user.ID, c.IP(), c.Get("User-Agent"), true)

	// 7. ตั้งค่า JWT ใน HTTP-Only Cookie
	c.Cookie(&fiber.Cookie{
		Name:     "access_jwt", // ต้องเป็นชื่อคงที่เพื่อให้ Logout ลบได้
		Value:    token,
		Expires:  time.Now().Add(time.Hour * 24 * 7),
		HTTPOnly: true,
		Secure:   false, // เปลี่ยนเป็น true เมื่อใช้งานจริง
		SameSite: "Lax",
	})

	// 8. ส่ง Token กลับ
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":   "Login successful",
		"user_id":   user.ID,
		"token":     token,
		"role":      user.Role,
		"is_active": user.IsActive,
	})
}

// -----------------------------------------------------
// 🚪 Logout Handler
// -----------------------------------------------------

// Logout: จัดการการออกจากระบบของผู้ใช้
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	// การ Logout คือการบังคับให้ Cookie หมดอายุทันที
	c.Cookie(&fiber.Cookie{
		Name:     "access_jwt",
		Value:    "",
		Expires:  time.Now().Add(-time.Hour),
		HTTPOnly: true,
	})

	// ส่ง Response กลับ
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Logout successful",
	})
}
