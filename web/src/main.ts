import { Application, Container, Graphics, Sprite, Texture } from 'pixi.js';
import { clampTileAddress, formatTileAddress, type TileAddress } from './address';
import './style.css';

type WorldInfo = {
  columns: number;
  rows: number;
  tileSize: number;
};

type TileLegendEntry = {
  id: number;
  name: string;
  walkable: boolean;
  color: string;
};

type TileWindowSnapshot = {
  world: WorldInfo;
  legend: TileLegendEntry[];
  x: number;
  y: number;
  columns: number;
  rows: number;
  tiles: number[];
};

type MinimapSnapshot = {
  world: WorldInfo;
  legend: TileLegendEntry[];
  width: number;
  height: number;
  tiles: number[];
};

type CreatureSnapshot = {
  id: number;
  x: number;
  y: number;
  sizeTiles: number;
  color: string;
};

type Snapshot = {
  tick: number;
  world: WorldInfo;
  creatures: CreatureSnapshot[];
};

type CreatureView = {
  body: Graphics;
};

type Camera = {
  x: number;
  y: number;
  zoom: number;
};

type TileRange = {
  x: number;
  y: number;
  columns: number;
  rows: number;
};

const MIN_ZOOM = 1;
const MAX_ZOOM = 3;
const DEFAULT_ZOOM = 1.5;
const ZOOM_STEP = 0.25;
const TILE_PREFETCH_PADDING = 12;
const MINIMAP_SIZE = 220;
const TILE_GRASS = 0;
const TILE_WATER = 1;
const TILE_SAND = 2;
const TILE_STONE = 3;
const TILE_MUD = 4;

const TERRAIN_ASSETS = new Map<number, string[]>([
  [
    TILE_GRASS,
    [
      '/assets/tiles/genewild/grass/grass-01.svg',
      '/assets/tiles/genewild/grass/grass-02.svg',
      '/assets/tiles/genewild/grass/grass-03.svg',
      '/assets/tiles/genewild/grass/grass-04.svg',
      '/assets/tiles/genewild/grass/grass-05.svg',
      '/assets/tiles/genewild/grass/grass-06.svg',
      '/assets/tiles/genewild/grass/grass-07.svg',
      '/assets/tiles/genewild/grass/grass-08.svg',
    ],
  ],
  [
    TILE_WATER,
    [
      '/assets/tiles/genewild/water/water-01.svg',
      '/assets/tiles/genewild/water/water-02.svg',
      '/assets/tiles/genewild/water/water-03.svg',
      '/assets/tiles/genewild/water/water-04.svg',
      '/assets/tiles/genewild/water/water-05.svg',
      '/assets/tiles/genewild/water/water-06.svg',
      '/assets/tiles/genewild/water/water-07.svg',
      '/assets/tiles/genewild/water/water-08.svg',
    ],
  ],
  [
    TILE_SAND,
    [
      '/assets/tiles/genewild/sand/sand-01.svg',
      '/assets/tiles/genewild/sand/sand-02.svg',
      '/assets/tiles/genewild/sand/sand-03.svg',
      '/assets/tiles/genewild/sand/sand-04.svg',
      '/assets/tiles/genewild/sand/sand-05.svg',
      '/assets/tiles/genewild/sand/sand-06.svg',
      '/assets/tiles/genewild/sand/sand-07.svg',
      '/assets/tiles/genewild/sand/sand-08.svg',
    ],
  ],
  [
    TILE_STONE,
    [
      '/assets/tiles/genewild/stone/stone-01.svg',
      '/assets/tiles/genewild/stone/stone-02.svg',
      '/assets/tiles/genewild/stone/stone-03.svg',
      '/assets/tiles/genewild/stone/stone-04.svg',
      '/assets/tiles/genewild/stone/stone-05.svg',
      '/assets/tiles/genewild/stone/stone-06.svg',
      '/assets/tiles/genewild/stone/stone-07.svg',
      '/assets/tiles/genewild/stone/stone-08.svg',
    ],
  ],
  [
    TILE_MUD,
    [
      '/assets/tiles/genewild/mud/mud-01.svg',
      '/assets/tiles/genewild/mud/mud-02.svg',
      '/assets/tiles/genewild/mud/mud-03.svg',
      '/assets/tiles/genewild/mud/mud-04.svg',
      '/assets/tiles/genewild/mud/mud-05.svg',
      '/assets/tiles/genewild/mud/mud-06.svg',
      '/assets/tiles/genewild/mud/mud-07.svg',
      '/assets/tiles/genewild/mud/mud-08.svg',
    ],
  ],
]);

