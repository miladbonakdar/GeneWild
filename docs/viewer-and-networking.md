# Viewer and Networking

GeneWild viewers should be able to inspect any part of a huge world without receiving the whole world. The viewer behaves like a realtime map: it loads visible chunks, subscribes to local updates, and renders nearby activity.

## Viewer Responsibilities

The browser viewer should:

- show the current camera area
- request visible terrain chunks over HTTP
- subscribe to visible creature updates over realtime channels
- draw terrain and simple creature sprites
- interpolate creature movement between server messages
- unsubscribe from chunks that leave the viewport

Rendering can be visually simple. Performance and clarity matter more than animation detail.

## Chunk Loading

The client calculates visible chunk coordinates from the camera rectangle.

```text
camera -> visible tile range -> visible chunk range -> HTTP chunk requests
```

Terrain does not need high-frequency streaming. Most terrain can be loaded as chunk snapshots and cached by the browser until it changes.

## Realtime Updates

Realtime updates should be organized by chunk channel.

Example channel shape:

```text
world:0:chunk:120:55
world:0:chunk:120:56
world:0:chunk:121:55
```

When the camera moves, the client updates subscriptions:

- subscribe to newly visible chunks
- keep a small margin around the viewport
- unsubscribe from distant chunks

The server should send latest state, not every intermediate state. Slow clients should receive degraded or dropped updates rather than unbounded queues.

## Message Shape

Initial messages can be JSON for development speed. High-volume updates should move to compact binary messages once the model stabilizes.

Update types:

- terrain chunk snapshot
- food/fruit delta
- creature appeared
- creature moved
- creature disappeared
- birth event
- death event
- trait summary event

For public scale, binary formats such as Protocol Buffers, FlatBuffers, or a custom packed format should be considered.

## 10k Viewer Considerations

Ten thousand viewers is primarily a fanout and bandwidth problem.

Design rules:

- avoid broadcasting global state
- publish per chunk
- cap update rate per viewer
- send compact deltas
- batch small changes
- bound per-client queues
- let clients interpolate at display frame rate
- use a cloud relay/cache when public traffic exceeds local uplink capacity

The Mac mini can remain the simulation authority while a relay handles many public browser connections.

## Failure Modes

The viewer should handle:

- missing chunks
- slow network
- temporarily stale creature positions
- reconnects
- subscription churn during fast panning
- server overload by lowering update frequency or rendering fewer objects

Correctness rule: the server state wins. The browser may smooth and predict visuals, but it should not invent durable simulation outcomes.
