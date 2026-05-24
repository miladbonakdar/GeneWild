export type TileAddress = {
  column: number;
  row: number;
};

export type AddressBounds = {
  columns: number;
  rows: number;
};

const PREFIX = 'GW';
const MIN_WIDTH = 6;

export function formatTileAddress(address: TileAddress, bounds?: AddressBounds): string {
  const width = addressWidth(bounds);
  return `${PREFIX}-${pad(address.column, width)}-${pad(address.row, width)}`;
}

export function clampTileAddress(address: TileAddress, bounds: AddressBounds): TileAddress {
  return {
    column: clampInteger(address.column, 0, bounds.columns - 1),
    row: clampInteger(address.row, 0, bounds.rows - 1),
  };
}

function addressWidth(bounds?: AddressBounds): number {
  if (!bounds) {
    return MIN_WIDTH;
  }

  return Math.max(MIN_WIDTH, String(Math.max(bounds.columns - 1, bounds.rows - 1)).length);
}

function pad(value: number, width: number): string {
  return String(Math.max(0, Math.floor(value))).padStart(width, '0');
}

function clampInteger(value: number, min: number, max: number): number {
  return Math.max(min, Math.min(max, Math.floor(value)));
}
