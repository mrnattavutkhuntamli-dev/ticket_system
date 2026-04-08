package database

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"helpdesk/config"
	"helpdesk/internal/models"
	"helpdesk/internal/utils"
)

var DB *gorm.DB

func ConnectDB(cfg config.Config) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort,
	)
	// ✅ 1. สร้าง Logger ใหม่

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}
	// ✅ 2. ใช้ AutoMigrate เพื่อสร้างตาราง

	db.AutoMigrate(
		&models.User{},
		&models.Ticket{},
		&models.TicketComment{},
		&models.TicketAttachment{},
		&models.Category{},
		&models.Department{},
		&models.Priority{},
		&models.Status{},
		&models.LoginLog{},
		&models.Setting{},
	)
	DB = db
	// ✅ 3. เรียกใช้ฟังก์ชัน SeedData เพื่อเพิ่มข้อมูลเริ่มต้น
	SeedData(*db)
}

// initiate seed data
func SeedData(gorm.DB) {
	// ตัวอย่าง: ตรวจสอบและเพิ่มข้อมูลเริ่มต้น
	var count int64
	DB.Model(&models.Status{}).Count(&count)
	if count == 0 {
		statuses := []models.Status{
			{SystemCode: 1, Name: "Open", Icon: "fa fa-folder-open", Colorstatus: "#22c55e", CanBeReopened: true, Description: "ตั๋วใหม่"},
			{SystemCode: 2, Name: "In Progress", Icon: "fa fa-spinner", Colorstatus: "#eab308", CanBeReopened: false, Description: "กำลังดำเนินการ"},
			{SystemCode: 3, Name: "Resolved", Icon: "fa fa-check-circle", Colorstatus: "#3b82f6", CanBeReopened: true, Description: "แก้ไขแล้ว รอตรวจสอบ"},
			{SystemCode: 4, Name: "Closed", Icon: "fa fa-lock", Colorstatus: "#ef4444", CanBeReopened: false, Description: "ปิดงานถาวร"},
			{SystemCode: 5, Name: "On Hold", Icon: "fa fa-pause", Colorstatus: "#f97316", CanBeReopened: true, Description: "รออะไหล่/รอข้อมูล"},
		}
		// 3. บันทึกลง Database
		if err := DB.Create(&statuses).Error; err != nil {
			log.Printf("❌ Failed to seed statuses: %v", err)
		} else {
			log.Println("✅ Statuses seeded successfully")
		}
	}

	// ตัวอย่าง: ตรวจสอบและเพิ่มข้อมูลเริ่มต้นสำหรับ Priority
	DB.Model(&models.Priority{}).Count(&count)
	if count == 0 {
		priorities := []models.Priority{
			{Name: "Low", Weight: 1, Icon: "fa fa-arrow-down", Description: "ความสำคัญต่ำ"},
			{Name: "Medium", Weight: 2, Icon: "fa fa-arrow-right", Description: "ความสำคัญปานกลาง"},
			{Name: "High", Weight: 3, Icon: "fa fa-arrow-up", Description: "ความสำคัญสูง"},
			{Name: "Urgent", Weight: 4, Icon: "fa fa-exclamation-triangle", Description: "ความสำคัญด่วน"},
			{Name: "Immediate", Weight: 5, Icon: "fa fa-bolt", Description: "ความสำคัญเร่งด่วนที่สุด"},
		}
		// 3. บันทึกลง Database
		if err := DB.Create(&priorities).Error; err != nil {
			log.Printf("❌ Failed to seed priorities: %v", err)
		} else {
			log.Println("✅ Priorities seeded successfully")
		}
	}

	// ตัวอย่าง: ตรวจสอบและเพิ่มข้อมูลเริ่มต้นสำหรับ Category
	DB.Model(&models.Category{}).Count(&count)
	if count == 0 {
		categories := []models.Category{
			{Name: "Software Issue", Description: "ปัญหาเกี่ยวกับซอฟต์แวร์"},
			{Name: "Hardware Issue", Description: "ปัญหาเกี่ยวกับฮาร์ดแวร์"},
			{Name: "Network Issue", Description: "ปัญหาเกี่ยวกับเครือข่าย"},
			{Name: "Account Issue", Description: "ปัญหาเกี่ยวกับบัญชีผู้ใช้"},
			{Name: "Other", Description: "ปัญหาอื่นๆ"},
		}
		// 3. บันทึกลง Database
		if err := DB.Create(&categories).Error; err != nil {
			log.Printf("❌ Failed to seed categories: %v", err)
		} else {
			log.Println("✅ Categories seeded successfully")
		}
	}

	// ตัวอย่าง: ตรวจสอบและเพิ่มข้อมูลเริ่มต้นสำหรับ Department
	DB.Model(&models.Department{}).Count(&count)
	if count == 0 {
		departments := []models.Department{
			{Name: "IT Support", Description: "ดูแลระบบคอมพิวเตอร์ เครือข่าย และให้คำปรึกษาด้านเทคนิคภายใน"},
			{Name: "HR", Description: "บริหารจัดการบุคลากร สวัสดิการ การสรรหา และการอบรมพนักงาน"},
			{Name: "Finance", Description: "จัดการด้านบัญชี งบประมาณ ภาษี และธุรกรรมทางการเงินของบริษัท"},
			{Name: "Operations", Description: "ควบคุมดูแลกระบวนการผลิตและขั้นตอนการทำงานหลักให้มีประสิทธิภาพ"},
			{Name: "Customer Service", Description: "ประสานงาน แก้ไขปัญหา และให้บริการข้อมูลแก่ลูกค้า"},
			{Name: "Marketing", Description: "วางแผนกลยุทธ์การตลาด บริหารสื่อโฆษณา และส่งเสริมภาพลักษณ์องค์กร"},
			{Name: "Sales", Description: "นำเสนอผลิตภัณฑ์ บริหารความสัมพันธ์ลูกค้า และผลักดันยอดขาย"},
			{Name: "Purchasing", Description: "จัดซื้อจัดจ้างอุปกรณ์และวัตถุดิบ พร้อมคัดเลือกผู้ขาย (Vendor)"},
			{Name: "Legal", Description: "ดูแลเรื่องสัญญา ข้อกฎหมาย และความถูกต้องของนิติกรรมต่างๆ"},
			{Name: "R&D", Description: "วิจัยและพัฒนาผลิตภัณฑ์ใหม่เพื่อเพิ่มขีดความสามารถในการแข่งขัน"},
		}
		// 3. บันทึกลง Database
		if err := DB.Create(&departments).Error; err != nil {
			log.Printf("❌ Failed to seed departments: %v", err)
		} else {
			log.Println("✅ Departments seeded successfully")
		}
	}

	// ตัวอย่าง: การเพิ่มผู้ดูแลระบบเริ่มต้น
	DB.Model(&models.User{}).Count(&count)
	if count == 0 {
		hashedPassword, err := utils.HashPassword("123456")
		if err != nil {
			log.Printf("❌ Failed to hash seed password: %v", err)
			return // หรือจัดการตามที่ต้องการ
		}
		adminUser := []models.User{
			{
				Name:         "Admin User",
				Email:        "Admin@gmail.com",
				PasswordHash: hashedPassword, // ควรเข้ารหัสรหัสผ่านในแอปจริง
				Role:         "admin",
				DepartmentID: 1,
			},
			{
				Name:         "Haribo",
				Email:        "Haribo@gmail.com",
				PasswordHash: hashedPassword, // ควรเข้ารหัสรหัสผ่านในแอปจริง
				Role:         "officer",
				DepartmentID: 1,
			},
			{
				Name:         "Samgoi",
				Email:        "Samgoi@gmail.com",
				PasswordHash: hashedPassword, // ควรเข้ารหัสรหัสผ่านในแอปจริง
				Role:         "user",
				DepartmentID: 3,
			},
			{
				Name:         "Samgoi",
				Email:        "samgoi@gmail.com",
				PasswordHash: hashedPassword,
				Role:         "user",
				DepartmentID: 3, // Finance
			},
			{
				Name:         "Somchai Tech",
				Email:        "somchai.t@company.com",
				PasswordHash: hashedPassword,
				Role:         "user",
				DepartmentID: 1, // IT Support
			},
			{
				Name:         "Jane ",
				Email:        "jane@company.com",
				PasswordHash: hashedPassword,
				Role:         "officer",
				DepartmentID: 1, // HR
			},
			{
				Name:         "Somsak Ops",
				Email:        "somsak.o@company.com",
				PasswordHash: hashedPassword,
				Role:         "officer",
				DepartmentID: 1, // Operations
			},
			{
				Name:         "Wichai Service",
				Email:        "wichai.s@company.com",
				PasswordHash: hashedPassword,
				Role:         "officer",
				DepartmentID: 5, // Customer Service
			},
			{
				Name:         "Ananya Market",
				Email:        "ananya.m@company.com",
				PasswordHash: hashedPassword,
				Role:         "user",
				DepartmentID: 6, // Marketing
			},
		}
		// 3. บันทึกลง Database
		if err := DB.Create(&adminUser).Error; err != nil {
			log.Printf("❌ Failed to seed admin user: %v", err)
		} else {
			log.Println("✅ Admin User seeded successfully")
		}
	}

	// ตัวอย่าง: การเพิ่มการตั้งค่าเริ่มต้น
	DB.Model(&models.Setting{}).Count(&count)
	if count == 0 {
		settings := []models.Setting{
			{Key: "site_name", Value: "Helpdesk System", Description: "ชื่อเว็บไซต์", Group: "General"},
			{Key: "allow_registration", Value: "true", Description: "อนุญาตให้ผู้ใช้ลงทะเบียนได้หรือไม่", Group: "General"},
		}
		// 3. บันทึกลง Database
		if err := DB.Create(&settings).Error; err != nil {
			log.Printf("❌ Failed to seed settings: %v", err)
		} else {
			log.Println("✅ Settings seeded successfully")
		}
	}

	DB.Model(&models.Ticket{}).Count(&count)
	if count == 0 {
		tickets := []models.Ticket{
			{
				Title:       "คอมพิวเตอร์เปิดไม่ติด",
				Description: "กดปุ่ม Power แล้วไม่มีไฟสถานะขึ้น พัดลมไม่หมุน เปลี่ยนปลั๊กไฟแล้วยังเป็นเหมือนเดิม",
				UserID:      3, // แก้ให้ตรงกับ ID จริงในตาราง User
				CategoryID:  1, // Hardware
				PriorityID:  1,
				StatusID:    1,
			},
			{
				Title:       "อินเทอร์เน็ตใช้งานไม่ได้",
				Description: "สัญลักษณ์ Wi-Fi ขึ้นเครื่องหมายตกใจ เชื่อมต่อได้แต่เข้าเว็บไซต์ไม่ได้ เป็นเฉพาะเครื่องนี้",
				UserID:      4,
				CategoryID:  3, // Network
				PriorityID:  1,
				StatusID:    1,
			},
			{
				Title:       "โปรแกรม Microsoft Outlook ค้าง",
				Description: "เปิดโปรแกรมแล้วค้างที่หน้า Loading ตลอดเวลา ลอง Restart เครื่องแล้วไม่หาย",
				UserID:      5,
				CategoryID:  2, // Software
				PriorityID:  1,
				StatusID:    1,
			},
			{
				Title:       "ลืมรหัสผ่านเข้าระบบ Windows",
				Description: "ใส่รหัสผ่านเดิมแล้วระบบแจ้งว่าไม่ถูกต้อง คาดว่าอาจจะโดนบังคับเปลี่ยนรหัสผ่านแต่จำไม่ได้",
				UserID:      6,
				CategoryID:  2, // Software
				PriorityID:  1,
				StatusID:    1,
			},
			{
				Title:       "หน้าจอมีเส้นสีฟ้าปรากฏ",
				Description: "หน้าจอมอนิเตอร์มีเส้นแนวตั้งสีฟ้า 1 เส้น รบกวนการทำงาน ลองสลับสาย HDMI แล้วยังไม่หาย",
				UserID:      7,
				CategoryID:  1, // Hardware
				PriorityID:  1,
				StatusID:    1,
			},
			{
				Title:       "คอมพิวเตอร์เปิดไม่ติด",
				Description: "กดปุ่ม Power แล้วไม่มีไฟสถานะขึ้น พัดลมไม่หมุน เปลี่ยนปลั๊กไฟแล้วยังเป็นเหมือนเดิม",
				UserID:      1,
				CategoryID:  1, // Hardware
				PriorityID:  3, // High
				StatusID:    1, // Open
			},
			{
				Title:       "อินเทอร์เน็ตใช้งานไม่ได้",
				Description: "สัญลักษณ์ Wi-Fi ขึ้นเครื่องหมายตกใจ เชื่อมต่อได้แต่เข้าเว็บไซต์ไม่ได้ เป็นเฉพาะเครื่องนี้",
				UserID:      2,
				CategoryID:  3, // Network
				PriorityID:  2, // Medium
				StatusID:    1,
			},
			{
				Title:       "โปรแกรม Microsoft Outlook ค้าง",
				Description: "เปิดโปรแกรมแล้วค้างที่หน้า Loading ตลอดเวลา ลอง Restart เครื่องแล้วไม่หาย",
				UserID:      3,
				CategoryID:  2, // Software
				PriorityID:  1, // Low
				StatusID:    2, // In Progress
			},
			{
				Title:       "ลืมรหัสผ่านเข้าระบบ Windows",
				Description: "ใส่รหัสผ่านเดิมแล้วระบบแจ้งว่าไม่ถูกต้อง คาดว่าอาจจะโดนบังคับเปลี่ยนรหัสผ่านแต่จำไม่ได้",
				UserID:      4,
				CategoryID:  2,
				PriorityID:  3,
				StatusID:    1,
			},
			{
				Title:       "หน้าจอมีเส้นสีฟ้าปรากฏ",
				Description: "หน้าจอมอนิเตอร์มีเส้นแนวตั้งสีฟ้า 1 เส้น รบกวนการทำงาน ลองสลับสาย HDMI แล้วยังไม่หาย",
				UserID:      5,
				CategoryID:  1,
				PriorityID:  2,
				StatusID:    1,
			},
			{
				Title:       "เครื่องปริ้นเตอร์กระดาษติด",
				Description: "พยายามดึงกระดาษออกแล้วแต่ยังมีเศษขาดติดอยู่ข้างใน ทำให้ใช้งานไม่ได้",
				UserID:      6,
				CategoryID:  1,
				PriorityID:  1,
				StatusID:    3, // Resolved
			},
			{
				Title:       "VPN เชื่อมต่อไม่ได้",
				Description: "พยายามต่อ VPN จากที่บ้านเพื่อเข้าระบบบริษัท แต่ขึ้น Error 805",
				UserID:      7,
				CategoryID:  3,
				PriorityID:  3,
				StatusID:    1,
			},
			{
				Title:       "เมาส์และคีย์บอร์ดไร้สายใช้งานไม่ได้",
				Description: "เปลี่ยนถ่านใหม่แล้วแต่ไฟสถานะยังไม่ติด ลองย้ายช่องเสียบ USB Receiver แล้ว",
				UserID:      8,
				CategoryID:  1,
				PriorityID:  1,
				StatusID:    1,
			},
			{
				Title:       "ขอติดตั้งโปรแกรม Adobe Photoshop",
				Description: "ต้องใช้ทำงานกราฟิกโปรเจกต์ใหม่ ได้รับอนุมัติจากหัวหน้าแผนกแล้ว",
				UserID:      9,
				CategoryID:  2,
				PriorityID:  2,
				StatusID:    2,
			},
			{
				Title:       "อีเมลส่งไม่ออก",
				Description: "ส่งอีเมลหาลูกค้าแล้วตีกลับ (Bounce back) แจ้งว่า Mailbox Full ทั้งที่เพิ่งลบไฟล์ไป",
				UserID:      1,
				CategoryID:  2,
				PriorityID:  2,
				StatusID:    1,
			},
			{
				Title:       "สายแลนที่โต๊ะทำงานหัก",
				Description: "หัวล็อกสายแลนหักทำให้สายหลุดบ่อย รบกวนช่วยเปลี่ยนหัวใหม่หรือเปลี่ยนสายให้หน่อยครับ",
				UserID:      2,
				CategoryID:  3,
				PriorityID:  1,
				StatusID:    1,
			},
			{
				Title:       "เครื่องคอมพิวเตอร์ทำงานช้ามาก",
				Description: "เปิดเครื่องมาแล้ว CPU วิ่ง 100% ตลอดเวลา ทั้งที่ยังไม่ได้เปิดโปรแกรมหนัก",
				UserID:      3,
				CategoryID:  1,
				PriorityID:  1,
				StatusID:    2,
			},
			{
				Title:       "ขอเปลี่ยนตลับหมึกเครื่องปริ้นแผนก",
				Description: "หมึกสีดำหมด ทำให้พิมพ์เอกสารรายงานการประชุมไม่ได้",
				UserID:      4,
				CategoryID:  1,
				PriorityID:  2,
				StatusID:    3,
			},
			{
				Title:       "เข้าเว็บไซต์บริษัทไม่ได้ (Internal Site)",
				Description: "หน้าเว็บแจ้งว่า 404 Not Found เพื่อนร่วมงานคนอื่นเข้าได้ปกติ",
				UserID:      5,
				CategoryID:  3,
				PriorityID:  2,
				StatusID:    1,
			},
			{
				Title:       "ลืมไฟล์งานไว้ในเครื่องเก่า",
				Description: "เพิ่งย้ายเครื่องใหม่มาเมื่อวาน แต่ลืมก๊อปปี้โฟลเดอร์ 'Old_Project' มาด้วย",
				UserID:      6,
				CategoryID:  2,
				PriorityID:  1,
				StatusID:    1,
			},
		}
		if err := DB.Create(&tickets).Error; err != nil {
			log.Printf("❌ Failed to seed tickets: %v", err)
		} else {
			log.Println("✅ tickets seeded successfully")
		}
	}

}
