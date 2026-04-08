package utils

import (
	// นำเข้าแพ็กเกจ bcrypt สำหรับการเข้ารหัสผ่าน (hashing)

	"helpdesk/internal/models"
	"time"

	"github.com/golang-jwt/jwt"
	"golang.org/x/crypto/bcrypt"
)

// HashPassword เป็นฟังก์ชันสำหรับแปลงรหัสผ่าน (password) ให้อยู่ในรูปแบบที่เข้ารหัส (hash)
// ซึ่งไม่สามารถย้อนกลับมาเป็นรหัสผ่านเดิมได้ เพื่อความปลอดภัย
func HashPassword(password string) (string, error) {
	// bcrypt.GenerateFromPassword ทำการสร้าง hash จาก slice ของ byte ของรหัสผ่าน และพารามิเตอร์ cost
	// bcrypt.DefaultCost คือค่า cost มาตรฐานที่กำหนดความซับซ้อนในการคำนวณเพื่อสร้าง hash
	// ค่า cost ที่สูงขึ้นจะปลอดภัยขึ้น แต่ใช้เวลาในการประมวลผลนานขึ้น
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	// ตรวจสอบว่ามีข้อผิดพลาดในการสร้าง hash หรือไม่
	if err != nil {
		return "", err
	}

	// แปลงผลลัพธ์ที่เป็น byte slice ให้เป็น string แล้วส่งคืนค่า hash
	return string(hashedBytes), nil
}

// CheckPasswordHash เป็นฟังก์ชันสำหรับตรวจสอบว่ารหัสผ่าน (password) ที่ผู้ใช้ป้อน
// ตรงกับ hash ที่เก็บไว้ในฐานข้อมูลหรือไม่
func CheckPasswordHash(password, hash string) bool {
	// bcrypt.CompareHashAndPassword จะเปรียบเทียบรหัสผ่านที่ไม่ได้เข้ารหัส (password)
	// กับรหัสผ่านที่เข้ารหัสแล้ว (hash) ที่เก็บไว้
	// ฟังก์ชันนี้จะคืนค่าเป็น nil ถ้า password ตรงกับ hash
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))

	// คืนค่าเป็น true ถ้าไม่มี error (หมายถึงรหัสผ่านถูกต้อง) และ false ถ้ามี error (หมายถึงรหัสผ่านไม่ตรงกัน)
	return err == nil
}

// const jwtSecret = os.Getenv("JWTSECRET")

func CreateJWT(user models.User, secretKey string) (string, error) {

	// 1. กำหนด Payload หรือ Claims (ข้อมูลที่จะบรรจุใน Token)
	// ข้อมูลเหล่านี้จะถูกเข้ารหัสและสามารถอ่านได้โดยไม่ต้องใช้ Secret Key
	claims := jwt.MapClaims{
		// ข้อมูลเฉพาะผู้ใช้ (Private Claims) ที่ต้องการนำไปใช้ใน Protected Route
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,

		// ข้อมูลมาตรฐาน (Registered Claims)
		// "exp": เวลาหมดอายุของ Token (กำหนดให้หมดอายุใน 24 ชั่วโมง)
		"exp": time.Now().Add(time.Hour * 24).Unix(),
	}

	// 2. สร้าง Token Instance ใหม่
	// กำหนดวิธีการลงนาม (Signing Method) เป็น HMAC-SHA256 (HS256) และใส่ Claims ที่สร้างไว้
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 3. ลงนาม Token (Sign the Token)
	// ใช้ Secret Key (jwtSecret) ในการลงนาม เพื่อสร้าง Signature ให้กับ Token
	// Signature นี้ใช้สำหรับยืนยันความถูกต้องของ Token ในภายหลัง
	t, err := token.SignedString([]byte(secretKey))

	// 4. คืนค่า Token ที่ลงนามแล้ว (String) และตรวจสอบข้อผิดพลาด
	return t, err
}
