import './worlds.css';

type WorldInfo = {
  id?: string;
  name?: string;
  seed?: number;
  createdAt?: string;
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

type MinimapSnapshot = {
  world: WorldInfo;
  legend: TileLegendEntry[];
  width: number;
  height: number;
  tiles: number[];
};

type WorldSummary = {
  id: string;
  name: string;
  seed: number;
  createdAt: string;
  world: WorldInfo;
  tileCount: number;
  preview: MinimapSnapshot;
};

type WorldsResponse = {
  activeId: string;
  worlds: WorldSummary[];
};

type CreateWorldRequest = {
  name?: string;
  columns: number;
  rows: number;
  tileSize: number;
  seed?: number;
};

const statusElement = requireElement('#status');
const worldCountElement = requireElement('#world-count');
const worldListElement = requireElement('#world-list');
const generateForm = requireElement<HTMLFormElement>('#generate-form');
const generateButton = requireElement<HTMLButtonElement>('#generate-button');
const nameInput = requireElement<HTMLInputElement>('#world-name');
const columnsInput = requireElement<HTMLInputElement>('#world-columns');
const rowsInput = requireElement<HTMLInputElement>('#world-rows');
const tileSizeInput = requireElement<HTMLInputElement>('#world-tile-size');
const seedInput = requireElement<HTMLInputElement>('#world-seed');

let activeID = '';
let isBusy = false;

async function boot() {
  generateForm.addEventListener('submit', (event) => {
    event.preventDefault();
    void generateWorld();
  });

  await loadWorlds();
}

async function loadWorlds() {
  setStatus('loading');

  try {
    const response = await requestJSON<WorldsResponse>('/api/worlds');
    activeID = response.activeId;
    renderWorlds(response.worlds);
    setStatus('ready', 'good');
  } catch (error) {
    renderWorlds([]);
    setStatus(errorMessage(error), 'bad');
  }
}

async function generateWorld() {
  if (isBusy) {
    return;
  }

  const payload: CreateWorldRequest = {
    name: nameInput.value.trim() || undefined,
    columns: numberFromInput(columnsInput, 2000),
    rows: numberFromInput(rowsInput, 2000),
    tileSize: numberFromInput(tileSizeInput, 16),
  };
  const seed = seedInput.value.trim();
  if (seed !== '') {
    payload.seed = Number(seed);
  }

  setBusy(true);
  setStatus('generating');
  try {
    await requestJSON<WorldSummary>('/api/worlds', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    });
    generateForm.reset();
    columnsInput.value = '2000';
    rowsInput.value = '2000';
    tileSizeInput.value = '16';
    await loadWorlds();
  } catch (error) {
    setStatus(errorMessage(error), 'bad');
  } finally {
    setBusy(false);
  }
}

function renderWorlds(worlds: WorldSummary[]) {
  worldListElement.replaceChildren();
  worldCountElement.textContent = `${worlds.length} ${worlds.length === 1 ? 'world' : 'worlds'}`;

  if (worlds.length === 0) {
    const empty = document.createElement('div');
    empty.className = 'empty-state';
    empty.textContent = 'No saved worlds';
    worldListElement.appendChild(empty);
    return;
  }

  for (const world of worlds) {
    worldListElement.appendChild(createWorldCard(world));
  }
}

function createWorldCard(world: WorldSummary): HTMLElement {
  const card = document.createElement('article');
  card.className = 'world-card';

  const previewWrap = document.createElement('div');
  previewWrap.className = 'preview-wrap';
  const canvas = document.createElement('canvas');
  canvas.width = Math.max(1, world.preview.width);
  canvas.height = Math.max(1, world.preview.height);
  canvas.setAttribute('aria-label', `${world.name} terrain preview`);
  previewWrap.appendChild(canvas);
  drawPreview(canvas, world.preview);
  if (world.id === activeID) {
    const activeBadge = document.createElement('div');
    activeBadge.className = 'active-badge';
    activeBadge.textContent = 'Active';
    previewWrap.appendChild(activeBadge);
  }

  const body = document.createElement('div');
  body.className = 'world-card-body';

  const title = document.createElement('h3');
  title.textContent = world.name || world.id;

  const meta = document.createElement('div');
  meta.className = 'world-meta';
  meta.append(
    metaLine(`${world.world.columns} x ${world.world.rows} tiles`),
    metaLine(`${formatNumber(world.tileCount)} total tiles`),
    metaLine(`Seed ${world.seed}`),
    metaLine(formatDate(world.createdAt)),
    metaCode(world.id),
  );

  body.append(title, meta);

  const actions = document.createElement('div');
  actions.className = 'world-actions';

  const loadButton = document.createElement('button');
  loadButton.className = 'secondary-button';
  loadButton.type = 'button';
  loadButton.textContent = world.id === activeID ? 'Loaded' : 'Load';
  if (world.id === activeID) {
    loadButton.dataset.locked = 'true';
  }
  loadButton.disabled = world.id === activeID || isBusy;
  loadButton.addEventListener('click', () => {
    void loadWorld(world.id);
  });

  const deleteButton = document.createElement('button');
  deleteButton.className = 'icon-button danger';
  deleteButton.type = 'button';
  deleteButton.title = 'Remove world';
  deleteButton.setAttribute('aria-label', `Remove ${world.name || world.id}`);
  deleteButton.textContent = 'x';
  if (world.id === activeID) {
    deleteButton.dataset.locked = 'true';
  }
  deleteButton.disabled = world.id === activeID || isBusy;
  deleteButton.addEventListener('click', () => {
    void deleteWorld(world);
  });

  actions.append(loadButton, deleteButton);
  card.append(previewWrap, body, actions);
  return card;
}

