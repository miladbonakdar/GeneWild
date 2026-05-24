#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

: "${GENEWILD_WEB_DIR:=web/dist}"
export GENEWILD_WEB_DIR

exec ./bin/genewild
