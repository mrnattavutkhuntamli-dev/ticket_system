package services

import (
	"errors"
	"fmt"
	"helpdesk/internal/database"
	"helpdesk/internal/handlers/ticket/dtos"
	"helpdesk/internal/models"
	"math"
	"strconv"
	"time"
)

func GetTickets(querySearch, queryStatus, queryPriority string, page, limit int) (*dtos.TicketPaginationResponse, error) {
	// 1. ตั้งต้น Query จาก Model Ticket
	query := database.DB.Model(&models.Ticket{})

	// 2. กรองข้อมูล (Filtering)
	if querySearch != "" {
		searchPattern := "%" + querySearch + "%"
		if _, err := strconv.ParseUint(querySearch, 10, 64); err == nil {
			query = query.Where("(id = ? OR title LIKE ? OR description LIKE ?)", querySearch, searchPattern, searchPattern)
		} else {
			query = query.Where("(title LIKE ? OR description LIKE ?)", searchPattern, searchPattern)
		}
	}

	if queryStatus != "" {
		// แนะนำให้ใช้ status_id หรือเชื่อม Table Status เพื่อกรองตามชื่อ
		query = query.Where("status_id =?", queryStatus)
	}

	if queryPriority != "" {
		// แนะนำให้ใช้ priority_id หรือเชื่อม Table Priority เพื่อกรองตามชื่อ
		query = query.Where("priority_id =?", queryPriority)
	}

	// 3. นับจำนวนทั้งหมด
	var totalRecords int64
	query.Count(&totalRecords)

	// 4. จัดการ Pagination
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit
	totalPages := int(math.Ceil(float64(totalRecords) / float64(limit)))

	// 5. ดึงข้อมูลและ Preload ความสัมพันธ์
	var tickets []models.Ticket
	err := query.Preload("User").
		Preload("Priority").
		Preload("Status").
		Preload("Category").
		Preload("Assignee"). // สำหรับ Assigned To
		Offset(offset).
		Limit(limit).
		Order("created_at DESC").
		Find(&tickets).Error

	if err != nil {
		return nil, err
	}

	// 6. แปลง Model เป็น DTO สำหรับ UI
	var ticketList []dtos.ResTicketList
	for _, t := range tickets {
		// Debugging: แสดงข้อมูล Ticket ที่ดึงมา
		// b, _ := json.MarshalIndent(t, "", "  ")
		// fmt.Printf("Ticket ID %d Data:\n%s\n", t.ID, string(b))
		// เช็คความปลอดภัยกัน Panic กรณีข้อมูลสัมพันธ์เป็น Nil
		requesterName := "Unknown"
		if t.User.ID != 0 {
			requesterName = t.User.Name
		}

		priorityName := "Normal"
		if t.Priority.ID != 0 {
			priorityName = t.Priority.Name
		}

		requesterDescription := ""
		if t.Description != "" {
			requesterDescription = t.Description
		}

		statusName := "Open"
		statusIcon := ""
		if t.Status.ID != 0 {
			statusName = t.Status.Name
			statusIcon = t.Status.Icon
		}

		assignedName := "Unassigned"
		if t.Assignee != nil && t.Assignee.ID != 0 {
			assignedName = t.Assignee.Name
		}

		assignedID := 0
		if t.AssignedTo != nil {
			assignedID = int(*t.AssignedTo)
		}
		ticketList = append(ticketList, dtos.ResTicketList{
			ID:           t.ID,
			Title:        t.Title,
			Requester:    requesterName,
			Description:  requesterDescription,
			PriorityID:   int(t.PriorityID),
			PriorityName: priorityName,
			PriorityIcon: t.Priority.Icon,
			StatusID:     int(t.StatusID),
			StatusName:   statusName,
			StatusIcon:   statusIcon,
			CategoryID:   int(t.CategoryID),
			CategoryName: t.Category.Name,
			AssignedToId: assignedID,
			AssignedTo:   assignedName,
			CreatedAt:    t.CreatedAt,
		})
	}

	return &dtos.TicketPaginationResponse{
		Tickets:      ticketList,
		TotalRecords: totalRecords,
		TotalPages:   totalPages,
		CurrentPage:  page,
		Limit:        limit,
	}, nil
}

