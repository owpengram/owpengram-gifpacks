#!/usr/bin/env bash
# Builds the GIF pack release archives (<pack_id>-v<version>.zip) a server
# imports from TELESRV_GIF_PACKS_DIR. Checks every pack first: pack.json
# against the server's format, every file's sha256, and with ffprobe that each
# file is silent H.264 of the size and length pack.json says.
#
#   ./build-packs.sh                    every pack into dist/
#   ./build-packs.sh owpengram-gifs     just that pack (repeat for more)
#   ./build-packs.sh -o /tmp/packs      another output folder
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"

if ! command -v go >/dev/null 2>&1; then
  echo "[ERROR] Go is not installed or not on PATH -- https://go.dev/dl/" >&2
  exit 1
fi
echo "[..] go test ./..."
go test ./...
go run ./cmd/gifpack-build "$@"
