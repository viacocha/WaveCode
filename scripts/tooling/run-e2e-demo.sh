#!/usr/bin/env bash
set -euo pipefail

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
sample_wav="${1:-$root_dir/artifacts/wavecode-sample.wav}"
api_base="${API_BASE:-http://127.0.0.1:8080}"
record_base="${RECORD_BASE:-http://127.0.0.1:8082}"
file_base="${FILE_BASE:-http://127.0.0.1:8083}"

mkdir -p "$(dirname "$sample_wav")"

if [[ ! -f "$sample_wav" ]]; then
  "$root_dir/scripts/tooling/generate-sample-wav.sh" "$sample_wav" >/dev/null
fi

numeric_payload="1234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890"
metadata='{
  "session_id":"ES-20260408-01A3F9",
  "protocol_version":1,
  "modulation_profile":1,
  "captured_at":"2026-04-08T10:00:00Z",
  "decode_result":{
    "decode_status":"SUCCESS",
    "verify_status":"PASS",
    "confidence_score":0.97,
    "numeric_payload":"'"$numeric_payload"'",
    "device_digest":"demo-digest",
    "crc_passed":true,
    "signature_present":false,
    "signature_passed":false,
    "error_correction_count":0,
    "decoder_version":"b-0.1.0",
    "error_code":""
  },
  "audio_meta":{
    "sample_rate":8000,
    "duration_ms":1000,
    "channels":1,
    "format":"wav",
    "sha256":"demo"
  },
  "client_meta":{
    "client_id":"ubuntu-b-01",
    "os_version":"Ubuntu",
    "app_version":"0.1.0",
    "mic_name":"built-in"
  }
}'

echo "[1/5] health checks"
curl -fsS "$api_base/healthz"
echo
curl -fsS "$record_base/healthz"
echo
curl -fsS "$file_base/healthz"
echo

echo "[2/5] upload transmission"
upload_response="$(curl -fsS -X POST "$api_base/api/v1/transmissions" \
  -F "metadata=$metadata" \
  -F "audio_file=@$sample_wav")"
echo "$upload_response"

transmission_id="$(printf '%s' "$upload_response" | sed -n 's/.*"transmission_id":"\([^"]*\)".*/\1/p')"
audio_asset_id="$(printf '%s' "$upload_response" | sed -n 's/.*"audio_asset_id":"\([^"]*\)".*/\1/p')"

if [[ -z "$transmission_id" || -z "$audio_asset_id" ]]; then
  echo "failed to parse ids from upload response" >&2
  exit 1
fi

echo "[3/5] query gateway detail"
curl -fsS "$api_base/api/v1/transmissions/$transmission_id"
echo

echo "[4/5] query record-service detail"
curl -fsS "$record_base/api/v1/records/$transmission_id"
echo

echo "[5/5] query file-service metadata"
curl -fsS "$file_base/api/v1/audio-assets/$audio_asset_id"
echo

echo "transmission_id=$transmission_id"
echo "audio_asset_id=$audio_asset_id"
echo "sample_wav=$sample_wav"
