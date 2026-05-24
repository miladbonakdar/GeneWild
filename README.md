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

## Documentation

- [Technical Architecture](docs/technical-architecture.md)
- [World Simulation](docs/world-simulation.md)
- [Viewer and Networking](docs/viewer-and-networking.md)
- [Roadmap](docs/roadmap.md)

## Current Status

This repository currently contains planning and technical documentation only. Implementation will start with a minimal huge-world prototype: one procedural world, one creature, one viewer, and chunk-based data access.

## License

Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE).
