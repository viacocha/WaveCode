#!/usr/bin/env bash
set -euo pipefail

output_path="${1:-/tmp/wavecode-sample.wav}"
sample_rate=8000
channels=1
bits_per_sample=16
duration_seconds=1
byte_rate=$((sample_rate * channels * bits_per_sample / 8))
block_align=$((channels * bits_per_sample / 8))
data_size=$((byte_rate * duration_seconds))
riff_size=$((36 + data_size))

le16hex() {
  local value="$1"
  printf "%02x%02x" $((value & 0xff)) $(((value >> 8) & 0xff))
}

le32hex() {
  local value="$1"
  printf "%02x%02x%02x%02x" \
    $((value & 0xff)) \
    $(((value >> 8) & 0xff)) \
    $(((value >> 16) & 0xff)) \
    $(((value >> 24) & 0xff))
}

mkdir -p "$(dirname "$output_path")"

{
  printf "52494646"
  le32hex "$riff_size"
  printf "57415645666d7420"
  le32hex 16
  le16hex 1
  le16hex "$channels"
  le32hex "$sample_rate"
  le32hex "$byte_rate"
  le16hex "$block_align"
  le16hex "$bits_per_sample"
  printf "64617461"
  le32hex "$data_size"
  dd if=/dev/zero bs=1 count="$data_size" 2>/dev/null | xxd -p -c 999999
} | xxd -r -p > "$output_path"

echo "$output_path"
