# GeneWild

GeneWild is an early-stage artificial-life simulation project: a huge 2D world that runs 24/7, where small creatures move, eat, reproduce, mutate, and slowly reveal what kinds of traits survive.

The first version is intentionally small. The goal is not to build a giant game engine. The goal is to build a performant simulation server and a browser viewer that can inspect any part of a very large living world.

## Vision

GeneWild should feel like a public observatory for digital life:

- a persistent world with water, grass, fruit, and creatures
- creatures with simple senses, energy, movement, reproduction, and DNA
- mutation and inheritance over many generations
- visible evolutionary patterns such as speed, size, vision, fertility, metabolism, and survival strategies
- a web viewer where people can pan around the world and watch local activity
- a server that can keep running on local hardware first, then scale with a relay/cache layer later

## Technical Direction

The planned architecture is:

- Go simulation server owns the real world state.
- The world is split into chunks instead of storing or sending the full map.
- Terrain is mostly procedural and deterministic from seed; only changes need persistence.
- Creatures live in memory during simulation and are associated with world chunks.
- A database stores snapshots, events, and changed chunks, but is not the hot update loop.
- A browser viewer renders only the visible chunk range.
- Realtime updates are sent by chunk subscription, not by broadcasting the whole world.

The browser renderer is expected to be a lightweight WebGL/WebGPU 2D viewer, likely PixiJS, while the simulation remains server-authoritative in Go.

## Tiny Prototype

The current prototype runs a `2000 x 2000` in-memory tile world with 500 creatures wandering around. Each tile is a square slot for terrain assets such as grass, water, mud, sand, or stone, and each creature is at least one tile in size. The Go backend owns the simulation and streams creature snapshots over WebSocket. The browser viewer uses Vite and PixiJS to render visible textured tile windows, a terrain-only minimap, and pixel-stepped creature movement.

The viewer uses a camera instead of fitting the full world on screen. You see a device-sized portion of the map, can drag to pan on desktop or mobile, zoom from 100% up to 300%, and jump by minimap click/tap. The current tile address is shown in the `GW-001000-001000` format.

### Run Locally

Requirements:

- Go
- Bun

Optional local environment files:

```bash
cp .env.example .env
cp web/.env.example web/.env
```

Start the backend:

```bash
make dev-server
```

Start the web viewer in another terminal:

```bash
make dev-web
```

Or start both together:

```bash
make dev
```

`make dev` runs the Vite viewer with frontend hot module reload and restarts the Go backend when files under `cmd/genewild`, `internal`, `go.mod`, or `go.sum` change.

Open:

```text
http://localhost:5173
```

Saved worlds page:

```text
http://localhost:5173/worlds.html
```

Backend stats page:

```text
http://localhost:8080/dev-stats.html
```

During development, Vite proxies `/api` requests to the Go backend through `GENEWILD_BACKEND_URL`. The viewer connects to `VITE_WS_URL` when set, otherwise it derives the WebSocket endpoint from `VITE_API_BASE_URL` or the current origin.

Useful checks:

```bash
make test
make build
curl "http://${GENEWILD_HOST:-127.0.0.1}:${GENEWILD_PORT:-8080}/api/health"
curl "http://${GENEWILD_HOST:-127.0.0.1}:${GENEWILD_PORT:-8080}/api/tiles?x=950&y=950&columns=96&rows=64"
curl "http://${GENEWILD_HOST:-127.0.0.1}:${GENEWILD_PORT:-8080}/api/minimap?width=64&height=64"
curl "http://${GENEWILD_HOST:-127.0.0.1}:${GENEWILD_PORT:-8080}/api/address?address=GW-001000-001000"
curl "http://${GENEWILD_HOST:-127.0.0.1}:${GENEWILD_PORT:-8080}/api/state"
curl "http://${GENEWILD_HOST:-127.0.0.1}:${GENEWILD_PORT:-8080}/api/worlds"
curl "http://${GENEWILD_HOST:-127.0.0.1}:${GENEWILD_PORT:-8080}/api/dev/stats"
```

Generate a saved world JSON file:

```bash
scripts/generate-world.sh --name "First wild" --columns 2000 --rows 2000
```

Generated worlds are stored under `data/worlds` by default. The worlds page can generate, preview, load, and remove those files.

### Environment

Backend:

- `GENEWILD_HOST`: backend bind host, defaults to `127.0.0.1`
- `GENEWILD_PORT`: backend port, falling back to `PORT`, then `8080`
- `GENEWILD_ENV`: runtime mode, defaults to `development`
- `GENEWILD_DEV_STATS`: enables the Go process stats API, defaults to true only when `GENEWILD_ENV=development`
- `GENEWILD_ALLOWED_ORIGINS`: comma-separated browser origins for API/WebSocket access
- `GENEWILD_TICK_RATE`: simulation ticks per second
- `GENEWILD_SNAPSHOT_RATE`: WebSocket snapshots per second
- `GENEWILD_WORLD_COLUMNS`: world width in square tiles
- `GENEWILD_WORLD_ROWS`: world height in square tiles
- `GENEWILD_TILE_SIZE`: render-size hint for each tile
- `GENEWILD_CREATURE_COUNT`: number of creatures spawned at startup
- `GENEWILD_WORLD_DIR`: directory containing saved world JSON files
- `GENEWILD_WORLD_ID`: optional saved world ID to load at startup
- `GENEWILD_WEB_DIR`: optional built frontend directory to serve from the Go backend

Frontend:

- `GENEWILD_WEB_HOST`: Vite dev/preview host
- `GENEWILD_WEB_PORT`: Vite dev/preview port
- `GENEWILD_BACKEND_URL`: backend URL used by the Vite dev proxy
- `VITE_API_BASE_URL`: browser API base URL, empty for same-origin
- `VITE_WS_URL`: browser WebSocket URL

### Build and Start

Build the deployable binary and frontend assets:

```bash
scripts/build.sh
```

Start the built app with the Go backend serving `web/dist`:

```bash
scripts/start.sh
```

For a container or host platform, set `GENEWILD_HOST=0.0.0.0` and either `GENEWILD_PORT` or the platform-provided `PORT`.

## Documentation

- [Technical Architecture](docs/technical-architecture.md)
- [World Simulation](docs/world-simulation.md)
- [Viewer and Networking](docs/viewer-and-networking.md)
- [Roadmap](docs/roadmap.md)

## Current Status

This repository now contains the first small runnable prototype. It is intentionally simple: saved world JSON files exist, but there is no database, food, reproduction, DNA, or chunk streaming yet.

## License

Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE).
