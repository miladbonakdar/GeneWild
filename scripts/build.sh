#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

if [[ "${SKIP_INSTALL:-0}" != "1" ]]; then
  (cd web && bun install --frozen-lockfile)
fi

(cd web && bun run build)
go build -o bin/genewild ./cmd/genewild
