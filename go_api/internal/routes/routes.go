package routes

import (
	"helpdesk/config"
	authHandler "helpdesk/internal/handlers/auth" // Import package Auth Handler
	cat "helpdesk/internal/handlers/categories"
	dept "helpdesk/internal/handlers/department"
	prio "helpdesk/internal/handlers/priorities"
	reports "helpdesk/internal/handlers/reports"
	handlersStatus "helpdesk/internal/handlers/status"
	aTicket "helpdesk/internal/handlers/ticket"
	handlers "helpdesk/internal/handlers/user"
	authMiddleware "helpdesk/internal/middleware"

	"github.com/gofiber/fiber/v2"
	// ควรมีการ Import package ที่มี JWT Middleware (เช่น "helpdesk/internal/middleware")
)

// SetupRoutes รับ App instance และ Config struct เข้ามา
// ฟังก์ชันนี้จะจัดการการตั้งค่าเส้นทางทั้งหมด
func SetupRoutes(app *fiber.App, cfg config.Config) {

	api := app.Group("/api")

	// -----------------------------------------------------
	// Authentication Route (Login/Logout)
	// -----------------------------------------------------

	// 1. สร้าง Auth Handler Instance หลัก โดยใช้ Constructor และส่ง JWT Secret Key เข้าไป
	// NOTE: ต้องมั่นใจว่า authHandler.NewAuthHandler คืนค่าเป็น *authHandler.AuthHandler
	authController := authHandler.NewAuthHandler(cfg.JWTSECRET)

	// 2. ✅ สร้าง Middleware Instance (สำหรับตรวจสอบ JWT)
	jwtMiddleware := authMiddleware.NewAuthMiddleware(cfg.JWTSECRET)

	// 2. กำหนด Route สำหรับ Login และ Logout โดยเรียกใช้ Method จาก Instance
	api.Post("/auth", authController.Auth)     // ✅ Corrected: เรียกใช้ Method Auth() บน Instance
	api.Post("/logout", authController.Logout) //

	api.Get("/status", handlersStatus.GetStatus)
	//  ✅ Corrected: เรียกใช้ Method Logout() บน Instance
	api.Post("/users", handlers.CreateUser)

	// -----------------------------------------------------
	// 🚩 GROUP 1: ADMIN ROUTES (เส้นทางสำหรับผู้ดูแลระบบ)
	// -----------------------------------------------------

	protected := api.Group("/protected", jwtMiddleware.AuthRequired)
	protected.Get("/users/:id", handlers.GetUserByID)
	protected.Get("/status", handlersStatus.GetStatus)
	protected.Get("/categories", cat.GetCat)
	protected.Get("/priorities", prio.GetPriorities)
	protected.Get("/officer", handlers.GetOfficer)

	// admin := api.Group("/admin", middleware.JWTRoleCheck("admin"))
	// เส้นทางเหล่านี้ควรได้รับการป้องกันด้วย JWT Middleware ที่ตรวจสอบสิทธิ์ 'admin'
	admin := api.Group("/admin",
		jwtMiddleware.AuthRequired,           // 1. ตรวจสอบว่า Token ถูกต้อง
		authMiddleware.JWTRoleCheck("admin"), // 2. ตรวจสอบว่า Role ใน Token คือ 'admin'
	)

	// Sub-group สำหรับจัดการผู้ใช้ (User Management - CRUD)
	adminUser := admin.Group("/users")
	adminUser.Get("/", handlers.GetUsers)
	adminUser.Get("/officer", handlers.GetOfficer)
	adminUser.Patch("/restore/:id", handlers.ActivateUser)
	adminUser.Get("/:id", handlers.GetUserByID)
	adminUser.Post("/", handlers.CreateUser)
	adminUser.Put("/:id", handlers.UpdateUser)
	adminUser.Delete("/:id", handlers.DeleteUser)

	// Sub-group สำหรับจัดการ Master Data: Departments (CRUD)
	adminDept := admin.Group("/departments")
	adminDept.Get("/", dept.GetDepartment)
	adminDept.Post("/", dept.CreateDepartment)
	adminDept.Put("/:id", dept.Updated)
	adminDept.Delete("/:id", dept.DeleteDept)

	// Sub-group สำหรับจัดการ Master Data: Categories (CRUD)
	adminCat := admin.Group("/categories")
	adminCat.Get("/", cat.GetCat)
	adminCat.Post("/", cat.CreateCat)
	adminCat.Put("/:id", cat.UpdatedCat)
	adminCat.Delete("/:id", cat.DeleteCat)

	// Sub-group สำหรับจัดการ Master Data: Priorities (CRUD)
	adminPrio := admin.Group("/priorities")
	adminPrio.Get("/", prio.GetPriorities)
	adminPrio.Post("/", prio.CreatePrioritie)
	adminPrio.Put("/:id", prio.UpdatePrioritie)
	adminPrio.Delete("/:id", prio.DeletePrioritie)

	adminStatus := admin.Group("/status")
	adminStatus.Get("/", handlersStatus.GetStatus)
	adminStatus.Post("/", handlersStatus.CreateStatus)
	adminStatus.Put("/:id", handlersStatus.UpdateStatus)

	adminStatus.Delete("/:id", handlersStatus.DeleteStatus)

	adminTicket := admin.Group("/tickets")
	adminTicket.Get("/", aTicket.GetTickets)
	adminTicket.Get("/summary", aTicket.GetTotalTickets) // ดึงข้อมูลสรุปจำนวน Ticket ที่ยังไม่ปิดงาน
	adminTicket.Get("/:id", aTicket.GetTicketByID)
	adminTicket.Post("/", aTicket.CreateTicket)
	adminTicket.Put("/:id", aTicket.UpdateTicket)
	adminTicket.Delete("/:id", aTicket.DeleTickets)

	adminReport := admin.Group("/report")
	adminReport.Get("/month", reports.GetReportOnMonth)
	adminReport.Get("/year", reports.GetReportOnYear)
	adminReport.Get("/date_range", reports.GetTicketSearch)
	adminReport.Get("/date_range/export", reports.ExportTicketsExcel)
	adminReport.Get("/getDashboard", reports.GetDashboardAnalytics)

	// -----------------------------------------------------
	// 🚩 GROUP 2: EMPLOYEE ROUTES (เส้นทางสำหรับพนักงาน)
	// -----------------------------------------------------

	// employee := api.Group("/employee", middleware.JWTRoleCheck("employee"))
	// employee.Get("/tickets/mine", ticketHandler.GetMyTickets)
	// employee.Post("/tickets", ticketHandler.CreateTicket)

	// -----------------------------------------------------
	// 🚩 GROUP 3: GENERAL USER ROUTES (เส้นทางสำหรับผู้ใช้ทั่วไป)
	// -----------------------------------------------------

	// user := api.Group("/user", middleware.JWTRoleCheck("user"))
	// user.Get("/profile", profileHandler.GetProfile)
	user := api.Group("/user",
		jwtMiddleware.AuthRequired,          // 1. ตรวจสอบว่า Token ถูกต้อง
		authMiddleware.JWTRoleCheck("user"), // 2. ตรวจสอบว่า Role ใน Token คือ 'user'
	)
	userDashboard := user.Group("/dashboard")
	userDashboard.Get("/", reports.GetByIdDashboardAnalytics)

	useOffice := user.Group("/officer")
	useOffice.Get("/", handlers.GetOfficer)
	userTicket := user.Group("/tickets")
	userTicket.Get("/", aTicket.GetUserTickets)
	userTicket.Post("/", aTicket.CreateTicket)
	userTicket.Put("/:id", aTicket.UpdateTicket)
	userTicket.Delete("/:id", aTicket.DeleTickets)

	officer := api.Group("/officer",
		jwtMiddleware.AuthRequired,             // 1. ตรวจสอบว่า Token ถูกต้อง
		authMiddleware.JWTRoleCheck("officer"), // 2. ตรวจสอบว่า Role ใน Token คือ 'user'
	)

	officerDashboard := officer.Group("/dashboard")
	officerDashboard.Get("/", reports.GetByIdOfficerDashboardAnalytics)

	ticketOffice := officer.Group("tickets")
	ticketOffice.Get("/", aTicket.GetUserTickets)
	ticketOffice.Get("/assigned_to", aTicket.GetofficerTickets)
	ticketOffice.Put("/:id", aTicket.UpdateTicket)

}
