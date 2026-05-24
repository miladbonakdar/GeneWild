# Asset Structure

Project assets are grouped first by how they are used, then by in-game category.

- `tiles/terrain/<type>/` - square terrain tiles and their variations.
- `sprites/creatures/<creature>/` - animated or directional creature sprites.
- `tiles/vegetation/<type>/` - trees, bushes, plants, and other map vegetation.
- `tiles/structures/<type>/` - walls, buildings, fences, and other placed objects.
- `ui/<feature>/` - interface icons, panels, cursors, and HUD assets.

Terrain tile folders keep the source tile as `<type>.png` and quadrant variations as `<type>-01.png` through `<type>-04.png`.