const BUSH_ASSETS = [
  '/assets/tiles/genewild/bushes/bush-01.svg',
  '/assets/tiles/genewild/bushes/bush-02.svg',
  '/assets/tiles/genewild/bushes/bush-03.svg',
];

const tickElement = requireElement('#tick');
const worldElement = requireElement('#world');
const creatureElement = requireElement('#creatures');
const connectionElement = requireElement('#connection');
const zoomOutButton = requireElement<HTMLButtonElement>('#zoom-out');
const zoomInButton = requireElement<HTMLButtonElement>('#zoom-in');
const zoomLevelElement = requireElement('#zoom-level');
const currentAddressElement = requireElement('#current-address');
const minimapCanvas = requireElement<HTMLCanvasElement>('#minimap');

const app = new Application();
const worldLayer = new Container();
const tileLayer = new Container();
const gridLayer = new Container();
const creatureLayer = new Container();
const creatureViews = new Map<number, CreatureView>();
const terrainImages = new Map<number, HTMLImageElement[]>();
let bushImages: HTMLImageElement[] = [];

let tileWindowSnapshot: TileWindowSnapshot | null = null;
let tileWindowTexture: Texture | null = null;
let minimapSnapshot: MinimapSnapshot | null = null;
let minimapTerrainCanvas: HTMLCanvasElement | null = null;
let latestSnapshot: Snapshot | null = null;
let tileRequestKey = '';
let inFlightTileRequestKey = '';
let camera: Camera = {
  x: 0,
  y: 0,
  zoom: DEFAULT_ZOOM,
};
let viewportWidth = 1;
let viewportHeight = 1;
let dragStart:
  | {
      pointerId: number;
      clientX: number;
      clientY: number;
      cameraX: number;
      cameraY: number;
    }
  | null = null;
let minimapDragPointerId: number | null = null;

async function boot() {
  await app.init({
    resizeTo: window,
    antialias: true,
    backgroundColor: 0x071015,
  });

  document.querySelector('#app')?.appendChild(app.canvas);
  app.stage.addChild(worldLayer);
  worldLayer.addChild(tileLayer, gridLayer, creatureLayer);
  viewportWidth = app.screen.width;
  viewportHeight = app.screen.height;

  await Promise.all([loadTerrainTextures(), loadInitialState()]);
  centerCamera();
  await Promise.all([ensureVisibleTiles(), loadMinimap()]);
  connectWebSocket();
  bindCameraControls();
  bindNavigationControls();

  window.addEventListener('resize', preserveCameraCenterOnResize);
}

async function loadInitialState() {
  const response = await fetch(apiURL('/api/state'));
  if (!response.ok) {
    throw new Error(`state request failed: ${response.status}`);
  }
  applySnapshot((await response.json()) as Snapshot);
}

async function loadTerrainTextures() {
  try {
    await Promise.all(
      [...TERRAIN_ASSETS.entries()].map(async ([tileKind, paths]) => {
        terrainImages.set(tileKind, await loadImageList(paths));
      }),
    );
    bushImages = await loadImageList(BUSH_ASSETS);
  } catch (error) {
    terrainImages.clear();
    bushImages = [];
    console.error(error);
  }
}

async function loadImageList(paths: string[]): Promise<HTMLImageElement[]> {
  return Promise.all(paths.map(loadImage));
}

async function loadImage(path: string): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const image = new Image();
    image.addEventListener('load', () => resolve(image), { once: true });
    image.addEventListener('error', () => reject(new Error(`failed to load ${path}`)), { once: true });
    image.src = path;
  });
}

async function loadVisibleTiles(range: TileRange) {
  const params = new URLSearchParams({
    x: String(range.x),
    y: String(range.y),
    columns: String(range.columns),
    rows: String(range.rows),
  });

  const response = await fetch(apiURL(`/api/tiles?${params.toString()}`));
  if (!response.ok) {
    throw new Error(`tiles request failed: ${response.status}`);
  }

  return (await response.json()) as TileWindowSnapshot;
}