async function loadWorld(id: string) {
  if (isBusy) {
    return;
  }

  setBusy(true);
  setStatus('loading world');
  try {
    const response = await requestJSON<{ activeId: string }>(`/api/worlds/${encodeURIComponent(id)}/load`, {
      method: 'POST',
    });
    activeID = response.activeId;
    await loadWorlds();
  } catch (error) {
    setStatus(errorMessage(error), 'bad');
  } finally {
    setBusy(false);
  }
}

async function deleteWorld(world: WorldSummary) {
  if (isBusy || !window.confirm(`Remove ${world.name || world.id}?`)) {
    return;
  }

  setBusy(true);
  setStatus('removing');
  try {
    await requestRaw(`/api/worlds/${encodeURIComponent(world.id)}`, { method: 'DELETE' });
    await loadWorlds();
  } catch (error) {
    setStatus(errorMessage(error), 'bad');
  } finally {
    setBusy(false);
  }
}

function drawPreview(canvas: HTMLCanvasElement, preview: MinimapSnapshot) {
  const context = canvas.getContext('2d');
  if (!context || preview.width <= 0 || preview.height <= 0 || preview.tiles.length === 0) {
    return;
  }

  const colors = new Map(preview.legend.map((entry) => [entry.id, hexToRGB(entry.color)]));
  const imageData = context.createImageData(preview.width, preview.height);
  for (let index = 0; index < preview.tiles.length; index += 1) {
    const color = colors.get(preview.tiles[index]) ?? { r: 23, g: 58, b: 44 };
    const offset = index * 4;
    imageData.data[offset] = color.r;
    imageData.data[offset + 1] = color.g;
    imageData.data[offset + 2] = color.b;
    imageData.data[offset + 3] = 255;
  }
  context.putImageData(imageData, 0, 0);
}

function metaLine(text: string): HTMLSpanElement {
  const span = document.createElement('span');
  span.textContent = text;
  return span;
}

function metaCode(text: string): HTMLElement {
  const code = document.createElement('code');
  code.textContent = text;
  return code;
}

async function requestJSON<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await requestRaw(path, init);
  return (await response.json()) as T;
}

async function requestRaw(path: string, init?: RequestInit): Promise<Response> {
  const response = await fetch(apiURL(path), init);
  if (!response.ok) {
    throw new Error(await responseError(response));
  }
  return response;
}

async function responseError(response: Response): Promise<string> {
  try {
    const body = (await response.json()) as { error?: string };
    return body.error || `request failed: ${response.status}`;
  } catch {
    return `request failed: ${response.status}`;
  }
}

function apiURL(path: string): string {
  return `${normalizedAPIBaseURL()}${path}`;
}

function normalizedAPIBaseURL(): string {
  return (import.meta.env.VITE_API_BASE_URL ?? '').replace(/\/$/, '');
}

function setBusy(value: boolean) {
  isBusy = value;
  generateButton.disabled = value;
  for (const button of worldListElement.querySelectorAll('button')) {
    button.disabled = value || button.dataset.locked === 'true';
  }
}

function setStatus(text: string, tone?: 'good' | 'bad') {
  statusElement.textContent = text;
  if (tone) {
    statusElement.dataset.tone = tone;
  } else {
    delete statusElement.dataset.tone;
  }
}

function numberFromInput(input: HTMLInputElement, fallback: number): number {
  const value = Number(input.value);
  return Number.isFinite(value) && value > 0 ? Math.floor(value) : fallback;
}

function formatNumber(value: number): string {
  return new Intl.NumberFormat().format(value);
}

function formatDate(value: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return value;
  }
  return new Intl.DateTimeFormat(undefined, {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  }).format(date);
}

function hexToRGB(color: string): { r: number; g: number; b: number } {
  const value = Number.parseInt(color.replace('#', ''), 16);
  return {
    r: (value >> 16) & 255,
    g: (value >> 8) & 255,
    b: value & 255,
  };
}

function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}

function requireElement<T extends HTMLElement = HTMLElement>(selector: string): T {
  const element = document.querySelector<T>(selector);
  if (!element) {
    throw new Error(`missing element: ${selector}`);
  }
  return element;
}

boot().catch((error: unknown) => {
  setStatus(errorMessage(error), 'bad');
});
