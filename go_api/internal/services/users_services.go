package services

import (
	"fmt"
	"helpdesk/internal/database"
	"helpdesk/internal/handlers/user/dtos"
	"helpdesk/internal/models"
	"helpdesk/internal/utils"
	"strconv"

	"errors" // ต้อง import เพื่อใช้สร้าง error ใหม่

	"gorm.io/gorm" // ต้อง import GORM เพื่อตรวจสอบ error เฉพาะของ GORM
)

// GetUsers เวอร์ชั่นใหม่ที่รองรับ Pagination
func GetUsers(querySearch, queryIsActive, queryRole, queryDepartmentId string, page, limit int) (*dtos.PaginationResult, error) {
	// 1. ใช้ .Unscoped() เพื่อให้ GORM มองเห็นข้อมูลที่ถูก Soft Delete (deleted_at IS NOT NULL)
	query := database.DB.Model(&models.User{}).Unscoped()

	// 2. จัดการเงื่อนไขการค้นหา (Filtering)
	if querySearch != "" {
		searchPattern := "%" + querySearch + "%"
		if _, err := strconv.ParseUint(querySearch, 10, 64); err == nil {
			query = query.Where("(id = ? OR name LIKE ? OR email LIKE ?)", querySearch, searchPattern, searchPattern)
		} else {
			query = query.Where("(name LIKE ? OR email LIKE ?)", searchPattern, searchPattern)
		}
	}

	if queryRole != "" {
		query = query.Where("role = ?", queryRole)
	}

	if queryDepartmentId != "" {
		query = query.Where("department_id = ?", queryDepartmentId)
	}

	// 3. Logic พิเศษสำหรับจัดการสถานะร่วมกับ Soft Delete
	if queryIsActive != "" {
		isActive, err := strconv.ParseBool(queryIsActive)
		if err == nil {
			if isActive {
				// กรณีเลือก Active: ต้องเป็น is_active = true และ "ยังไม่ถูกลบ"
				query = query.Where("is_active = ? AND deleted_at IS NULL", true)
			} else {
				// กรณีเลือก Inactive: ให้แสดงทั้งคนที่ is_active = false "หรือ" คนที่ถูกลบไปแล้ว
				query = query.Where("(is_active = ? OR deleted_at IS NOT NULL)", false)
			}
		}
	} else {
		// กรณีเลือก "All": ปกติเรามักจะแสดงเฉพาะคนที่ "ยังไม่ถูกลบ"
		// หากคุณต้องการให้ All แสดงคนที่ลบไปแล้วด้วย ให้ลบบรรทัดล่างนี้ออก
		query = query.Where("deleted_at IS NULL")
	}

	// 4. คำนวณ Total Records (แยก Session เพื่อความปลอดภัย)
	var totalRecords int64
	if err := query.Session(&gorm.Session{}).Count(&totalRecords).Error; err != nil {
		return nil, err
	}

	// 5. คำนวณ Pagination
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit
	totalPages := int(totalRecords) / limit
	if totalRecords%int64(limit) != 0 {
		totalPages++
	}

	// 6. ดึงข้อมูลจริง
	var users []models.User
	// ดึง deleted_at ออกมาด้วยเพื่อให้หน้าบ้านรู้ว่าคนไหนถูกลบไปแล้ว
	result := query.Select("id, name, email, role, department_id, is_active, created_at, updated_at, deleted_at").
		Preload("Department").
		Offset(offset).
		Limit(limit).
		Order("created_at DESC").
		Find(&users)

	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, result.Error
	}

	return &dtos.PaginationResult{
		Users:        users,
		TotalRecords: totalRecords,
		TotalPages:   totalPages,
		CurrentPage:  page,
		Limit:        limit,
	}, nil
}

func Getofficers() ([]dtos.OfficerResponse, error) {
	var responses []dtos.OfficerResponse
	results := database.DB.Model(&models.User{}).
		// เลือกฟิลด์ที่ต้องการ และใช้ COUNT สั่งนับ tickets.id
		Select("users.id, users.name, users.email, users.role, COUNT(tickets.id) as total").
		// Join ไปที่ตาราง tickets (เชื่อมด้วย assigned_to ของ ticket และ id ของ user)
		Joins("LEFT JOIN tickets ON tickets.assigned_to = users.id AND tickets.status_id != 4").
		Where("users.role = ?", "officer").
		// ต้อง Group By ตามฟิลด์ที่ Select มาทั้งหมด (ยกเว้นตัว count)
		Group("users.id, users.name, users.email, users.role").
		Find(&responses)
	if results.Error != nil {
		return nil, results.Error
	}
	if len(responses) == 0 {
		return nil, errors.New("user not found")
	}
	return responses, nil
}
func GetUserByID(id uint) (*models.User, error) {
	var user models.User
	result := database.DB.Preload("Department").First(&user, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, result.Error
	}
	return &user, nil
}