async function loadMinimap() {
  const params = new URLSearchParams({
    width: String(MINIMAP_SIZE),
    height: String(MINIMAP_SIZE),
  });

  const response = await fetch(apiURL(`/api/minimap?${params.toString()}`));
  if (!response.ok) {
    throw new Error(`minimap request failed: ${response.status}`);
  }

  minimapSnapshot = (await response.json()) as MinimapSnapshot;
  minimapTerrainCanvas = buildMinimapTerrain(minimapSnapshot);
  drawMinimap();
}

function connectWebSocket() {
  setConnection('connecting');

  const socket = new WebSocket(getWebSocketURL());

  socket.addEventListener('open', () => setConnection('live'));

  socket.addEventListener('message', (event) => {
    applySnapshot(JSON.parse(event.data) as Snapshot);
  });

  socket.addEventListener('close', () => {
    setConnection('offline');
    window.setTimeout(connectWebSocket, 1000);
  });

  socket.addEventListener('error', () => {
    setConnection('offline');
    socket.close();
  });
}

function getWebSocketURL(): string {
  const configuredURL = import.meta.env.VITE_WS_URL;
  if (configuredURL) {
    return configuredURL;
  }

  const apiBaseURL = normalizedAPIBaseURL();
  if (apiBaseURL) {
    const url = new URL(apiBaseURL);
    url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:';
    url.pathname = '/ws';
    url.search = '';
    url.hash = '';
    return url.toString();
  }

  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  return `${protocol}//${window.location.host}/ws`;
}

function apiURL(path: string): string {
  return `${normalizedAPIBaseURL()}${path}`;
}

function normalizedAPIBaseURL(): string {
  return (import.meta.env.VITE_API_BASE_URL ?? '').replace(/\/$/, '');
}

function applySnapshot(snapshot: Snapshot) {
  const worldChanged =
    latestSnapshot !== null &&
    (latestSnapshot.world.columns !== snapshot.world.columns ||
      latestSnapshot.world.rows !== snapshot.world.rows ||
      latestSnapshot.world.tileSize !== snapshot.world.tileSize);

  latestSnapshot = snapshot;
  tickElement.textContent = `tick ${snapshot.tick}`;
  worldElement.textContent = `${snapshot.world.columns} x ${snapshot.world.rows} tiles`;
  creatureElement.textContent = `${snapshot.creatures.length} creatures`;

  if (worldChanged) {
    tileWindowSnapshot = null;
    minimapSnapshot = null;
    minimapTerrainCanvas = null;
    tileRequestKey = '';
    applyCameraChange();
    void loadMinimap();
  }

  const seen = new Set<number>();
  for (const creature of snapshot.creatures) {
    seen.add(creature.id);
    let view = creatureViews.get(creature.id);
    if (!view) {
      view = createCreatureView(creature);
      creatureViews.set(creature.id, view);
      creatureLayer.addChild(view.body);
    }

    setCreatureViewPosition(view, creature);
  }

  for (const [id, view] of creatureViews) {
    if (!seen.has(id)) {
      view.body.destroy();
      creatureViews.delete(id);
    }
  }
}

async function ensureVisibleTiles() {
  const visibleRange = visibleTileRange(0);
  const requestRange = visibleTileRange(TILE_PREFETCH_PADDING);
  if (!visibleRange || !requestRange) {
    return;
  }

  if (tileWindowSnapshot && tileWindowCovers(tileWindowSnapshot, visibleRange)) {
    return;
  }

  const requestKey = tileRangeKey(requestRange);
  if (requestKey === tileRequestKey || requestKey === inFlightTileRequestKey) {
    return;
  }

  inFlightTileRequestKey = requestKey;
  let nextTileWindow: TileWindowSnapshot;
  try {
    nextTileWindow = await loadVisibleTiles(requestRange);
    if (inFlightTileRequestKey !== requestKey) {
      return;
    }
  } catch (error) {
    inFlightTileRequestKey = '';
    console.error(error);
    return;
  }

  tileWindowSnapshot = nextTileWindow;
  tileRequestKey = requestKey;
  inFlightTileRequestKey = '';
  drawWorld(nextTileWindow);
}

