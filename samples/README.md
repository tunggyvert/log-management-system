# 📋 Samples — ไฟล์ Log ตัวอย่าง & สคริปต์ส่ง Log

ไดเรกทอรีนี้ประกอบด้วย **ไฟล์ log ตัวอย่าง** สำหรับ data source ทั้ง 6 ประเภท
และ **สคริปต์สำหรับส่ง log** เข้าสู่ระบบผ่าน 3 ช่องทาง

---

## 📂 โครงสร้างไฟล์

```
samples/
├── README.md              # ← คุณอยู่ที่นี่
├── send_syslog.sh         # ส่ง Syslog ผ่าน UDP/TCP
├── post_logs.py           # ส่ง JSON log ผ่าน HTTP API
├── upload_file.sh         # อัปโหลดไฟล์ log (File Batch)
└── logs/
    ├── firewall.log           # Firewall Syslog (RFC3164)
    ├── nginx_access.log       # Web Server Access Log (Syslog)
    ├── windows_security.log   # Windows Event Log (Key=Value)
    ├── aws_cloudtrail.json    # AWS CloudTrail (JSONL)
    ├── m365_audit.json        # Microsoft 365 Audit (JSONL)
    └── crowdstrike.json       # CrowdStrike Falcon (JSONL)
```

---

## 📊 Data Sources

| Source | Format | ไฟล์ | จำนวน Records |
|---|---|---|---|
| Firewall | Syslog RFC3164 | `logs/firewall.log` | 20 |
| Nginx Web Server | Syslog RFC3164 | `logs/nginx_access.log` | 15 |
| Windows Security | Key=Value | `logs/windows_security.log` | 20 |
| AWS CloudTrail | JSONL | `logs/aws_cloudtrail.json` | 12 |
| Microsoft 365 | JSONL | `logs/m365_audit.json` | 12 |
| CrowdStrike Falcon | JSONL | `logs/crowdstrike.json` | 10 |

---

## 🚀 วิธีใช้งาน

> **หมายเหตุ:** ต้องรันระบบผ่าน Docker Compose ก่อน:
> ```bash
> docker compose up -d
> ```

### 1️⃣ ส่ง Syslog (UDP/TCP)

```bash
# ส่ง firewall log ผ่าน UDP (default)
bash samples/send_syslog.sh

# ส่ง nginx log ผ่าน TCP
bash samples/send_syslog.sh --tcp --file samples/logs/nginx_access.log

# กำหนด host/port
bash samples/send_syslog.sh --host 10.0.0.1 --port 514
```

### 2️⃣ ส่ง HTTP JSON API

```bash
# ส่ง log ทุกประเภท (aws, windows, m365, crowdstrike)
python3 samples/post_logs.py

# ส่งเฉพาะ AWS CloudTrail
python3 samples/post_logs.py --source aws_cloudtrail

# ส่งเฉพาะ Windows Event Log
python3 samples/post_logs.py --source windows

# กำหนด Tenant ID
python3 samples/post_logs.py --tenant 22222222-2222-2222-2222-222222222222
```

### 3️⃣ อัปโหลดไฟล์ (File Batch)

```bash
# อัปโหลดทุกไฟล์ตัวอย่าง
bash samples/upload_file.sh

# อัปโหลดไฟล์เดียว
bash samples/upload_file.sh --file samples/logs/aws_cloudtrail.json --source aws_cloudtrail

# กำหนด Tenant ID
bash samples/upload_file.sh --tenant 22222222-2222-2222-2222-222222222222
```

---

## ⚙️ Environment Variables

| Variable | Default | คำอธิบาย |
|---|---|---|
| `SYSLOG_HOST` | `localhost` | Syslog destination host |
| `SYSLOG_PORT` | `514` | Syslog destination port |
| `INGEST_HOST` | `http://localhost:8081` | HTTP Ingest API URL |
| `TENANT_ID` | `11111111-1111-1111-1111-111111111111` | Default Tenant ID (Demo Company A) |

---

## 🔑 Tenant IDs ที่มีอยู่ (Seed Data)

| Tenant ID | ชื่อ |
|---|---|
| `11111111-1111-1111-1111-111111111111` | Demo Company A |
| `22222222-2222-2222-2222-222222222222` | Demo Company B |
