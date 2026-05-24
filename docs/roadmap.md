# Roadmap

This roadmap keeps GeneWild small at the start and grows toward a public, always-on artificial-life observatory.

## Phase 0: Repository and Design

- Create public repository.
- Capture technical architecture.
- Define world, viewer, and networking direction.
- Keep implementation out until the shape is clear.

## Phase 1: Huge World Prototype

- Create a Go simulation process. Done for the tiny prototype.
- Generate a deterministic world. Started with a `2000 x 2000` in-memory tile world.
- Add terrain types. Started with backend-owned grass, water, mud, sand, and stone tile kinds.
- Expose HTTP endpoints for world snapshots. Done with `/api/tiles`, `/api/minimap`, `/api/address`, and `/api/state`.
- Build a browser viewer. Done with Vite and PixiJS.
- Render only visible tile windows. Done for the prototype; chunk caching/subscriptions are still future work.
- Add minimap navigation and current address display. Done for the prototype.

## Phase 2: First Creature

- Add creature position and simple movement. Done with 500 wander-only creatures.
- Add energy, age, and simple genome. Not started.
- Simulate movement across chunks. Not started.
- Add simple food/fruit and eating. Not started.
- Stream creature position to the viewer. Done with WebSocket snapshots.
- Interpolate movement in the browser. Done.

## Phase 3: Many Creatures

- Add spatial partitioning by chunk.
- Add multiple creatures.
- Add local perception and food seeking.
- Add birth, death, and lineage events.
- Start tracking population and trait summaries.

## Phase 4: Evolution

- Add reproduction rules.
- Add inherited genome traits.
- Add mutation.
- Record notable changes in traits over generations.
- Add overlays for population density, lineage, and trait distribution.

## Phase 5: Persistence

- Persist world seed and metadata.
- Persist changed chunks and food state.
- Persist creature snapshots.
- Append lifecycle events.
- Add recovery from the latest snapshot after restart.

## Phase 6: Public Viewer

- Add chunk subscription protocol.
- Add viewer limits and slow-client handling.
- Add public read-only deployment.
- Add a relay/cache layer if traffic grows beyond local bandwidth.

## Phase 7: Scale and Observability

- Add metrics for ticks, active chunks, creatures, network fanout, and persistence lag.
- Add load tests for many viewers.
- Tune chunk size, update rate, and message format.
- Move high-volume updates from JSON to binary encoding if needed.