function visibleTileRange(padding: number): TileRange | null {
  const world = latestSnapshot?.world;
  if (!world) {
    return null;
  }

  const visibleWidth = app.screen.width / camera.zoom;
  const visibleHeight = app.screen.height / camera.zoom;
  const startColumn = Math.floor(camera.x / world.tileSize) - padding;
  const startRow = Math.floor(camera.y / world.tileSize) - padding;
  const endColumn = Math.ceil((camera.x + visibleWidth) / world.tileSize) + padding;
  const endRow = Math.ceil((camera.y + visibleHeight) / world.tileSize) + padding;
  const x = clamp(startColumn, 0, world.columns - 1);
  const y = clamp(startRow, 0, world.rows - 1);
  const columns = clamp(endColumn, x + 1, world.columns) - x;
  const rows = clamp(endRow, y + 1, world.rows) - y;

  return { x, y, columns, rows };
}

function tileWindowCovers(tileWindow: TileWindowSnapshot, range: TileRange): boolean {
  return (
    tileWindow.x <= range.x &&
    tileWindow.y <= range.y &&
    tileWindow.x + tileWindow.columns >= range.x + range.columns &&
    tileWindow.y + tileWindow.rows >= range.y + range.rows
  );
}

function tileRangeKey(range: TileRange): string {
  return `${range.x}:${range.y}:${range.columns}:${range.rows}`;
}

function drawWorld(tileMap: TileWindowSnapshot) {
  clearContainer(tileLayer);
  clearContainer(gridLayer);

  const { world } = tileMap;
  const tileSize = world.tileSize;
  const worldWidth = world.columns * tileSize;
  const worldHeight = world.rows * tileSize;

  if (terrainImages.size > 0) {
    drawTexturedTerrain(tileMap);
  } else {
    drawSolidTerrain(tileMap);
  }

  const border = new Graphics()
    .rect(0, 0, worldWidth, worldHeight)
    .stroke({ color: 0xe7f6e7, width: 4, alpha: 0.9 });

  gridLayer.addChild(border);
}

function drawTexturedTerrain(tileMap: TileWindowSnapshot) {
  const tileSize = tileMap.world.tileSize;
  const terrainCanvas = document.createElement('canvas');
  terrainCanvas.width = tileMap.columns * tileSize;
  terrainCanvas.height = tileMap.rows * tileSize;

  const context = terrainCanvas.getContext('2d');
  if (!context) {
    drawSolidTerrain(tileMap);
    return;
  }

  context.imageSmoothingEnabled = false;
  for (let index = 0; index < tileMap.tiles.length; index += 1) {
    const localX = index % tileMap.columns;
    const localY = Math.floor(index / tileMap.columns);
    const tileX = tileMap.x + localX;
    const tileY = tileMap.y + localY;
    const image = imageForTile(tileMap.tiles[index], tileX, tileY);
    if (!image) {
      continue;
    }

    context.drawImage(image, localX * tileSize, localY * tileSize, tileSize, tileSize);
  }

  if (tileWindowTexture) {
    tileWindowTexture.destroy(true);
  }
  tileWindowTexture = Texture.from(terrainCanvas);
  tileWindowTexture.source.scaleMode = 'nearest';

  const terrain = new Sprite(tileWindowTexture);
  terrain.x = tileMap.x * tileSize;
  terrain.y = tileMap.y * tileSize;
  tileLayer.addChild(terrain);
}

function drawSolidTerrain(tileMap: TileWindowSnapshot) {
  const colors = new Map(tileMap.legend.map((entry) => [entry.id, entry.color]));
  const tileSize = tileMap.world.tileSize;
  const windowX = tileMap.x * tileSize;
  const windowY = tileMap.y * tileSize;
  const windowWidth = tileMap.columns * tileSize;
  const windowHeight = tileMap.rows * tileSize;
  const base = new Graphics()
    .rect(windowX, windowY, windowWidth, windowHeight)
    .fill(toPixiColor(colors.get(TILE_GRASS) ?? '#173a2c'));

  tileLayer.addChild(base);

  for (const entry of tileMap.legend) {
    if (entry.id === TILE_GRASS) {
      continue;
    }

    const color = toPixiColor(entry.color);
    const terrain = new Graphics();
    for (let index = 0; index < tileMap.tiles.length; index += 1) {
      if (tileMap.tiles[index] !== entry.id) {
        continue;
      }

      const localX = index % tileMap.columns;
      const localY = Math.floor(index / tileMap.columns);
      terrain.rect((tileMap.x + localX) * tileSize, (tileMap.y + localY) * tileSize, tileSize, tileSize);
    }
    terrain.fill(color);
    tileLayer.addChild(terrain);
  }
}

