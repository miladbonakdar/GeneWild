# World Simulation

GeneWild is about emergent behavior from simple rules. The simulation should start small, stay deterministic where possible, and grow in fidelity only after the world model is stable.

## Terrain

Initial terrain types:

- water
- grass
- mud
- sand
- stone barriers
- fruit-bearing grass or fruit objects

Terrain should be generated from a world seed. The current local workflow can persist the full tile map as JSON for inspection and manual world selection; the longer-term shape should store only differences from generated state, such as depleted fruit, regrowth timers, or future terrain mutations.

The current prototype uses a `2000 x 2000` square tile map by default, and saved world generation can choose a different size. Each tile has a terrain kind and maps to a small set of 16x16 terrain variants in the browser. Creatures also occupy tile-sized space; the first prototype keeps them at one tile each.

Tile addresses identify world positions by column and row. The canonical address form is `GW-000000-000000`, for example `GW-001000-001000` for column `1000`, row `1000`.

## Chunks

Each chunk should be independently loadable and simulatable.

Chunk state should include:

- chunk coordinates
- generated terrain seed inputs
- changed terrain or food deltas
- creature IDs currently inside the chunk
- last simulation tick
- activity level

Activity levels:

- active: visible, near creatures, or recently changed
- warm: not visible but still biologically relevant
- dormant: far away and summarized until loaded again

## Creature Model

The first creature can be minimal:

- position
- velocity or movement target
- energy
- age
- genome
- current intent

Early genome traits:

- speed
- vision range
- size
- metabolism
- fertility
- food preference

The first implementation should keep behavior simple enough to observe:

1. sense nearby food and terrain
2. choose a movement target
3. move and spend energy
4. eat when close enough
5. age over time
6. die if energy or age conditions fail

## Reproduction and Mutation

After movement/eating works, reproduction can be added.

Planned reproduction model:

- creatures require enough energy and maturity
- child genome is mixed from parents or cloned in early asexual mode
- mutation applies small random changes to genome traits
- child starts with inherited baseline traits and initial energy cost from parent or parents

Important events should be recorded:

- birth
- death
- parent lineage
- mutation deltas
- notable trait extremes

## Simulation Frequency

The server should not update the entire world at full rate.

Initial model:

- active chunks update every tick
- warm chunks update at a lower interval
- dormant chunks update lazily when reactivated

Dormant updates can use elapsed time and aggregate state rather than replaying every tick. This keeps the world large without pretending every distant tile needs constant full-detail simulation.

## Spatial Queries

Creature perception and collision should use chunk-local spatial lookup.

A creature checking its surroundings should inspect:

- its current chunk
- neighboring chunks that overlap its vision radius
- nearby food and creatures only

This avoids global scans and keeps simulation cost proportional to local density.
