package services

import (
	"errors"
	"fmt"
	"helpdesk/internal/database"
	"helpdesk/internal/handlers/status/dtos"
	"helpdesk/internal/models"
	"strconv"

	"gorm.io/gorm"
)

func GetStatus(querySearch string, page, limit int) (*dtos.StatusPaginationResult, error) {
	// 1. เตรียม DB Query Instance
	query := database.DB.Model(&models.Status{})
	// 2. จัดการเงื่อนไขการค้นหา (Filtering) - เหมือนเดิม
	if querySearch != "" {
		searchPattern := "%" + querySearch + "%"
		// ตรวจสอบว่า querySearch เป็นตัวเลขหรือไม่
		_, err := strconv.ParseUint(querySearch, 10, 64)

		if err == nil {
			// A. ถ้าเป็นตัวเลข: ค้นหา ID แบบตรงตัว
			query = query.Where(
				"id = ?  ",
				querySearch,
				searchPattern,
				searchPattern,
			)
		} else {
			// B. ถ้าไม่ใช่ตัวเลข (เป็น Name/Email): ค้นหาเฉพาะ Name/Email แบบ LIKE
			query = query.Where(
				"name LIKE ? OR icon LIKE ? OR colorstatus LIKE ?  OR system_code LIKE ?  ",
				searchPattern,
				searchPattern,
				searchPattern,
				searchPattern,
			)
		}
	}
	// 3. ⚠️ การคำนวณ Total Records (สำคัญมาก)
	var totalRecords int64
	// Clone Query ก่อน เพื่อให้นับจำนวนรายการทั้งหมด โดยไม่ติด Offset/Limit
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
	var m_status []models.Status

	result := query.Select("*").
		Offset(offset). // ⬅️ กำหนดจุดเริ่มต้น
		Limit(limit).   // ⬅️ กำหนดจำนวนรายการ
		Find(&m_status)

	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, result.Error
	}
	// 6. สร้างผลลัพธ์ Pagination Result
	response := &dtos.StatusPaginationResult{
		Status:       m_status,
		TotalRecords: totalRecords,
		TotalPages:   totalPages,
		CurrentPage:  page,
		Limit:        limit,
	}
	return response, nil
}

func CreateStatus(input *dtos.ReqStatus) (*models.Status, error) {
	var count int64 // นับจำนวน Status ที่มีชื่อเดียวกัน
	database.DB.Model(&models.Status{}).Where("name = ?", input.Name).Count(&count)
	if count > 0 {
		return nil, errors.New("status name already exists")
	}
	m_status := models.Status{
		Name:          input.Name,
		Icon:          input.Icon,
		Colorstatus:   input.Colorstatus,
		SystemCode:    input.SystemCode,
		CanBeReopened: input.CanBeReopened,
		Description:   input.Description,
	}
	// 3. บันทึกลง Database (อย่าลืมขั้นตอนนี้ครับ)
	if err := database.DB.Create(&m_status).Error; err != nil {
		return nil, err
	}
	return &m_status, nil
}
func UpdateStatus(id uint, input *dtos.ReqUpdateStatus) (*models.Status, error) {
	var status models.Status

	// 1. ตรวจสอบว่ามีข้อมูลนี้อยู่จริงไหม
	if err := database.DB.First(&status, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("status not found")
		}
		return nil, err
	}

	// 2. เตรียมรายการฟิลด์ที่จะอัปเดต (ใช้ชื่อคอลัมน์ใน DB)
	fieldsToUpdate := make([]string, 0)

	if input.Name != nil {
		status.Name = *input.Name
		fieldsToUpdate = append(fieldsToUpdate, "name")
	}
	if input.Icon != nil {
		status.Icon = *input.Icon
		fieldsToUpdate = append(fieldsToUpdate, "icon")
	}
	if input.Colorstatus != nil {
		status.Colorstatus = *input.Colorstatus
		fieldsToUpdate = append(fieldsToUpdate, "colorstatus")
	}
	if input.SystemCode != nil {
		status.SystemCode = *input.SystemCode
		fieldsToUpdate = append(fieldsToUpdate, "system_code")
	}
	if input.CanBeReopened != nil {
		status.CanBeReopened = *input.CanBeReopened
		fieldsToUpdate = append(fieldsToUpdate, "can_be_reopened")
	}
	if input.Description != nil {
		status.Description = *input.Description
		fieldsToUpdate = append(fieldsToUpdate, "description")
	}

	// 3. ทำการอัปเดตลงฐานข้อมูล
	if len(fieldsToUpdate) > 0 {
		// ✅ ใช้ Select เพื่อระบุคอลัมน์ที่จะอัปเดตให้ชัดเจน
		if err := database.DB.Model(&status).Select(fieldsToUpdate).Updates(&status).Error; err != nil {
			return nil, err
		}
	}

	return &status, nil
}

func DeleteStatus(id uint) error {
	var m_status models.Status

	// 2. ค้นหาข้อมูลก่อนลบ
	result := database.DB.First(&m_status, id)
	fmt.Println(result)

	// 3. จัดการ Error จากการค้นหา
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			// 3.1 🚫 ไม่พบข้อมูล: คืนค่า Error ที่ Handler จะดักจับเป็น 404
			return errors.New("status not found")
		}
		// 3.2 🛑 Error อื่นๆ
		return result.Error
	}

	// 4. ดำเนินการลบข้อมูล
	// Note: GORM จะใช้ ID ที่อยู่ใน 'status' struct ในการดำเนินการลบ
	if err := database.DB.Delete(&m_status).Error; err != nil {
		// 4.1 🛑 จัดการ Error จากการลบ
		return err
	}
	// 5. ส่งคืน nil ถ้าการลบสำเร็จ
	return nil
}
