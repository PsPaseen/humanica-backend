# humanica-back

API ที่เขียนด้วย Go สำหรับ humanica-front ใช้ Postgres (Supabase) เป็นฐานข้อมูล และใช้ Supabase Storage เก็บรูปโปรไฟล์

## Endpoints

| Method | Path | คำอธิบาย |
|---|---|---|
| POST | `/api/auth/login` | รับ `{ email, password }` คืน `{ token, employee }` |
| GET | `/api/profile/{id}` | ดึงข้อมูลโปรไฟล์ |
| GET | `/api/profile/{id}/history?days=7` | ประวัติการแก้ไข เรียงจากใหม่ไปเก่า |
| GET | `/api/skills/options` | รายการทักษะที่เลือกได้ |
| POST | `/api/upload/photo` | อัปโหลดรูปแบบ multipart (`id`, `file`) รองรับ JPG/PNG ขนาดไม่เกิน 2 MB |
| POST | `/api/profile/update` | บันทึกเฉพาะช่องที่เปลี่ยน และเก็บประวัติแยกทีละช่อง |

ทุก endpoint ยกเว้น login ต้องแนบ header `Authorization: Bearer <token>` และพนักงานดูหรือแก้ไขได้เฉพาะโปรไฟล์ของตัวเองเท่านั้น

## โครงสร้างโปรเจกต์

- `entities/` – type ต่าง ๆ
- `repositories/` – คำสั่ง SQL (pgx) และการเชื่อมต่อ Supabase Storage
- `handlers/` – จัดการ HTTP, ตรวจสอบข้อมูล และยืนยันตัวตน
