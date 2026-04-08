package utils

// import package validator สำหรับการตรวจสอบข้อมูล
import "github.com/go-playground/validator/v10"

// ValidationError เป็นฟังก์ชันที่แปลง error ที่เกิดจากการ validate ให้เป็น map ของ string
// โดย key คือชื่อ field และ value คือข้อความ error
func ValidationError(err error) map[string]string {
	// สร้าง map สำหรับเก็บข้อความ error
	errors := make(map[string]string)

	// แปลง error ให้เป็น validator.ValidationErrors และวนลูปผ่านแต่ละ error
	// การตรวจสอบว่า err เป็น validator.ValidationErrors หรือไม่ (type assertion)
	for _, err := range err.(validator.ValidationErrors) {

		// ดึงชื่อ field ที่เกิด error
		field := err.Field()

		// ใช้ switch case เพื่อกำหนดข้อความ error ตาม Tag (rule) ของการ validate
		switch err.Tag() {
		// กรณีที่ field นั้นถูกกำหนดให้เป็น "required" (ต้องมีค่า)
		case "required":
			errors[field] = field + " is required" // ข้อความ error "Field is required"
		// กรณีที่ field นั้นถูกกำหนดให้เป็น "email" (รูปแบบอีเมล)
		case "email":
			errors[field] = "Invalid email format" // ข้อความ error "Invalid email format"
		// กรณีที่ field นั้นถูกกำหนดให้มี "min" (ความยาวขั้นต่ำ)
		case "min":
			// ข้อความ error "Field must be at least N characters"
			errors[field] = field + " must be at least " + err.Param() + " characters"
		}
	}
	// คืนค่า map ที่บรรจุข้อความ error
	return errors
}