function imageForTile(tileKind: number, tileX: number, tileY: number): HTMLImageElement | null {
  let images = terrainImages.get(tileKind);
  if (tileKind === TILE_GRASS && bushImages.length > 0 && tileHash(tileX, tileY, 41) % 113 === 0) {
    images = bushImages;
  }
  if (!images || images.length === 0) {
    return null;
  }

  return images[tileHash(tileX, tileY, tileKind) % images.length];
}

function buildMinimapTerrain(snapshot: MinimapSnapshot): HTMLCanvasElement {
  const terrain = document.createElement('canvas');
  terrain.width = snapshot.width;
  terrain.height = snapshot.height;

  const context = terrain.getContext('2d');
  if (!context) {
    throw new Error('could not create minimap context');
  }

  const colors = new Map(snapshot.legend.map((entry) => [entry.id, hexToRGB(entry.color)]));
  const imageData = context.createImageData(snapshot.width, snapshot.height);
  for (let index = 0; index < snapshot.tiles.length; index += 1) {
    const color = colors.get(snapshot.tiles[index]) ?? { r: 23, g: 58, b: 44 };
    const offset = index * 4;
    imageData.data[offset] = color.r;
    imageData.data[offset + 1] = color.g;
    imageData.data[offset + 2] = color.b;
    imageData.data[offset + 3] = 255;
  }

  context.putImageData(imageData, 0, 0);
  return terrain;
}

function drawMinimap() {
  const snapshot = minimapSnapshot;
  const terrain = minimapTerrainCanvas;
  const world = latestSnapshot?.world ?? snapshot?.world;
  if (!snapshot || !terrain || !world) {
    return;
  }

  const rect = minimapCanvas.getBoundingClientRect();
  if (rect.width <= 0 || rect.height <= 0) {
    return;
  }

  const pixelRatio = Math.max(1, window.devicePixelRatio || 1);
  const canvasWidth = Math.round(rect.width * pixelRatio);
  const canvasHeight = Math.round(rect.height * pixelRatio);
  if (minimapCanvas.width !== canvasWidth || minimapCanvas.height !== canvasHeight) {
    minimapCanvas.width = canvasWidth;
    minimapCanvas.height = canvasHeight;
  }

  const context = minimapCanvas.getContext('2d');
  if (!context) {
    return;
  }

  context.clearRect(0, 0, canvasWidth, canvasHeight);
  context.imageSmoothingEnabled = false;
  context.drawImage(terrain, 0, 0, canvasWidth, canvasHeight);

  const worldWidth = world.columns * world.tileSize;
  const worldHeight = world.rows * world.tileSize;
  const visibleWidth = app.screen.width / camera.zoom;
  const visibleHeight = app.screen.height / camera.zoom;
  const markerWidth = Math.max(8 * pixelRatio, (visibleWidth / worldWidth) * canvasWidth);
  const markerHeight = Math.max(8 * pixelRatio, (visibleHeight / worldHeight) * canvasHeight);
  const markerX = clamp((camera.x / worldWidth) * canvasWidth, 0, canvasWidth - markerWidth);
  const markerY = clamp((camera.y / worldHeight) * canvasHeight, 0, canvasHeight - markerHeight);

  context.fillStyle = 'rgba(247, 251, 255, 0.14)';
  context.fillRect(markerX, markerY, markerWidth, markerHeight);
  context.lineWidth = Math.max(2, pixelRatio);
  context.strokeStyle = '#f7fbff';
  context.strokeRect(markerX, markerY, markerWidth, markerHeight);
}

function createCreatureView(creature: CreatureSnapshot): CreatureView {
  const tileSize = latestSnapshot?.world.tileSize ?? tileWindowSnapshot?.world.tileSize ?? 16;
  const size = Math.max(1, creature.sizeTiles) * tileSize;
  const half = size / 2;
  const eyeSize = Math.max(2, size * 0.14);

  const body = new Graphics()
    .rect(-half, -half, size, size)
    .fill(creature.color)
    .circle(-size * 0.18, -size * 0.16, eyeSize)
    .fill(0x071015)
    .circle(size * 0.18, -size * 0.16, eyeSize)
    .fill(0x071015);

  body.x = creature.x * tileSize;
  body.y = creature.y * tileSize;

  return { body };
}

