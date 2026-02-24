#!/usr/bin/env bash
# ============================================================
#  send_syslog.sh — ส่ง Syslog log ไปยัง Ingest Service
#
#  Usage:
#    bash send_syslog.sh                         # ส่ง firewall.log ผ่าน UDP
#    bash send_syslog.sh --tcp                   # ส่งผ่าน TCP
#    bash send_syslog.sh --file logs/nginx_access.log  # ส่งไฟล์อื่น
#    bash send_syslog.sh --host 10.0.0.1 --port 514    # กำหนด host/port
# ============================================================

set -euo pipefail

# --- Default Config ---
HOST="${SYSLOG_HOST:-localhost}"
PORT="${SYSLOG_PORT:-514}"
PROTOCOL="udp"
LOG_FILE="$(dirname "$0")/logs/firewall.log"
DELAY=0.1   # วินาที ระหว่างแต่ละบรรทัด

# --- Parse Arguments ---
while [[ $# -gt 0 ]]; do
    case "$1" in
        --tcp)      PROTOCOL="tcp"; shift ;;
        --udp)      PROTOCOL="udp"; shift ;;
        --host)     HOST="$2";      shift 2 ;;
        --port)     PORT="$2";      shift 2 ;;
        --file)     LOG_FILE="$2";  shift 2 ;;
        --delay)    DELAY="$2";     shift 2 ;;
        --help|-h)
            echo "Usage: $0 [--tcp|--udp] [--host HOST] [--port PORT] [--file FILE] [--delay SEC]"
            exit 0
            ;;
        *)
            echo "Unknown option: $1" >&2
            exit 1
            ;;
    esac
done

# --- Validate ---
if [[ ! -f "$LOG_FILE" ]]; then
    echo "❌ Log file not found: $LOG_FILE" >&2
    exit 1
fi

TOTAL_LINES=$(grep -c '' "$LOG_FILE" || echo 0)
echo "📡 Sending syslog messages to $HOST:$PORT ($PROTOCOL)"
echo "📄 Source file: $LOG_FILE ($TOTAL_LINES lines)"
echo "⏱️  Delay: ${DELAY}s between messages"
echo "---"

COUNT=0

if [[ "$PROTOCOL" == "udp" ]]; then
    # ─── UDP Mode (ส่งทีละบรรทัดผ่าน nc -u) ───
    while IFS= read -r line; do
        if [[ -n "$line" ]]; then
            echo "$line" | nc -u -w1 "$HOST" "$PORT" 2>/dev/null || true
            COUNT=$((COUNT + 1))
            echo "  [$COUNT/$TOTAL_LINES] ✅ Sent (UDP)"
            sleep "$DELAY"
        fi
    done < "$LOG_FILE"

elif [[ "$PROTOCOL" == "tcp" ]]; then
    # ─── TCP Mode (ส่งทีละบรรทัดแยก connection) ───
    while IFS= read -r line; do
        if [[ -n "$line" ]]; then
            echo "$line" | nc -w1 "$HOST" "$PORT" 2>/dev/null || true
            COUNT=$((COUNT + 1))
            echo "  [$COUNT/$TOTAL_LINES] ✅ Sent (TCP)"
            sleep "$DELAY"
        fi
    done < "$LOG_FILE"
fi

echo "---"
echo "🎉 Done! Sent $COUNT syslog messages via $PROTOCOL to $HOST:$PORT"