func GetTicketsServiceOfficer(querySearch, queryStatus string, assignedId uint, page, limit int) (*dtos.TicketPaginationResponse, error) {
	// 1. ตั้งต้น Query จาก Model Ticket
	query := database.DB.Model(&models.Ticket{})

	query = query.Where("assigned_to = ?", assignedId)

	// 2. กรองข้อมูล (Filtering)
	if querySearch != "" {
		searchPattern := "%" + querySearch + "%"
		if _, err := strconv.ParseUint(querySearch, 10, 64); err == nil {
			query = query.Where("(id = ? OR title LIKE ? OR description LIKE ?)", querySearch, searchPattern, searchPattern)
		} else {
			query = query.Where("(title LIKE ? OR description LIKE ?)", searchPattern, searchPattern)
		}
	}

	if queryStatus != "" {
		// แนะนำให้ใช้ status_id หรือเชื่อม Table Status เพื่อกรองตามชื่อ
		query = query.Where("status_id =?", queryStatus)
	}

	// 3. นับจำนวนทั้งหมด
	var totalRecords int64
	if err := query.Count(&totalRecords).Error; err != nil {
		// จัดการกรณีเกิด Error เช่น Database เชื่อมต่อไม่ได้ หรือ Query ผิดพลาด
		fmt.Println("Error counting records:", err)
		return nil, err
	}

	// 4. จัดการ Pagination
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit
	totalPages := int(math.Ceil(float64(totalRecords) / float64(limit)))

	// 5. ดึงข้อมูลและ Preload ความสัมพันธ์
	var tickets []models.Ticket
	err := query.Preload("User").
		Preload("Priority").
		Preload("Status").
		Preload("Category").
		Preload("Assignee"). // สำหรับ Assigned To
		Offset(offset).
		Limit(limit).
		Order("created_at DESC").
		Find(&tickets).Error

	if err != nil {
		return nil, err
	}

	// 6. แปลง Model เป็น DTO สำหรับ UI
	var ticketList []dtos.ResTicketList
	for _, t := range tickets {
		// Debugging: แสดงข้อมูล Ticket ที่ดึงมา
		// b, _ := json.MarshalIndent(t, "", "  ")
		// fmt.Printf("Ticket ID %d Data:\n%s\n", t.ID, string(b))
		// เช็คความปลอดภัยกัน Panic กรณีข้อมูลสัมพันธ์เป็น Nil
		requesterName := "Unknown"
		if t.User.ID != 0 {
			requesterName = t.User.Name
		}

		priorityName := "Normal"
		if t.Priority.ID != 0 {
			priorityName = t.Priority.Name
		}

		requesterDescription := ""
		if t.Description != "" {
			requesterDescription = t.Description
		}

		statusName := "Open"
		statusIcon := ""
		if t.Status.ID != 0 {
			statusName = t.Status.Name
			statusIcon = t.Status.Icon
		}

		assignedName := "Unassigned"
		if t.Assignee != nil && t.Assignee.ID != 0 {
			assignedName = t.Assignee.Name
		}

		assignedID := 0
		if t.AssignedTo != nil {
			assignedID = int(*t.AssignedTo)
		}
		ticketList = append(ticketList, dtos.ResTicketList{
			ID:           t.ID,
			Title:        t.Title,
			Requester:    requesterName,
			Description:  requesterDescription,
			PriorityID:   int(t.PriorityID),
			PriorityName: priorityName,
			PriorityIcon: t.Priority.Icon,
			StatusID:     int(t.StatusID),
			StatusName:   statusName,
			StatusIcon:   statusIcon,
			CategoryID:   int(t.CategoryID),
			CategoryName: t.Category.Name,
			AssignedToId: assignedID,
			AssignedTo:   assignedName,
			CreatedAt:    t.CreatedAt,
		})
	}

	return &dtos.TicketPaginationResponse{
		Tickets:      ticketList,
		TotalRecords: totalRecords,
		TotalPages:   totalPages,
		CurrentPage:  page,
		Limit:        limit,
	}, nil
}