function setCreatureViewPosition(view: CreatureView, creature: CreatureSnapshot) {
  const tileSize = latestSnapshot?.world.tileSize ?? tileWindowSnapshot?.world.tileSize ?? 16;
  view.body.x = Math.round(creature.x * tileSize);
  view.body.y = Math.round(creature.y * tileSize);
}

function bindCameraControls() {
  zoomOutButton.addEventListener('click', () => zoomBy(-ZOOM_STEP));
  zoomInButton.addEventListener('click', () => zoomBy(ZOOM_STEP));

  app.canvas.addEventListener('pointerdown', (event) => {
    dragStart = {
      pointerId: event.pointerId,
      clientX: event.clientX,
      clientY: event.clientY,
      cameraX: camera.x,
      cameraY: camera.y,
    };
    app.canvas.setPointerCapture(event.pointerId);
  });

  app.canvas.addEventListener('pointermove', (event) => {
    if (!dragStart || dragStart.pointerId !== event.pointerId) {
      return;
    }

    const deltaX = (event.clientX - dragStart.clientX) / camera.zoom;
    const deltaY = (event.clientY - dragStart.clientY) / camera.zoom;
    camera.x = dragStart.cameraX - deltaX;
    camera.y = dragStart.cameraY - deltaY;
    applyCameraChange();
  });

  for (const eventName of ['pointerup', 'pointercancel', 'lostpointercapture']) {
    app.canvas.addEventListener(eventName, () => {
      dragStart = null;
    });
  }

  app.canvas.addEventListener(
    'wheel',
    (event) => {
      event.preventDefault();
      const direction = event.deltaY > 0 ? -1 : 1;
      zoomBy(direction * ZOOM_STEP, event.clientX, event.clientY);
    },
    { passive: false },
  );
}

function bindNavigationControls() {
  minimapCanvas.addEventListener('pointerdown', (event) => {
    minimapDragPointerId = event.pointerId;
    minimapCanvas.setPointerCapture(event.pointerId);
    jumpToMinimapPosition(event);
  });

  minimapCanvas.addEventListener('pointermove', (event) => {
    if (minimapDragPointerId !== event.pointerId) {
      return;
    }
    jumpToMinimapPosition(event);
  });

  for (const eventName of ['pointerup', 'pointercancel', 'lostpointercapture']) {
    minimapCanvas.addEventListener(eventName, () => {
      minimapDragPointerId = null;
    });
  }
}

function zoomBy(delta: number, screenX = app.screen.width / 2, screenY = app.screen.height / 2) {
  setZoom(camera.zoom + delta, screenX, screenY);
}

function setZoom(nextZoom: number, screenX = app.screen.width / 2, screenY = app.screen.height / 2) {
  const previousZoom = camera.zoom;
  const zoom = clamp(nextZoom, MIN_ZOOM, MAX_ZOOM);
  if (zoom === previousZoom) {
    return;
  }

  const worldX = camera.x + screenX / previousZoom;
  const worldY = camera.y + screenY / previousZoom;
  camera.zoom = zoom;
  camera.x = worldX - screenX / zoom;
  camera.y = worldY - screenY / zoom;
  applyCameraChange();
}

function centerCamera() {
  const dimensions = worldPixelDimensions();
  if (!dimensions) {
    return;
  }

  camera.x = (dimensions.width - app.screen.width / camera.zoom) / 2;
  camera.y = (dimensions.height - app.screen.height / camera.zoom) / 2;
  applyCameraChange();
}

function preserveCameraCenterOnResize() {
  const centerX = camera.x + viewportWidth / camera.zoom / 2;
  const centerY = camera.y + viewportHeight / camera.zoom / 2;
  viewportWidth = app.screen.width;
  viewportHeight = app.screen.height;
  camera.x = centerX - viewportWidth / camera.zoom / 2;
  camera.y = centerY - viewportHeight / camera.zoom / 2;
  applyCameraChange();
}