func CreateUser(input *dtos.UserCreateRequest) (*models.User, error) {

	// 0. ทำ validattor
	// 1. เข้ารหัสผ่าน (Hashing Password)
	// ต้องรับค่า 2 ค่า: Hashed string และ error
	hashedPassword, err := utils.HashPassword(input.Password)
	if err != nil {
		return nil, err
	}

	// 1.5 ค้นหาข้อมูลอีเมล์
	var existingUser models.User
	result := database.DB.Where("email = ?", input.Email).First(&existingUser)
	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		// หากเกิด error อื่นๆ ที่ไม่ใช่ 'ไม่พบข้อมูล' (เช่น error การเชื่อมต่อ DB) ให้คืนค่า error นั้น
		return nil, result.Error
	}

	// ตรวจสอบว่าพบข้อมูลหรือไม่
	if result.RowsAffected > 0 {
		// 🚨 พบอีเมลซ้ำ: คืนค่า error แจ้งเตือน Business Logic
		return nil, errors.New("email is already registered")
	}

	// 2. แปลง DTO (Request Data) ไปเป็น Model (Database Struct)
	userModel := models.User{
		Name:  input.Name,
		Email: input.Email,
		// ✅ แก้ไข: ใช้ hashedPassword ที่เข้ารหัสแล้ว
		PasswordHash: hashedPassword,
		Role:         input.Role,
		DepartmentID: input.DepartmentID,
	}

	// 3. บันทึกข้อมูลเข้าสู่ฐานข้อมูล (ขั้นตอนสำคัญที่หายไป)
	if err := database.DB.Create(&userModel).Error; err != nil {
		// หากบันทึกไม่สำเร็จ (เช่น มีข้อจำกัด Unique อื่นๆ) ให้คืนค่า error
		return nil, err
	}

	// 4. ⭐ ดึงข้อมูลผู้ใช้ที่เพิ่งสร้าง พร้อม Join Department (Preload) ⭐
	// ใช้ .Preload("Department") เพื่อดึงข้อมูล Department ที่ผูกกับ userModel.DepartmentID
	var createdUserWithDept models.User

	// ค้นหาผู้ใช้ที่เพิ่งสร้างด้วย ID และ Preload ข้อมูล Department
	resultM := database.DB.Preload("Department").First(&createdUserWithDept, userModel.ID)

	if resultM.Error != nil {
		// หากค้นหาไม่พบ (ซึ่งไม่ควรเกิดขึ้นหลัง Create สำเร็จ)
		return nil, resultM.Error
	}

	// 4. คืนค่า Model ที่ถูกสร้างแล้ว (อาจมีการกรอง PasswordHash ออกไปก่อนคืนค่า)
	// เพื่อความปลอดภัย: ไม่ควรส่ง PasswordHash กลับไปให้ผู้ใช้เห็น
	userModel.PasswordHash = ""
	return &createdUserWithDept, nil
}

// UpdateUser เป็นฟังก์ชันใน Service Layer สำหรับจัดการ Business Logic ในการแก้ไขผู้ใช้
// รับ ID ของผู้ใช้ที่ต้องการแก้ไข และ Input DTO สำหรับข้อมูลที่ต้องการอัปเดต

