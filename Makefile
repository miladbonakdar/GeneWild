GENEWILD_HOST ?= 127.0.0.1
GENEWILD_PORT ?= $(or $(PORT),8080)
GENEWILD_ENV ?= development
GENEWILD_DEV_STATS ?= true
GENEWILD_WEB_HOST ?= 127.0.0.1
GENEWILD_WEB_PORT ?= 5173
GENEWILD_BACKEND_URL ?= http://$(GENEWILD_HOST):$(GENEWILD_PORT)
GENEWILD_WORLD_COLUMNS ?= 2000
GENEWILD_WORLD_ROWS ?= 2000
GENEWILD_TILE_SIZE ?= 16
GENEWILD_CREATURE_COUNT ?= 500
GENEWILD_WORLD_DIR ?= data/worlds
GENEWILD_WORLD_ID ?=

export GENEWILD_HOST
export GENEWILD_PORT
export GENEWILD_ENV
export GENEWILD_DEV_STATS
export GENEWILD_WEB_HOST
export GENEWILD_WEB_PORT
export GENEWILD_BACKEND_URL
export GENEWILD_WORLD_COLUMNS
export GENEWILD_WORLD_ROWS
export GENEWILD_TILE_SIZE
export GENEWILD_CREATURE_COUNT
export GENEWILD_WORLD_DIR
export GENEWILD_WORLD_ID

.PHONY: dev dev-server dev-web generate-world test build start

dev:
	go run ./cmd/dev

dev-server:
	go run ./cmd/dev --server-only

dev-web:
	cd web && bun run dev

generate-world:
	go run ./cmd/worldgen

test:
	go test ./...

build:
	scripts/build.sh

start:
	scripts/start.sh
