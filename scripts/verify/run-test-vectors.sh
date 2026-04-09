#!/usr/bin/env bash
set -euo pipefail

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

echo "[Verify] generate local sample wav"
"$root_dir/scripts/tooling/generate-sample-wav.sh" "$root_dir/artifacts/verify-sample.wav" >/dev/null

echo "[Verify] rust workspace"
(
  cd "$root_dir/terminal/wavecode-sdk/rust"
  cargo check --workspace --offline
)

echo "[Verify] go workspace"
(
  cd "$root_dir/backend"
  GOCACHE="$root_dir/.cache/go-build" go test ./...
)

echo "[Verify] complete"
