# Log Management System (Demo)

ระบบบริหารจัดการ Log (Log Management System) แบบ Full-Stack รองรับการ Ingest ข้อมูลจากหลากหลายแหล่ง นำมา Normalize เข้าสู่ Schema กลาง, จัดเก็บเพื่อค้นหา, วิเคราะห์ผ่าน Dashboard, และสามารถตั้งเตือน (Alert) ได้

## 📐 Architecture / สถาปัตยกรรม
โปรเจคนี้ประกอบด้วยส่วนประกอบหลักๆ ดังนี้:
1. **Collector / Ingest Service (Go 1.23)**
   - รอรับ Log ผ่าน Syslog (UDP/TCP) ทางพอร์ต 514
   - รองรับ HTTP JSON / File Batch ทางพอร์ต 8081
   - ทำการ Parse วันที่, IP, เนื้อหาข้อความ เข้าสู่ Normalized Schema
2. **Backend Service (Go 1.24, Fiber)**
   - ให้บริการ RESTful API สำหรับระบบ Frontend
   - จัดการระบบ User Authentication & JWT Auth
   - จัดการ Dashboard, Alert Rules, และ Search Query
3. **Frontend Service (React, Vite, Tailwind CSS)**
   - Dashboard แสดงผลสถิติ Log Timeline และ Top IPs / Users
   - หน้าค้นหาข้อมูลแบบ Real-time
   - ระบบจัดการ Alert Rules
4. **Database (PostgreSQL 15)**
   - จัดเก็บข้อมูลผู้ใช้และ Log ในรูปแบบ Relational และ JSONB สำหรับข้อมูลกึ่งโครงสร้าง (semi-structured)

## 📦 การติดตั้งและการใช้งานด้วย Docker Compose (Appliance Mode)

### ความต้องการของระบบ (Prerequisites)
- Docker และ Docker Compose ถูกติดตั้งบนเครื่อง (รองรับเดสก์ท็อปและเซิร์ฟเวอร์ Ubuntu 22.04+)

### ขั้นตอนการเริ่มระบบ
1. โคลน Repository และเข้าไปในโฟลเดอร์โปรเจค
   ```bash
   git clone <repo-url>
   cd log-management-system
   ```

2. ตั้งค่าไฟล์ Environment Variable
   ```bash
   cp .env.example .env
   # แก้ไขไฟล์ .env ตามต้องการหากจำเป็น
   ```

3. สั่ง Build และ Run ระบบทั้งหมดด้วยคำสั่ง `make`
   ```bash
   make up
   ```
   *หมายเหตุ: คำสั่งนี้จะทำการรัน `docker-compose up -d --build` ให้โดยอัตโนมัติ*

4. การเข้าใช้งานระบบ:
   - **Frontend UI:** `http://localhost:80` (ถ้าใช้ Mac เช็คดูว่า port 80 ชนกับอะไรไหม ถ้าไม่ขึ้นให้ไปแก้ port หน้าบ้านใน docker-compose.yml เป็น 3000:80)
   - **Backend API:** `http://localhost:8080`
   - **Ingest API:** `http://localhost:8081`

5. บัญชีสำหรับ Login (Admin) ทดสอบ:
   - **Email:** `admin@example.com`
   - **Password:** `admin123`

6. การหยุดการทำงานของระบบ
   ```bash
   make down
   ```
   หากต้องการล้างข้อมูลฐานข้อมูลด้วย (Clear Data):
   ```bash
   make clean
   ```

## 🧪 การจำลองส่งข้อมูล Log เข้าสู่ระบบ

ในโฟลเดอร์ `samples/` มีสคริปต์สำหรับส่งข้อมูลทดสอบเข้าไปยังระบบ:

- **ส่ง Syslog:** (จำลอง Firewall, Windows Event Log)
  ```bash
  bash samples/send_syslog.sh
  ```
- **ส่งผ่าน HTTP (REST API):** (จำลอง M365, AWS CloudTrail, CrowdStrike)
  ```bash
  python3 samples/post_logs.py
  ```

## 📁 โครงสร้างโปรเจค (Project Structure)
- `backend/` - โค้ด Backend API (Go Fiber)
- `frontend/` - โค้ดส่วนโชว์หน้า UI Dashboard (React, Vite)
- `ingests/` - Service แยกเฉพาะสำหรับการรับและประมวลผล Log ก่อนบันทึกลงฐานข้อมูล (Go)
- `database/` - สคริปต์ `init.sql` สำหรับเตรียมตารางตั้งแต่รัน DB ครั้งแรก
- `samples/` - ชุดสคริปต์และไฟล์ตัวอย่าง Log สำหรับทดสอบระบบ

## ⚠️ ระบบ CI/CD (GitHub Actions)
ระบบมีการตั้งค่า GitHub Actions CI Pipeline ในโฟลเดอร์ `.github/workflows/ci.yml` เพื่อให้ทุกครั้งที่มีการ Push หรือ Pull Request เข้า Branch `main`:
1. รัน Unit Test ฝั่ง Backend (Go)
2. รัน Unit Test ฝั่ง Ingest (Go)
3. ตรวจสอบการ Build ฝั่ง Frontend (Node.js)
4. ยืนยันว่า `docker-compose build` ทำงานผ่าน 100%
