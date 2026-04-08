package services

import (
	"errors"
	"helpdesk/internal/database"
	"helpdesk/internal/handlers/department/dtos"
	"helpdesk/internal/models"

	"gorm.io/gorm"
)

func GetDepartmentAll(queryID, queryName, queryDescription string, page, limit int) (*dtos.DepartmentPaginationResult, error) {
	// 1. เตรียมข้อมูล DB QUERY Instance
	query := database.DB.Model(&models.Department{})

	// 2. จัดการเงือนไขการค้นหา Filtering - เหมือนเดิม
	if queryID != "" {
		query = query.Where("id =?", queryID)
	}
	if queryName != "" {
		query = query.Where("name LIKE ?", "%"+queryName+"%")
	}
	if queryDescription != "" {
		query = query.Where("description LIKE ?", "%"+queryDescription+"%")
	}

	// 3. การคำนวณ Total Records
	var totalRecords int64
	countQuery := query
	if err := countQuery.Count(&totalRecords).Error; err != nil {
		return nil, err
	}

	// 4. คำนวณ Pagination และกำหนด Query

	// ตรวจสอบค่าเริ่มต้น
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	} // กำหนด Default Limit

	offset := (page - 1) * limit
	totalPages := int(totalRecords) / limit
	if totalRecords%int64(limit) != 0 {
		totalPages++
	}

	// 5. ดำเนินการค้นหา (ใช้ Offset และ Limit)
	var departments []models.Department

	result := query.Select("id,name,description").
		Offset(offset). // ⬅️ กำหนดจุดเริ่มต้น
		Limit(limit).   // ⬅️ กำหนดจำนวนรายการ
		Debug().
		Order("created_at DESC").
		Find(&departments)

	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, result.Error
	}

	// 6. สร้างผลลัพธ์ Pagination Result
	response := &dtos.DepartmentPaginationResult{
		Department:   departments,
		TotalRecords: totalRecords,
		TotalPages:   totalPages,
		CurrentPage:  page,
		Limit:        limit,
	}

	return response, nil

}

func CreateDepartment(input *dtos.ReqDepartment) (*models.Department, error) {
	// 1. ค้นหาข้อมูล Depatment Name ว่ามีอยู่ในระบบหรือยัง
	var existingDepartment models.Department
	result := database.DB.Where("Name =?", input.Name).First(&existingDepartment)
	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, result.Error
	}

	//ตรวจสอบว่าพบข้อมูลไหม
	if result.RowsAffected > 0 {
		// พบข้อมูลซ้ำ คืนค่า error แจ้งเตือร
		return nil, errors.New("Name is already registered")
	}

	DepartmentModel := models.Department{
		Name:        input.Name,
		Description: input.Description,
	}

	if err := database.DB.Create(&DepartmentModel).Error; err != nil {
		return nil, err
	}

	return &DepartmentModel, nil
}

func UpdateDept(id uint, input *dtos.ReqUpdateDept) (*models.Department, error) {
	// 1. สร้างตัวแปร Model สำหรับเก็บข้อมูลแผนกปัจจุบัน
	var dept models.Department // ⚠️ ใช้ models.Department

	// 2. ค้นหาแผนกเดิมในฐานข้อมูลด้วย ID
	result := database.DB.First(&dept, id)

	// 3. จัดการ Error จากการค้นหา
	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			// 3.1 🚫 ไม่พบข้อมูล: คืนค่า Error ที่ Handler สามารถดักจับได้
			return nil, errors.New("Department not found")
		}
		// 3.2 🛑 Error อื่นๆ
		return nil, result.Error
	}
	// 4. อัปเดตฟิลด์เฉพาะที่ถูกส่งมาใน Request และรวบรวมชื่อฟิลด์ที่ต้องการอัปเดต
	fieldsToUpdate := make([]string, 0)

	if input.Name != nil {
		dept.Name = *input.Name
		fieldsToUpdate = append(fieldsToUpdate, "Name")
	}
	// 5. ดำเนินการอัปเดตในฐานข้อมูล
	// ⚠️ บังคับให้ GORM อัปเดตเฉพาะฟิลด์ที่ถูกส่งมา (แม้จะมีค่าเป็น 0)
	if len(fieldsToUpdate) > 0 {
		// ใช้ Select เพื่อระบุฟิลด์ที่ต้องการอัปเดต
		err := database.DB.Model(&dept).Select(fieldsToUpdate).Updates(dept).Error

		if err != nil {
			return nil, err
		}
	}
	// 7. ส่งคืน Model แผนกที่อัปเดตเรียบร้อยแล้ว
	return &dept, nil // ⬅️ แก้ไขการคืนค่าให้ถูกต้อง
}

func DeptDelete(id uint) error {

	// 1. สร้างตัวแปร Department Model
	var dept models.Department

	// 2. ⚠️ ค้นหาผู้ใช้ก่อนลบ (สำคัญมาก เพื่อดักจับ Error 404)
	result := database.DB.First(&dept, id)

	// 3. จัดการ Error จากการค้นหา
	// 3. จัดการ Error จากการค้นหา
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			// 3.1 🚫 ไม่พบข้อมูล: คืนค่า Error ที่ Handler จะดักจับเป็น 404
			return errors.New("department not found")
		}
		// 3.2 🛑 Error อื่นๆ
		return result.Error
	}

	// 4. ดำเนินการลบข้อมูลผู้ใช้จากฐานข้อมูล
	// GORM จะใช้ ID ที่อยู่ใน struct 'user' ในการดำเนินการลบ
	if err := database.DB.Delete(&dept).Error; err != nil {
		// 4.1 🛑 จัดการ Error จากการลบ (เช่น Foreign Key Constraint - ผู้ใช้คนนี้ยังมีข้อมูลอื่นๆ อ้างอิงอยู่)
		return err
	}

	// 5. ส่งคืน nil ถ้าการลบสำเร็จ
	return nil
}
