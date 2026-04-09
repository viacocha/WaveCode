#!/usr/bin/env bash
set -euo pipefail

echo "[CI] run go test"
cd backend
go test ./...
