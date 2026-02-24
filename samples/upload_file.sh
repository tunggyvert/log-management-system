#!/usr/bin/env bash
# ============================================================
#  upload_file.sh — อัปโหลดไฟล์ log ผ่าน File Batch API
#
#  Usage:
#    bash upload_file.sh                                       # อัปโหลดทุกไฟล์
#    bash upload_file.sh --file logs/aws_cloudtrail.json --source aws_cloudtrail
#    bash upload_file.sh --host http://10.0.0.1:8081
#    bash upload_file.sh --tenant 22222222-2222-2222-2222-222222222222
# ============================================================

set -euo pipefail

# --- Default Config ---
HOST="${INGEST_HOST:-http://localhost:8081}"
TENANT="${TENANT_ID:-11111111-1111-1111-1111-111111111111}"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
SINGLE_FILE=""
SINGLE_SOURCE=""

# --- Parse Arguments ---
while [[ $# -gt 0 ]]; do
    case "$1" in
        --host)     HOST="$2";          shift 2 ;;
        --tenant)   TENANT="$2";        shift 2 ;;
        --file)     SINGLE_FILE="$2";   shift 2 ;;
        --source)   SINGLE_SOURCE="$2"; shift 2 ;;
        --help|-h)
            echo "Usage: $0 [--host URL] [--tenant UUID] [--file FILE --source SOURCE]"
            echo ""
            echo "Options:"
            echo "  --host     Ingest service URL (default: http://localhost:8081)"
            echo "  --tenant   Tenant ID UUID"
            echo "  --file     Path to a specific log file"
            echo "  --source   X-Log-Source header value (required with --file)"
            exit 0
            ;;
        *)
            echo "Unknown option: $1" >&2
            exit 1
            ;;
    esac
done

# --- Upload Function ---
upload_file() {
    local filepath="$1"
    local source="$2"
    local filename
    filename=$(basename "$filepath")

    echo "📤 Uploading: $filename (source: $source)"

    HTTP_CODE=$(curl -s -o /tmp/upload_response.json -w "%{http_code}" \
        -X POST "${HOST}/api/ingest/file" \
        -H "X-Tenant-ID: ${TENANT}" \
        -H "X-Log-Source: ${source}" \
        -F "log_file=@${filepath}")

    RESPONSE=$(cat /tmp/upload_response.json 2>/dev/null || echo "{}")

    if [[ "$HTTP_CODE" == "202" || "$HTTP_CODE" == "206" ]]; then
        echo "   ✅ HTTP $HTTP_CODE — $RESPONSE"
    else
        echo "   ❌ HTTP $HTTP_CODE — $RESPONSE"
    fi
}

# --- Main ---
echo "============================================================"
echo "  📋 Log Management System — File Batch Uploader"
echo "============================================================"
echo "  Host:   $HOST"
echo "  Tenant: $TENANT"
echo "------------------------------------------------------------"

if [[ -n "$SINGLE_FILE" ]]; then
    # ส่งไฟล์เดียว
    if [[ -z "$SINGLE_SOURCE" ]]; then
        echo "❌ --source is required when using --file" >&2
        exit 1
    fi
    upload_file "$SINGLE_FILE" "$SINGLE_SOURCE"
else
    # ส่งทุกไฟล์ตัวอย่าง
    upload_file "${SCRIPT_DIR}/logs/firewall.log"        "syslog"
    upload_file "${SCRIPT_DIR}/logs/windows_security.log" "windows"
    upload_file "${SCRIPT_DIR}/logs/aws_cloudtrail.json"  "aws_cloudtrail"
    upload_file "${SCRIPT_DIR}/logs/m365_audit.json"      "microsoft365"
    upload_file "${SCRIPT_DIR}/logs/crowdstrike.json"     "crowdstrike"
    upload_file "${SCRIPT_DIR}/logs/nginx_access.log"     "syslog"
fi

echo "------------------------------------------------------------"
echo "🎉 Upload complete!"
