# Technical Architecture

GeneWild is a long-running artificial-life simulation with a web viewer. Its core challenge is not sprite rendering; it is simulating and observing a very large world without loading, updating, or sending everything at once.

## Target Shape

```text
Go simulation server
  owns the authoritative world
  updates active chunks and creatures
  writes snapshots/events asynchronously
  publishes changed chunks

Realtime fanout layer
  manages browser connections
  tracks chunk subscriptions
  sends latest visible state

Browser viewer
  requests visible terrain chunks
  subscribes to visible creature updates
  renders and interpolates locally
```

For the first prototype, the Go simulation server serves HTTP and WebSocket traffic directly. A separate fanout layer becomes important when public traffic grows.

## Current Tiny Prototype

The current runnable slice is intentionally smaller than the final architecture:

- Go backend on `127.0.0.1:8080`
- Vite/PixiJS viewer on `127.0.0.1:5173`
- `2000 x 2000` tile world
- 500 wander-only creatures
- visible grass, water, mud, sand, and stone tile terrain loaded from `/api/tiles`
- compact terrain overview loaded from `/api/minimap`
- saved world JSON generation/loading through `cmd/worldgen`, `data/worlds`, and `/api/worlds`
- tile address resolution through `/api/address` and the `internal/address` package
- creature snapshots over `/api/state` and `/ws`
- no database, chunk loading, food, reproduction, or DNA yet

## World Model

The world can be logically enormous, for example `100000 x 100000` tiles. It must not be stored as one huge array of Go structs. Instead, the world is divided into chunks.

Recommended initial defaults:

- tile size: logical unit chosen by the simulation
- chunk size: `128 x 128` tiles
- terrain source: deterministic procedural generation from a world seed
- changed terrain/food state: stored as chunk deltas
- creature ownership: each creature belongs to one current chunk

Chunks are the shared unit for simulation, persistence, network subscription, and browser rendering.

## Server Responsibilities

The Go server should:

- keep the authoritative simulation state in memory
- process world ticks at a fixed simulation rate
- maintain spatial indexes by chunk
- update active chunks at high fidelity
- update distant chunks lazily or statistically
- batch persistence writes
- expose chunk data over HTTP
- publish creature and food changes over realtime channels

The database should never be the per-frame coordination mechanism. It is for durability, replay, analytics, and recovery.

## Storage Direction

The first local storage layer should be simple:

- snapshot world metadata and seed
- persist changed chunks
- persist creature snapshots periodically
- append important lifecycle events such as birth, death, mutation, and lineage

Good candidates:

- Pebble for local key-value chunk/event storage
- SQLite for metadata, admin views, and early analysis
- Postgres later if public querying, dashboards, users, or larger operations require it

## Browser Direction

The browser client is a viewer, not the source of truth. It should:

- pan and zoom over the world
- request only visible terrain chunks
- show overview navigation without loading all detailed tiles
- show stable tile addresses for the current camera position
- subscribe only to visible or nearby chunk updates
- render simple sprites/tiles with a 2D WebGL/WebGPU library
- interpolate creature movement between server updates
- gracefully lower update frequency or detail when overloaded

PixiJS is the preferred initial renderer because it is web-native and optimized for many simple 2D sprites.

## Scaling Direction

The initial Mac mini server can prove the simulation. For many public viewers, the likely bottleneck is outbound network bandwidth and connection fanout, not local rendering.

The scalable shape is:

```text
Mac mini simulation -> publish compact chunk updates -> cloud relay/cache -> browsers
```

The relay can hold many WebSocket/SSE/WebTransport connections while the simulation server publishes each chunk update once.