func GetUserTicketsService(querySearch, queryStatus string, userId uint, page, limit int) (*dtos.TicketPaginationResponse, error) {
	// 1. ตั้งต้น Query จาก Model Ticket
	query := database.DB.Model(&models.Ticket{})

	query = query.Where("user_id = ?", userId)

	// 2. กรองข้อมูล (Filtering)
	if querySearch != "" {
		searchPattern := "%" + querySearch + "%"
		if _, err := strconv.ParseUint(querySearch, 10, 64); err == nil {
			query = query.Where("(id = ? OR title LIKE ? OR description LIKE ?)", querySearch, searchPattern, searchPattern)
		} else {
			query = query.Where("(title LIKE ? OR description LIKE ?)", searchPattern, searchPattern)
		}
	}

	if queryStatus != "" {
		// แนะนำให้ใช้ status_id หรือเชื่อม Table Status เพื่อกรองตามชื่อ
		query = query.Where("status_id =?", queryStatus)
	}

	// 3. นับจำนวนทั้งหมด
	var totalRecords int64
	if err := query.Count(&totalRecords).Error; err != nil {
		// จัดการกรณีเกิด Error เช่น Database เชื่อมต่อไม่ได้ หรือ Query ผิดพลาด
		fmt.Println("Error counting records:", err)
		return nil, err
	}

	// 4. จัดการ Pagination
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit
	totalPages := int(math.Ceil(float64(totalRecords) / float64(limit)))

	// 5. ดึงข้อมูลและ Preload ความสัมพันธ์
	var tickets []models.Ticket
	err := query.Preload("User").
		Preload("Priority").
		Preload("Status").
		Preload("Category").
		Preload("Assignee"). // สำหรับ Assigned To
		Offset(offset).
		Limit(limit).
		Order("created_at DESC").
		Find(&tickets).Error

	if err != nil {
		return nil, err
	}

	// 6. แปลง Model เป็น DTO สำหรับ UI
	var ticketList []dtos.ResTicketList
	for _, t := range tickets {
		// Debugging: แสดงข้อมูล Ticket ที่ดึงมา
		// b, _ := json.MarshalIndent(t, "", "  ")
		// fmt.Printf("Ticket ID %d Data:\n%s\n", t.ID, string(b))
		// เช็คความปลอดภัยกัน Panic กรณีข้อมูลสัมพันธ์เป็น Nil
		requesterName := "Unknown"
		if t.User.ID != 0 {
			requesterName = t.User.Name
		}

		priorityName := "Normal"
		if t.Priority.ID != 0 {
			priorityName = t.Priority.Name
		}

		requesterDescription := ""
		if t.Description != "" {
			requesterDescription = t.Description
		}

		statusName := "Open"
		statusIcon := ""
		if t.Status.ID != 0 {
			statusName = t.Status.Name
			statusIcon = t.Status.Icon
		}

		assignedName := "Unassigned"
		if t.Assignee != nil && t.Assignee.ID != 0 {
			assignedName = t.Assignee.Name
		}

		assignedID := 0
		if t.AssignedTo != nil {
			assignedID = int(*t.AssignedTo)
		}
		ticketList = append(ticketList, dtos.ResTicketList{
			ID:           t.ID,
			Title:        t.Title,
			Requester:    requesterName,
			Description:  requesterDescription,
			PriorityID:   int(t.PriorityID),
			PriorityName: priorityName,
			PriorityIcon: t.Priority.Icon,
			StatusID:     int(t.StatusID),
			StatusName:   statusName,
			StatusIcon:   statusIcon,
			CategoryID:   int(t.CategoryID),
			CategoryName: t.Category.Name,
			AssignedToId: assignedID,
			AssignedTo:   assignedName,
			CreatedAt:    t.CreatedAt,
		})
	}

	return &dtos.TicketPaginationResponse{
		Tickets:      ticketList,
		TotalRecords: totalRecords,
		TotalPages:   totalPages,
		CurrentPage:  page,
		Limit:        limit,
	}, nil
}

func GetTicketByID(ticketID uint) (*models.Ticket, *dtos.ResTicketList, error) {
	var ticket models.Ticket
	// 1. ดึงข้อมูล
	err := database.DB.Preload("User").
		Preload("Priority").
		Preload("Status").
		Preload("Category").
		Preload("Assignee").
		First(&ticket, ticketID).Error

	if err != nil {
		return nil, nil, err
	}

	// 2. จัดการ Default Values (ป้องกัน Nil Pointer)
	requesterName := "Unknown"
	if ticket.User.ID != 0 {
		requesterName = ticket.User.Name
	}

	priorityName := "Normal"
	priorityIcon := ""
	if ticket.Priority.ID != 0 {
		priorityName = ticket.Priority.Name
		priorityIcon = ticket.Priority.Icon
	}

	statusName := "Open"
	statusIcon := ""
	if ticket.Status.ID != 0 {
		statusName = ticket.Status.Name
		statusIcon = ticket.Status.Icon
	}

	categoryName := "General"
	if ticket.Category.ID != 0 {
		categoryName = ticket.Category.Name
	}

	assignedName := "Unassigned"
	if ticket.Assignee != nil && ticket.Assignee.ID != 0 {
		assignedName = ticket.Assignee.Name
	}

	assignedID := 0
	if ticket.AssignedTo != nil {
		assignedID = int(*ticket.AssignedTo)
	}

	// 3. Mapping ใส่ DTO
	response := &dtos.ResTicketList{
		ID:           ticket.ID,
		Title:        ticket.Title,
		Requester:    requesterName,
		Description:  ticket.Description,
		PriorityID:   int(ticket.PriorityID),
		PriorityName: priorityName,
		PriorityIcon: priorityIcon,
		StatusID:     int(ticket.StatusID),
		StatusName:   statusName,
		StatusIcon:   statusIcon,
		CategoryID:   int(ticket.CategoryID),
		CategoryName: categoryName,
		AssignedToId: assignedID,
		AssignedTo:   assignedName,
		CreatedAt:    ticket.CreatedAt,
	}

	return &ticket, response, nil
}

