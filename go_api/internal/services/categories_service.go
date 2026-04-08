package services

import (
	"errors"
	"helpdesk/internal/database"
	"helpdesk/internal/handlers/categories/dtos"
	"helpdesk/internal/models"

	"gorm.io/gorm"
)

func GetCat(queryID, queryName, queryDescription string, page, limit int) (*dtos.CatPaginationResult, error) {
	// 1. เตรียมข้อมูล DB QUERY Instance
	query := database.DB.Model(&models.Category{})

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
	var cat []models.Category

	result := query.Select("id,name,description").
		Where("deleted_at IS NULL").
		Offset(offset). // ⬅️ กำหนดจุดเริ่มต้น
		Limit(limit).   // ⬅️ กำหนดจำนวนรายการ
		Find(&cat)

	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, result.Error
	}

	// 6. สร้างผลลัพธ์ Pagination Result
	response := &dtos.CatPaginationResult{
		Categories:   cat,
		TotalRecords: totalRecords,
		TotalPages:   totalPages,
		CurrentPage:  page,
		Limit:        limit,
	}
	return response, nil
}

func CreateCat(input *dtos.ReqCreateCat) (*models.Category, error) {

	// 1. ค้นหาข้อมูล Category ที่มีชื่อซ้ำกัน
	var existingCat models.Category
	result := database.DB.Where("name = ?", input.Name).First(&existingCat)

	// 1.1 จัดการ Error จากการค้นหา (ยกเว้น ErrRecordNotFound)
	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		// หากเกิด error อื่นๆ ที่ไม่ใช่ 'ไม่พบข้อมูล' (เช่น error การเชื่อมต่อ DB) ให้คืนค่า error นั้น
		return nil, result.Error
	}

	// 1.2 ตรวจสอบว่าพบข้อมูลหรือไม่ (Duplicate Name)
	if result.RowsAffected > 0 {
		// 🚨 พบอีเมลซ้ำ: คืนค่า error แจ้งเตือน Business Logic
		return nil, errors.New("name is already registered")
	}

	// 2. แปลง DTO (Request Data) ไปเป็น Model (Database Struct)
	CatModel := models.Category{
		Name:        input.Name,
		Description: input.Description,
	}

	// 3. บันทึกข้อมูลเข้าสู่ฐานข้อมูล
	if err := database.DB.Create(&CatModel).Error; err != nil {
		// หากบันทึกไม่สำเร็จ (เช่น มีข้อจำกัด Unique อื่นๆ) ให้คืนค่า error
		return nil, err
	}

	// 4. คืนค่า Model ที่ถูกสร้างแล้ว
	return &CatModel, nil
}

func UpdateCat(id uint, input *dtos.ReqUpdateCat) (*models.Category, error) {

	// 1.สร้างตัวแปร Model สำหรับเก็บข้อมูลหมวดหมู่
	var cat models.Category

	// 2.ค้นหาว่ามีข้อมูลอยู่ในระบบไหม
	resultCat := database.DB.First(&cat, id)

	// 3. จัดการ Error จากการค้นหา
	if resultCat.Error != nil && !errors.Is(resultCat.Error, gorm.ErrRecordNotFound) {
		if errors.Is(resultCat.Error, gorm.ErrRecordNotFound) {
			// 3.1 🚫 ไม่พบข้อมูล: คืนค่า Error ที่ Handler สามารถดักจับได้
			return nil, errors.New("categories not found")
		}
		// 3.2 🛑 Error อื่นๆ
		return nil, resultCat.Error
	}

	// 4. อัพเดทฟิลด์เฉพาะที่ถูกส่งมาใน Request และรวมชื่อฟิลด์ที่ต้องการอัปเดต
	fieldsToUpdate := make([]string, 0)
	if input.Name != nil {
		cat.Name = *input.Name
		fieldsToUpdate = append(fieldsToUpdate, "Name")
	}

	if input.Description != nil {
		cat.Description = *input.Description
		fieldsToUpdate = append(fieldsToUpdate, "description")
	}

	// 5.ดำเนินการอัพเดทในฐานข้อมูล
	if len(fieldsToUpdate) > 0 {
		// ใช้ Select เพื่อระบุฟิลด์ที่ต้องการอัปเดต
		err := database.DB.Model(&cat).Select(fieldsToUpdate).Updates(cat).Error

		if err != nil {
			return nil, err
		}
	}

	// 6. ส่งคืน Model แผนกที่อัปเดตเรียบร้อยแล้ว
	return &cat, nil // ⬅️ แก้ไขการคืนค่าให้ถูกต้อง
}

func DeleteCat(id uint) error {
	// 1. สร้างตัวแปร cat เพื่อเรียกใช้ model
	var cat models.Category

	// 2. ค้นหาผู้ใช้ก่อนลบ
	result := database.DB.First(&cat, id)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			// 3.1 🚫 ไม่พบข้อมูล: คืนค่า Error ที่ Handler จะดักจับเป็น 404
			return errors.New("department not found")
		}
		// 3.2 🛑 Error อื่นๆ
		return result.Error
	}

	if err := database.DB.Delete(&cat).Error; err != nil {
		return err
	}
	// 5. ส่งคืน nil ถ้าการลบสำเร็จ
	return nil
}
