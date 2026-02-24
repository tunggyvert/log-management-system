#!/usr/bin/env python3
"""
post_logs.py — ส่ง Log ไปยัง Ingest HTTP API

ส่ง JSON log ทีละ record ผ่าน POST /api/ingest
รองรับทั้ง JSON Array ([{...}, {...}]) และ JSONL (บรรทัดละ JSON)
ไม่ต้อง pip install — ใช้เฉพาะ Python standard library

Usage:
    python3 post_logs.py                                # ส่ง log ทุกประเภท
    python3 post_logs.py --source aws_cloudtrail        # ส่งเฉพาะ AWS CloudTrail
    python3 post_logs.py --source windows               # ส่งเฉพาะ Windows Event
    python3 post_logs.py --host http://10.0.0.1:8081    # กำหนด host
    python3 post_logs.py --tenant 22222222-2222-2222-2222-222222222222  # กำหนด tenant
"""

import argparse
import json
import os
import sys
import time
import urllib.request
import urllib.error

# ─── Configuration ───────────────────────────────────────────

SCRIPT_DIR = os.path.dirname(os.path.abspath(__file__))
LOGS_DIR = os.path.join(SCRIPT_DIR, "logs")

# Mapping: source name -> (log file, X-Log-Source header, format)
# format: "json" = JSON array or JSONL, "text" = plain text (one line per record)
SOURCE_MAP = {
    "aws_cloudtrail": ("aws_cloudtrail.json", "aws_cloudtrail", "json"),
    "windows":        ("windows_security.log", "windows",        "text"),
    "m365":           ("m365_audit.json",       "microsoft365", "json"),
    "crowdstrike":    ("crowdstrike.json",      "crowdstrike",    "json"),
}


def load_records(filepath: str, fmt: str) -> list[str]:
    """โหลด records จากไฟล์ — รองรับทั้ง JSON Array และ JSONL และ plain text"""
    with open(filepath, "r", encoding="utf-8") as f:
        content = f.read().strip()

    if fmt == "text":
        # Plain text: ทีละบรรทัด
        return [line for line in content.splitlines() if line.strip()]

    # JSON format: ลอง parse เป็น array ก่อน ถ้าไม่ได้ถือว่าเป็น JSONL
    try:
        data = json.loads(content)
        if isinstance(data, list):
            # JSON Array — แปลงแต่ละ element กลับเป็น JSON string
            return [json.dumps(item, ensure_ascii=False) for item in data]
        else:
            # Single JSON object
            return [json.dumps(data, ensure_ascii=False)]
    except json.JSONDecodeError:
        pass

    # Fallback: JSONL (one JSON per line)
    records = []
    for line in content.splitlines():
        line = line.strip()
        if line:
            try:
                json.loads(line)  # validate
                records.append(line)
            except json.JSONDecodeError:
                continue
    return records


def send_log(host: str, tenant_id: str, source: str, payload: str) -> dict:
    """ส่ง log 1 record ไปยัง Ingest API"""
    url = f"{host}/api/ingest"
    headers = {
        "Content-Type":  "application/json",
        "X-Tenant-ID":   tenant_id,
        "X-Log-Source":  source,
    }

    data = payload.encode("utf-8")
    req = urllib.request.Request(url, data=data, headers=headers, method="POST")

    try:
        with urllib.request.urlopen(req, timeout=10) as resp:
            body = resp.read().decode("utf-8")
            return {"status": resp.status, "body": json.loads(body)}
    except urllib.error.HTTPError as e:
        body = e.read().decode("utf-8")
        return {"status": e.code, "body": body}
    except urllib.error.URLError as e:
        return {"status": 0, "error": str(e.reason)}


def process_source(host: str, tenant_id: str, source_name: str, delay: float):
    """อ่านไฟล์ log แล้วส่งทีละ record"""
    if source_name not in SOURCE_MAP:
        print(f"❌ Unknown source: {source_name}")
        print(f"   Available: {', '.join(SOURCE_MAP.keys())}")
        return 0, 0

    filename, log_source, fmt = SOURCE_MAP[source_name]
    filepath = os.path.join(LOGS_DIR, filename)

    if not os.path.exists(filepath):
        print(f"❌ File not found: {filepath}")
        return 0, 0

    records = load_records(filepath, fmt)

    print(f"\n📡 Sending {len(records)} logs — source: {source_name} (X-Log-Source: {log_source})")
    print(f"   Tenant: {tenant_id}")
    print(f"   Target: {host}/api/ingest")
    print("   " + "-" * 50)

    sent = 0
    failed = 0

    for i, record in enumerate(records, 1):
        result = send_log(host, tenant_id, log_source, record)
        status = result.get("status", 0)

        if status in (200, 202):
            sent += 1
            print(f"   [{i}/{len(records)}] ✅ Queued (HTTP {status})")
        else:
            failed += 1
            error = result.get("error", result.get("body", "unknown"))
            print(f"   [{i}/{len(records)}] ❌ Failed (HTTP {status}): {error}")

        if delay > 0:
            time.sleep(delay)

    return sent, failed


def main():
    parser = argparse.ArgumentParser(
        description="Send sample logs to Ingest HTTP API"
    )
    parser.add_argument(
        "--host", default=os.environ.get("INGEST_HOST", "http://localhost:8081"),
        help="Ingest service URL (default: http://localhost:8081)"
    )
    parser.add_argument(
        "--tenant", default=os.environ.get("TENANT_ID", "11111111-1111-1111-1111-111111111111"),
        help="Tenant ID (default: Demo Company A)"
    )
    parser.add_argument(
        "--source", choices=list(SOURCE_MAP.keys()),
        help="Send only a specific source type (default: all)"
    )
    parser.add_argument(
        "--delay", type=float, default=0.1,
        help="Delay between requests in seconds (default: 0.1)"
    )
    args = parser.parse_args()

    print("=" * 60)
    print("  📋 Log Management System — HTTP Log Sender")
    print("=" * 60)

    sources = [args.source] if args.source else list(SOURCE_MAP.keys())
    total_sent = 0
    total_failed = 0

    for source in sources:
        sent, failed = process_source(args.host, args.tenant, source, args.delay)
        total_sent += sent
        total_failed += failed

    print("\n" + "=" * 60)
    print(f"  🎉 Summary: {total_sent} sent, {total_failed} failed")
    print("=" * 60)

    if total_failed > 0:
        sys.exit(1)


if __name__ == "__main__":
    main()
