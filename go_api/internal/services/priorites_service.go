package services

import (
	"errors"
	"helpdesk/internal/database"
	"helpdesk/internal/handlers/priorities/dtos"
	"helpdesk/internal/models"
	"strconv"

	"gorm.io/gorm"
)

func GetPriorities(querySearch string, page, limit int) (*dtos.PrioPaginationResult, error) {
	// 1. เตรียม DB Query Instance
	query := database.DB.Model(&models.Priority{})

	// 2. จัดการเงื่อนไขการค้นหา (Filtering)
	if querySearch != "" {
		searchPattern := "%" + querySearch + "%"

		// ตรวจสอบว่าเป็นตัวเลขหรือไม่ เพื่อค้นหา ID
		if _, err := strconv.ParseUint(querySearch, 10, 64); err == nil {
			// A. ถ้าเป็นตัวเลข: ค้นหา ID แบบตรงตัว
			query = query.Where("id = ?", querySearch)
		} else {
			// B. ถ้าไม่ใช่ตัวเลข: ค้นหาด้วย LIKE ในหลายๆ Column
			// เพิ่ม "OR" ให้ครบ และตรวจสอบลำดับ ? ให้ตรงกับ Argument
			query = query.Where(
				"name LIKE ? OR icon LIKE ?  OR description LIKE ? OR CAST(weight AS CHAR) LIKE ?",
				searchPattern,
				searchPattern,
				searchPattern,
				searchPattern,
			)
		}
	}

	// 3. การคำนวณ Total Records
	var totalRecords int64
	// ใช้ Session( &gorm.Session{}) เพื่อแยก instance ของ query สำหรับนับจำนวน
	if err := query.Session(&gorm.Session{}).Count(&totalRecords).Error; err != nil {
		return nil, err
	}

	// 4. คำนวณ Pagination
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}

	offset := (page - 1) * limit
	totalPages := int(totalRecords) / limit
	if int(totalRecords)%limit != 0 {
		totalPages++
	}

	// 5. ดำเนินการค้นหา (ใช้ Offset และ Limit)
	var priorities []models.Priority
	result := query.Offset(offset).Limit(limit).Find(&priorities)

	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, result.Error
	}

	// 6. สร้างผลลัพธ์ Pagination Result
	response := &dtos.PrioPaginationResult{
		Priorities:   priorities,
		TotalRecords: totalRecords,
		TotalPages:   totalPages,
		CurrentPage:  page,
		Limit:        limit,
	}

	return response, nil
}

func CreatePrioritie(input *dtos.ReqCreatePrio) (*models.Priority, error) {
	// 1. ตรวจสอบชื่อซ้ำ (ใช้ Count จะเร็วกว่าดึงมาทั้ง Object)
	var count int64
	database.DB.Model(&models.Priority{}).Where("name = ?", input.Name).Count(&count)
	if count > 0 {
		return nil, errors.New("name is already registered")
	}

	// 2. แปลง DTO เป็น Model
	PrioriteModel := models.Priority{
		Name:          input.Name,
		Weight:        input.Weight,
		Icon:          input.Icon,
		Description:   input.Description,
		CanBeReopened: input.CanBeReopened,
	}

	// 3. บันทึกข้อมูล (ใช้ Select("*") เพื่อบังคับให้บันทึก false และ string ว่าง)
	if err := database.DB.Select("*").Create(&PrioriteModel).Error; err != nil {
		return nil, err
	}

	return &PrioriteModel, nil
}

func UpdatePrioritie(id uint, input *dtos.ReqUpdatePrio) (*models.Priority, error) {
	// 1. สร้างตัวแปร Model สำหรับเก็บข้อมูลผู้ใช้ปัจจุบัน
	var priority models.Priority // ⚠️ ใช้ตัวเล็ก 'user' ตาม Convention

	// 2. ค้นหาผู้ใช้เดิมในฐานข้อมูลด้วย ID
	// Preload("Department") เพื่อโหลดข้อมูลแผนกมาด้วย (ถ้าจำเป็นสำหรับการคืนค่า)
	result := database.DB.First(&priority, id)

	// 3. จัดการ Error จากการค้นหา
	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			// 3.1 🚫 ไม่พบข้อมูล: คืนค่า Error ที่ Handler สามารถดักจับได้
			return nil, errors.New("priority not found")
		}
		// 3.2 🛑 Error อื่นๆ
		return nil, result.Error
	}
	// 4. อัปเดตฟิลด์เฉพาะที่ถูกส่งมาใน Request และรวบรวมชื่อฟิลด์ที่ต้องการอัปเดต
	fieldsToUpdate := make([]string, 0)

	if input.Name != nil {
		priority.Name = *input.Name
		fieldsToUpdate = append(fieldsToUpdate, "name")
	}

	if input.Weight != nil {
		priority.Weight = *input.Weight
		fieldsToUpdate = append(fieldsToUpdate, "weight")
	}

	if input.Icon != nil {
		priority.Icon = *input.Icon
		fieldsToUpdate = append(fieldsToUpdate, "icon")
	}
	if input.Description != nil {
		priority.Description = *input.Description
		fieldsToUpdate = append(fieldsToUpdate, "description")
	}

	if input.CanBeReopened != nil {
		priority.CanBeReopened = *input.CanBeReopened
		fieldsToUpdate = append(fieldsToUpdate, "can_be_reopened")
	}
	// ⚠️ บังคับให้ GORM อัปเดตเฉพาะฟิลด์ที่ถูกส่งมา (แม้จะมีค่าเป็น 0)
	if len(fieldsToUpdate) > 0 {
		// ใช้ Select เพื่อระบุฟิลด์ที่ต้องการอัปเดต
		if err := database.DB.Model(&priority).Select(fieldsToUpdate).Updates(priority).Error; err != nil {
			return nil, err
		}
	}
	return &priority, nil // ⬅️ แก้ไขการคืนค่าให้ถูกต้อง
}

func DeletePrioritie(id uint) error {
	// 1. สร้างตัวแปร Priority Model
	var priority models.Priority

	// 2. ค้นหาข้อมูลก่อนลบ
	result := database.DB.First(&priority, id)

	// 3. จัดการ Error จากการค้นหา
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			// 3.1 🚫 ไม่พบข้อมูล: คืนค่า Error ที่ Handler จะดักจับเป็น 404
			return errors.New("priority not found")
		}
		// 3.2 🛑 Error อื่นๆ
		return result.Error
	}

	// 4. ดำเนินการลบข้อมูล
	// Note: GORM จะใช้ ID ที่อยู่ใน 'priority' struct ในการดำเนินการลบ
	if err := database.DB.Delete(&priority).Error; err != nil {
		// 4.1 🛑 จัดการ Error จากการลบ
		return err
	}

	// 5. ส่งคืน nil ถ้าการลบสำเร็จ
	return nil
}
