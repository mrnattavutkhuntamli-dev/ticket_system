package middleware

import "github.com/gofiber/fiber/v2"

// ในไฟล์ internal/middleware/role_check.go (หรือรวมใน auth_required.go)

// JWTRoleCheck: สร้าง Fiber Handler ที่ตรวจสอบ Role ใน c.Locals
func JWTRoleCheck(requiredRole string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// ดึง Role ที่ถูกเก็บไว้ใน AuthRequired Middleware
		role := c.Locals("role")

		// 1. ตรวจสอบว่ามี Role ไหม
		if role == nil {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Role information missing in context (Middleware order error)",
			})
		}

		// 2. ตรวจสอบ Role ว่าตรงกับที่ต้องการหรือไม่
		if role.(string) != requiredRole {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Access denied: Insufficient privileges",
			})
		}

		// ผ่านการตรวจสอบ ดำเนินการต่อไป
		return c.Next()
	}
}
