#!/usr/bin/env bash
set -euo pipefail

echo "[WaveCode] bootstrap start"
echo "1. Check Flutter, Rust, Go, Docker installation"
echo "2. Run backend go workspace sync"
echo "3. Prepare local directories"

mkdir -p postgres-data redis-data minio-data

echo "[WaveCode] bootstrap complete"