func GetTotalTickets() (int64, error) {
	var total int64
	err := database.DB.Model(&models.Ticket{}).
		Where("status_id != ?", 4).
		Count(&total).Error
	if err != nil {
		return 0, err
	}
	return total, nil
}

func CreateTicket(req *dtos.ReqCreateTicket, userID uint) (*models.Ticket, error) {
	var count int64 // นับจำนวน records ที่มี Title เดียวกัน
	fmt.Println(req.CategoryID, req.PriorityID, req.StatusID)

	// 1. ตรวจสอบ CategoryID
	database.DB.Model(&models.Category{}).Where("id = ?", req.CategoryID).Count(&count)
	if count == 0 { // ถ้า count เป็น 0 แปลว่า "ไม่มี ID นี้ในฐานข้อมูล"
		return nil, errors.New("CategoryID does not exist")
	}

	// 2. ตรวจสอบ PriorityID
	database.DB.Model(&models.Priority{}).Where("id = ?", req.PriorityID).Count(&count)
	if count == 0 { // ถ้า count เป็น 0 แปลว่า "ไม่มี ID นี้ในฐานข้อมูล"
		return nil, errors.New("PriorityID does not exist")
	}

	// สร้าง payload สำหรับสร้าง Ticket ใหม่
	newTicket := models.Ticket{
		Title:       req.Title,
		Description: req.Description,
		UserID:      userID,
		CategoryID:  req.CategoryID,
		PriorityID:  req.PriorityID,
		StatusID:    req.StatusID,
	}

	// บันทึก Ticket ใหม่ลงในฐานข้อมูล
	if err := database.DB.Create(&newTicket).Error; err != nil {
		return nil, err
	}

	// // ส่งกลับ Ticket ที่สร้างใหม่
	return &newTicket, nil
}

func UpdateTicket(id uint, input *dtos.ReqUpdateTicket) (*models.Ticket, error) {
	var tickets models.Ticket
	err := database.DB.Preload("User").First(&tickets, id).Error
	if err != nil {
		return nil, err
	}

	fieldsToUpdate := make([]string, 0)

	if input.Title != nil {
		tickets.Title = *input.Title
		fieldsToUpdate = append(fieldsToUpdate, "title")
	}
	if input.Description != nil {
		tickets.Description = *input.Description
		fieldsToUpdate = append(fieldsToUpdate, "description")
	}

	if input.AssignedTo != nil {
		now := time.Now()
		tickets.AssignedTo = input.AssignedTo
		tickets.AssignedAt = &now
		fieldsToUpdate = append(fieldsToUpdate, "assigned_to", "assigned_at")
	}

	if input.CategoryID != nil {
		tickets.CategoryID = *input.CategoryID
		fieldsToUpdate = append(fieldsToUpdate, "category_id") // แก้จาก CategoryID เป็น snake_case
	}

	if input.PriorityID != nil {
		tickets.PriorityID = *input.PriorityID
		fieldsToUpdate = append(fieldsToUpdate, "priority_id") // แก้จาก priority_id* เอา * ออก
	}

	if input.StatusID != nil {
		currentTime := time.Now()
		tickets.StatusID = *input.StatusID
		fieldsToUpdate = append(fieldsToUpdate, "status_id")

		switch *input.StatusID {
		case 3: // Resolved
			if tickets.ResolvedAt == nil {
				tickets.ResolvedAt = &currentTime
				fieldsToUpdate = append(fieldsToUpdate, "resolved_at")
			}
		case 4: // Closed
			if tickets.ClosedAt == nil {
				tickets.ClosedAt = &currentTime
				fieldsToUpdate = append(fieldsToUpdate, "closed_at")
			}
		default:
			// หากเปลี่ยนกลับเป็นสถานะอื่น (เช่น Re-open หรือ Pending) ให้เคลียร์ค่าเวลา
			if tickets.ResolvedAt != nil {
				tickets.ResolvedAt = nil
				fieldsToUpdate = append(fieldsToUpdate, "resolved_at")
			}
			if tickets.ClosedAt != nil {
				tickets.ClosedAt = nil
				fieldsToUpdate = append(fieldsToUpdate, "closed_at")
			}
		}
	}

	if len(fieldsToUpdate) > 0 {
		// อัปเดตเฉพาะฟิลด์ที่มีการเปลี่ยนแปลง
		if err := database.DB.Model(&tickets).Select(fieldsToUpdate).Updates(&tickets).Error; err != nil {
			return nil, err
		}
	}

	return &tickets, nil
}

func DeleteTickets(id uint) error {
	var ticket models.Ticket
	if err := database.DB.First(&ticket, id).Error; err != nil {
		return err // กรณีหาไม่เจอ (ErrRecordNotFound) หรือปัญหา DB
	}
	return database.DB.Delete(&ticket).Error
}
