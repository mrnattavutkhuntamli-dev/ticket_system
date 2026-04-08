package main

import (
	"helpdesk/config"
	"helpdesk/internal/database"
	"helpdesk/internal/routes"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	// 🚩 1. โหลด Configuration ทั้งหมดจาก .env เพียงครั้งเดียว
	cfg := config.LoadConfig()

	// 2. เชื่อมต่อฐานข้อมูล (ต้องใช้ config)
	// ในสถานการณ์จริง database.ConnectDB ควรรับ cfg เข้ามาเพื่อใช้งาน
	database.ConnectDB(cfg)

	app := fiber.New()

	// 3. Middlewares
	app.Use(cors.New())
	app.Use(logger.New())
	app.Use(helmet.New())

	// 4. ตั้งค่า Routes: ส่ง cfg เข้าไปเพื่อใช้ในการ Inject JWT Secret
	routes.SetupRoutes(app, cfg)

	// 5. Start Server
	log.Fatal(app.Listen(":" + cfg.Port))
}

// DUMMY Placeholder (จำลองการเชื่อมต่อ DB)
// ในสถานการณ์จริง ต้องมีไฟล์ database/database.go
func ConnectDB(cfg config.Config) {
	log.Println("Database connection simulated. Using DB:", cfg.DBName)
}
