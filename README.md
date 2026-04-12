# 🎫 Ticket System — ระบบแจ้งซ่อมออนไลน์

ระบบแจ้งซ่อมออนไลน์ (Online Repair Ticket System) พัฒนาด้วย **Vue 3** สำหรับ Frontend และ **Go + Fiber** สำหรับ Backend API

---

## 🚀 Tech Stack

| ส่วน | เทคโนโลยี |
|------|-----------|
| Frontend | Vue 3, JavaScript |
| Backend | Go, Go Fiber |
| Package Manager | npm |

---

## 📁 โครงสร้างโปรเจค

```
ticket_system/
├── frontend/        # Vue 3 Frontend
├── go_api/          # Go Fiber Backend API
├── package.json
└── package-lock.json
```

---

## ⚙️ การติดตั้งและรันโปรเจค

### ความต้องการเบื้องต้น

- [Node.js](https://nodejs.org/) >= 18
- [Go](https://golang.org/) >= 1.20
- npm

---

### 1. Clone โปรเจค

```bash
git clone https://github.com/mrnattavutkhuntamli-dev/ticket_system.git
cd ticket_system
```

---

### 2. รัน Backend (Go Fiber)

```bash
cd go_api
go mod tidy
go run main.go
```

API จะรันที่ `http://localhost:3000` (หรือตามที่กำหนดใน config)

---

### 3. รัน Frontend (Vue 3)

```bash
cd frontend
npm install
npm run dev
```

Frontend จะรันที่ `http://localhost:5173`

---

## ✨ ฟีเจอร์หลัก

- 📋 แจ้งซ่อมออนไลน์ — สร้าง Ticket แจ้งปัญหาได้ง่าย
- 🔍 ติดตามสถานะ — ดูความคืบหน้าของการซ่อมแซม
- 📊 จัดการ Ticket — ระบบสำหรับผู้ดูแลจัดการคำร้อง
- 🔗 REST API — Backend พร้อมสำหรับการเชื่อมต่อ

---

## 👤 ผู้พัฒนา

**Nattavut Khuntamli**
- GitHub: [@mrnattavutkhuntamli-dev](https://github.com/mrnattavutkhuntamli-dev)

---

## 📄 License

This project is open source and available under the [MIT License](LICENSE).