function centerCameraOnAddress(address: TileAddress) {
  const world = latestSnapshot?.world;
  if (!world) {
    return;
  }

  const clampedAddress = clampTileAddress(address, world);
  const visibleWidth = app.screen.width / camera.zoom;
  const visibleHeight = app.screen.height / camera.zoom;
  camera.x = (clampedAddress.column + 0.5) * world.tileSize - visibleWidth / 2;
  camera.y = (clampedAddress.row + 0.5) * world.tileSize - visibleHeight / 2;
  applyCameraChange();
}

function jumpToMinimapPosition(event: PointerEvent) {
  const world = latestSnapshot?.world;
  if (!world) {
    return;
  }

  const rect = minimapCanvas.getBoundingClientRect();
  if (rect.width <= 0 || rect.height <= 0) {
    return;
  }

  const column = Math.floor((clamp(event.clientX - rect.left, 0, rect.width) / rect.width) * world.columns);
  const row = Math.floor((clamp(event.clientY - rect.top, 0, rect.height) / rect.height) * world.rows);
  centerCameraOnAddress({ column, row });
}

function applyCameraChange() {
  clampCamera();
  updateCameraTransform();
  updateNavigationState();
  drawMinimap();
  void ensureVisibleTiles();
}

function clampCamera() {
  const dimensions = worldPixelDimensions();
  if (!dimensions) {
    return;
  }

  const visibleWidth = app.screen.width / camera.zoom;
  const visibleHeight = app.screen.height / camera.zoom;
  camera.x = clamp(camera.x, 0, Math.max(0, dimensions.width - visibleWidth));
  camera.y = clamp(camera.y, 0, Math.max(0, dimensions.height - visibleHeight));
}

function updateCameraTransform() {
  clampCamera();
  worldLayer.scale.set(camera.zoom);
  worldLayer.x = -camera.x * camera.zoom;
  worldLayer.y = -camera.y * camera.zoom;
  zoomLevelElement.textContent = `${Math.round(camera.zoom * 100)}%`;
  zoomOutButton.disabled = camera.zoom <= MIN_ZOOM;
  zoomInButton.disabled = camera.zoom >= MAX_ZOOM;
}

function updateNavigationState() {
  const world = latestSnapshot?.world;
  const address = currentCameraAddress();
  if (!world || !address) {
    return;
  }

  const formattedAddress = formatTileAddress(address, world);
  currentAddressElement.textContent = formattedAddress;
}

function currentCameraAddress(): TileAddress | null {
  const world = latestSnapshot?.world;
  if (!world) {
    return null;
  }

  const visibleWidth = app.screen.width / camera.zoom;
  const visibleHeight = app.screen.height / camera.zoom;
  return clampTileAddress(
    {
      column: Math.floor((camera.x + visibleWidth / 2) / world.tileSize),
      row: Math.floor((camera.y + visibleHeight / 2) / world.tileSize),
    },
    world,
  );
}

function worldPixelDimensions(): { width: number; height: number } | null {
  const world = latestSnapshot?.world ?? tileWindowSnapshot?.world;
  if (!world) {
    return null;
  }

  return {
    width: world.columns * world.tileSize,
    height: world.rows * world.tileSize,
  };
}

function toPixiColor(color: string): number {
  return Number.parseInt(color.replace('#', ''), 16);
}

function hexToRGB(color: string): { r: number; g: number; b: number } {
  const value = toPixiColor(color);
  return {
    r: (value >> 16) & 255,
    g: (value >> 8) & 255,
    b: value & 255,
  };
}

function setConnection(state: 'connecting' | 'live' | 'offline') {
  connectionElement.dataset.state = state;
  connectionElement.textContent = state;
}

function clearContainer(container: Container) {
  const children = container.removeChildren();
  for (const child of children) {
    child.destroy();
  }
}

function tileHash(x: number, y: number, salt: number): number {
  let value = Math.imul(x, 374761393) ^ Math.imul(y, 668265263) ^ Math.imul(salt + 1, 2246822519);
  value = Math.imul(value ^ (value >>> 13), 1274126177);
  return (value ^ (value >>> 16)) >>> 0;
}

function clamp(value: number, min: number, max: number): number {
  return Math.max(min, Math.min(max, value));
}

function requireElement<T extends HTMLElement = HTMLElement>(selector: string): T {
  const element = document.querySelector<T>(selector);
  if (!element) {
    throw new Error(`missing element: ${selector}`);
  }
  return element;
}

boot().catch((error: unknown) => {
  setConnection('offline');
  console.error(error);
});