func UpdateUser(id uint, input *dtos.UserUpdateRequest) (*models.User, error) {

	// 1. สร้างตัวแปร Model สำหรับเก็บข้อมูลผู้ใช้ปัจจุบัน
	var user models.User // ⚠️ ใช้ตัวเล็ก 'user' ตาม Convention

	// 2. ค้นหาผู้ใช้เดิมในฐานข้อมูลด้วย ID
	// Preload("Department") เพื่อโหลดข้อมูลแผนกมาด้วย (ถ้าจำเป็นสำหรับการคืนค่า)
	result := database.DB.Preload("Department").First(&user, id)

	// 3. จัดการ Error จากการค้นหา
	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			// 3.1 🚫 ไม่พบข้อมูล: คืนค่า Error ที่ Handler สามารถดักจับได้
			return nil, errors.New("user not found")
		}
		// 3.2 🛑 Error อื่นๆ
		return nil, result.Error
	}
	// 4. อัปเดตฟิลด์เฉพาะที่ถูกส่งมาใน Request และรวบรวมชื่อฟิลด์ที่ต้องการอัปเดต
	fieldsToUpdate := make([]string, 0)

	if input.Name != nil {
		user.Name = *input.Name
		fieldsToUpdate = append(fieldsToUpdate, "Name")
	}

	if input.Password != nil {
		// 4.2 ถ้ามีการส่ง Password มา ให้นำไปเข้ารหัส (Hash) ก่อนบันทึก
		hashedPassword, err := utils.HashPassword(*input.Password)
		if err != nil {
			return nil, err // คืนค่า Error หากเข้ารหัสไม่สำเร็จ
		}
		user.PasswordHash = hashedPassword // อัปเดต PasswordHash
		fieldsToUpdate = append(fieldsToUpdate, "PasswordHash")
	}
	// ⚠️ แก้ไข: เนื่องจากคุณใช้ DepartmentId ใน DTO แต่ใน Model เป็น DepartmentID (ตัวใหญ่)
	// การใช้ Select ต้องใช้ชื่อฟิลด์ใน Go Model
	if input.Role != nil {
		user.Role = *input.Role                         // อัปเดต Role
		fieldsToUpdate = append(fieldsToUpdate, "Role") // ⬅️ เพิ่ม DepartmentID ที่นี่
	}
	// ⚠️ DTO: DepartmentId, Model: DepartmentID
	if input.DepartmentID != nil {
		user.DepartmentID = *input.DepartmentID
		fieldsToUpdate = append(fieldsToUpdate, "DepartmentID") // ⬅️ เพิ่ม DepartmentID ที่นี่
	}

	// ⚠️ บังคับให้ GORM อัปเดตเฉพาะฟิลด์ที่ถูกส่งมา (แม้จะมีค่าเป็น 0)
	if len(fieldsToUpdate) > 0 {
		// ใช้ Select เพื่อระบุฟิลด์ที่ต้องการอัปเดต
		err := database.DB.Model(&user).Select(fieldsToUpdate).Updates(user).Error

		if err != nil {
			return nil, err
		}
	}

	// 6. โหลดข้อมูลผู้ใช้ล่าสุดอีกครั้ง (สำคัญมาก)
	// การใช้ Updates จะไม่คืนค่า Preload/Association (Department) กลับมาใน struct เดิม
	// จึงต้องโหลดใหม่ทั้งหมดเพื่อให้ข้อมูล Department ถูกโหลดมาด้วย
	err := database.DB.Preload("Department").First(&user, user.ID).Error
	// 6.1 ⚠️ จัดการ Error จากการโหลดซ้ำ
	if err != nil {
		return nil, err
	}
	// 7. ล้าง PasswordHash ก่อนส่งคืน (เพื่อความปลอดภัย)
	user.PasswordHash = ""
	// 8. ส่งคืน Model ผู้ใช้ที่อัปเดตเรียบร้อยแล้ว
	// ❌ Error เดิม: return &results, nil (results ไม่ใช่ *models.User)
	// ✅ แก้ไข: ต้องคืนค่าเป็น Pointer ไปยัง struct 'user'
	return &user, nil // ⬅️ แก้ไขการคืนค่าให้ถูกต้อง
}

func RestoreUser(id uint) (*models.User, error) {
	var user models.User

	// 1. ใช้ .Unscoped() เพื่อให้หาเจอแม้ record นั้นจะมี deleted_at ไม่เป็น null
	result := database.DB.Unscoped().Preload("Department").First(&user, id)

	// 2. ตรวจสอบว่าพบ user ไหม
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, result.Error
	}

	// 3. กู้คืนสถานะ:
	// - ตั้งค่า IsActive เป็น true
	// - ล้างค่า DeletedAt ให้เป็น null (GORM จะทำผ่านการ Save แบบ Unscoped)
	user.IsActive = true
	user.DeletedAt = gorm.DeletedAt{} // ล้างค่า DeletedAt

	// การใช้ Unscoped().Save() จะทำให้ค่า DeletedAt ใน DB กลับเป็น NULL
	err := database.DB.Unscoped().Save(&user).Error
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// DeleteUser เป็นฟังก์ชันใน Service Layer สำหรับลบผู้ใช้ด้วย ID
func DeleteUser(id uint) error {

	// 1. สร้างตัวแปร User Model
	var user models.User

	// 2. ⚠️ ค้นหาผู้ใช้ก่อนลบ (สำคัญมาก เพื่อดักจับ Error 404)
	result := database.DB.First(&user, id)
	fmt.Println(result)

	// 3. จัดการ Error จากการค้นหา
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			// 3.1 🚫 ไม่พบข้อมูล: คืนค่า Error ที่ Handler จะดักจับเป็น 404
			return errors.New("user not found")
		}
		// 3.2 🛑 Error อื่นๆ
		return result.Error
	}

	fmt.Println(user)
	update := database.DB.Model(&user).Update("is_active", false)
	if update.Error != nil {
		return update.Error
	}
	// 4. ดำเนินการลบข้อมูลผู้ใช้จากฐานข้อมูล
	// GORM จะใช้ ID ที่อยู่ใน struct 'user' ในการดำเนินการลบ
	if err := database.DB.Delete(&user).Error; err != nil {
		// 4.1 🛑 จัดการ Error จากการลบ (เช่น Foreign Key Constraint - ผู้ใช้คนนี้ยังมีข้อมูลอื่นๆ อ้างอิงอยู่)
		return err
	}

	// 5. ส่งคืน nil ถ้าการลบสำเร็จ
	return nil
}
