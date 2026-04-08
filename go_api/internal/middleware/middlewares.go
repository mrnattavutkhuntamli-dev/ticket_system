package middleware

import (
	"errors" // สำหรับ errors.Is
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

// -----------------------------------------------------
// Handler Constructor Pattern (Dependency Injection)
// -----------------------------------------------------

// AuthMiddleware Struct: ใช้เก็บ JWT Secret Key
type AuthMiddleware struct {
	jwtSecret []byte
}

// NewAuthMiddleware: Constructor สำหรับสร้าง Middleware Instance
// รับ Secret Key เข้ามาตั้งแต่เริ่มต้น
func NewAuthMiddleware(secret string) *AuthMiddleware {
	return &AuthMiddleware{
		jwtSecret: []byte(secret),
	}
}

// -----------------------------------------------------
// 🛡️ AuthRequired Method (The Middleware Logic)
// -----------------------------------------------------

// AuthRequired ตรวจสอบความถูกต้องของ JWT Token ที่ส่งมาใน Header
func (m *AuthMiddleware) AuthRequired(c *fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Missing Authorization header",
		})
	}

	// 1. ✅ แก้ไข: ใช้ strings.Split เพื่อแยก Bearer Token อย่างปลอดภัย
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid Authorization header format. Must be 'Bearer <token>'",
		})
	}
	tokenString := parts[1]

	// 2. Parse และตรวจสอบ Token ด้วย Secret Key ที่ถูก Inject
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		// ตรวจสอบว่าใช้ signing method แบบ HMAC (HS256)
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		// ส่งคืน Secret Key
		return m.jwtSecret, nil // ✅ ใช้ Secret Key ที่ถูก Inject
	})

	// 3. จัดการข้อผิดพลาดในการตรวจสอบ Token
	if err != nil || !token.Valid {
		// จัดการ Error เฉพาะทาง (เช่น Token หมดอายุ)
		if errors.Is(err, jwt.ErrTokenExpired) || errors.Is(err, jwt.ErrTokenNotValidYet) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Token expired or not valid yet",
			})
		}
		// ข้อผิดพลาดอื่นๆ (เช่น ลายเซ็นไม่ถูกต้อง)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid token",
		})
	}

	// 4. Token ถูกต้อง! ดึงข้อมูล Claims ออกมาอย่างปลอดภัย
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve token claims",
		})
	}

	// 5. ✅ แก้ไข: ดึงและเก็บค่า claims อย่างปลอดภัยใน c.Locals
	userIDFloat, ok := claims["user_id"].(float64)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "User ID claim missing or invalid"})
	}
	userRole, ok := claims["role"].(string)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Role claim missing or invalid"})
	}

	// เก็บค่าไว้ใน c.Locals
	c.Locals("user_id", uint(userIDFloat))
	c.Locals("role", userRole)
	c.Locals("token_exp", time.Unix(int64(claims["exp"].(float64)), 0)) // เก็บเวลาหมดอายุ

	// ดำเนินการต่อไปยัง Handler ถัดไป
	return c.Next()
}
