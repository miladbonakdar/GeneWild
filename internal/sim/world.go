package sim

import (
	"math"
	"math/rand"
	"sync"
	"time"
)

const (
	DefaultTileColumns   = 2000
	DefaultTileRows      = 2000
	DefaultTileSize      = 16
	DefaultCreatureCount = 500
	DefaultSeed          = 20260524
	DefaultTileWindow    = 128
	MaxTileWindow        = 512
	DefaultMinimapSize   = 200
	MaxMinimapSize       = 384
)

type TileKind int

const (
	TileGrass TileKind = iota
	TileWater
	TileSand
	TileStone
	TileMud
)

type Config struct {
	Columns       int
	Rows          int
	TileSize      int
	CreatureCount int
}

type WorldInfo struct {
	ID        string `json:"id,omitempty"`
	Name      string `json:"name,omitempty"`
	Seed      int64  `json:"seed,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
	Columns   int    `json:"columns"`
	Rows      int    `json:"rows"`
	TileSize  int    `json:"tileSize"`
}

type TileLegendEntry struct {
	ID       TileKind `json:"id"`
	Name     string   `json:"name"`
	Walkable bool     `json:"walkable"`
	Color    string   `json:"color"`
}

type TileMapSnapshot struct {
	World   WorldInfo         `json:"world"`
	Legend  []TileLegendEntry `json:"legend"`
	X       int               `json:"x"`
	Y       int               `json:"y"`
	Columns int               `json:"columns"`
	Rows    int               `json:"rows"`
	Tiles   []TileKind        `json:"tiles"`
}

type MinimapSnapshot struct {
	World  WorldInfo         `json:"world"`
	Legend []TileLegendEntry `json:"legend"`
	Width  int               `json:"width"`
	Height int               `json:"height"`
	Tiles  []TileKind        `json:"tiles"`
}

type CreatureSnapshot struct {
	ID        int     `json:"id"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	SizeTiles float64 `json:"sizeTiles"`
	Color     string  `json:"color"`
}

type Snapshot struct {
	Tick      uint64             `json:"tick"`
	World     WorldInfo          `json:"world"`
	Creatures []CreatureSnapshot `json:"creatures"`
}

type WorldStats struct {
	Tick          uint64    `json:"tick"`
	World         WorldInfo `json:"world"`
	TileCount     int       `json:"tileCount"`
	CreatureCount int       `json:"creatureCount"`
}

type creature struct {
	id        int
	x         float64
	y         float64
	targetX   float64
	targetY   float64
	sizeTiles float64
	speed     float64
	color     string
}

type World struct {
	mu        sync.RWMutex
	tick      uint64
	info      WorldInfo
	rng       *rand.Rand
	tiles     []TileKind
	creatures []creature
}

func DefaultConfig() Config {
	return Config{
		Columns:       DefaultTileColumns,
		Rows:          DefaultTileRows,
		TileSize:      DefaultTileSize,
		CreatureCount: DefaultCreatureCount,
	}
}

func NewWorld(seed int64, config Config) *World {
	config = normalizeConfig(config)
	w := &World{
		info: WorldInfo{
			ID:       "default",
			Name:     "Default world",
			Seed:     seed,
			Columns:  config.Columns,
			Rows:     config.Rows,
			TileSize: config.TileSize,
		},
		rng: rand.New(rand.NewSource(seed)),
	}

	w.tiles = generateTiles(seed, config.Columns, config.Rows)
	w.spawnCreatures(config.CreatureCount)

	return w
}

func (w *World) Run(ctxDone <-chan struct{}, ticksPerSecond int) {
	if ticksPerSecond <= 0 {
		ticksPerSecond = 30
	}

	dt := time.Second / time.Duration(ticksPerSecond)
	ticker := time.NewTicker(dt)
	defer ticker.Stop()

	for {
		select {
		case <-ctxDone:
			return
		case <-ticker.C:
			w.Step(dt)
		}
	}
}

func (w *World) Step(dt time.Duration) {
	w.mu.Lock()
	defer w.mu.Unlock()

	seconds := dt.Seconds()
	for i := range w.creatures {
		c := &w.creatures[i]
		dx := c.targetX - c.x
		dy := c.targetY - c.y
		distance := math.Hypot(dx, dy)

		if distance < 0.25 {
			c.targetX, c.targetY = w.randomWalkablePoint()
			dx = c.targetX - c.x
			dy = c.targetY - c.y
			distance = math.Hypot(dx, dy)
		}

		if distance > 0 {
			step := math.Min(c.speed*seconds, distance)
			nextX := c.x + dx/distance*step
			nextY := c.y + dy/distance*step

			if w.isPointWalkable(nextX, nextY) {
				c.x = nextX
				c.y = nextY
			} else {
				c.targetX, c.targetY = w.randomWalkablePoint()
			}
		}

		margin := c.sizeTiles / 2
		c.x = clamp(c.x, margin, float64(w.info.Columns)-margin)
		c.y = clamp(c.y, margin, float64(w.info.Rows)-margin)
	}

	w.tick++
}

func (w *World) Snapshot() Snapshot {
	w.mu.RLock()
	defer w.mu.RUnlock()

	creatures := make([]CreatureSnapshot, len(w.creatures))
	for i, c := range w.creatures {
		creatures[i] = CreatureSnapshot{
			ID:        c.id,
			X:         c.x,
			Y:         c.y,
			SizeTiles: c.sizeTiles,
			Color:     c.color,
		}
	}

	return Snapshot{
		Tick:      w.tick,
		World:     w.info,
		Creatures: creatures,
	}
}

func (w *World) Info() WorldInfo {
	w.mu.RLock()
	defer w.mu.RUnlock()

	return w.info
}

func (w *World) Stats() WorldStats {
	w.mu.RLock()
	defer w.mu.RUnlock()

	return WorldStats{
		Tick:          w.tick,
		World:         w.info,
		TileCount:     len(w.tiles),
		CreatureCount: len(w.creatures),
	}
}

func (w *World) TileWindowSnapshot(x int, y int, columns int, rows int) TileMapSnapshot {
	w.mu.RLock()
	defer w.mu.RUnlock()

	x, y, columns, rows = w.normalizeTileWindow(x, y, columns, rows)
	tiles := make([]TileKind, 0, columns*rows)
	for row := 0; row < rows; row++ {
		start := (y+row)*w.info.Columns + x
		tiles = append(tiles, w.tiles[start:start+columns]...)
	}

	return TileMapSnapshot{
		World:   w.info,
		Legend:  TileLegend(),
		X:       x,
		Y:       y,
		Columns: columns,
		Rows:    rows,
		Tiles:   tiles,
	}
}

func (w *World) MinimapSnapshot(width int, height int) MinimapSnapshot {
	w.mu.RLock()
	defer w.mu.RUnlock()

	return BuildMinimapSnapshot(w.info, w.tiles, width, height)
}

func BuildMinimapSnapshot(info WorldInfo, sourceTiles []TileKind, width int, height int) MinimapSnapshot {
	width, height = normalizeMinimapSize(width, height)
	tiles := make([]TileKind, width*height)
	for y := 0; y < height; y++ {
		startY := y * info.Rows / height
		endY := max(startY+1, (y+1)*info.Rows/height)
		endY = min(endY, info.Rows)

		for x := 0; x < width; x++ {
			startX := x * info.Columns / width
			endX := max(startX+1, (x+1)*info.Columns/width)
			endX = min(endX, info.Columns)

			tiles[y*width+x] = summarizeTileRegion(sourceTiles, info.Columns, startX, startY, endX, endY)
		}
	}

	return MinimapSnapshot{
		World:  info,
		Legend: TileLegend(),
		Width:  width,
		Height: height,
		Tiles:  tiles,
	}
}

func TileLegend() []TileLegendEntry {
	return []TileLegendEntry{
		{ID: TileGrass, Name: "grass", Walkable: true, Color: "#173a2c"},
		{ID: TileWater, Name: "water", Walkable: false, Color: "#245ca8"},
		{ID: TileSand, Name: "sand", Walkable: true, Color: "#b9a56a"},
		{ID: TileStone, Name: "stone", Walkable: false, Color: "#6f7782"},
		{ID: TileMud, Name: "mud", Walkable: true, Color: "#6f5b3f"},
	}
}

func normalizeConfig(config Config) Config {
	if config.Columns <= 0 {
		config.Columns = DefaultTileColumns
	}
	if config.Rows <= 0 {
		config.Rows = DefaultTileRows
	}
	if config.TileSize <= 0 {
		config.TileSize = DefaultTileSize
	}
	if config.CreatureCount <= 0 {
		config.CreatureCount = DefaultCreatureCount
	}
	return config
}

func (w *World) spawnCreatures(count int) {
	palette := []string{
		"#ff6b6b",
		"#4ecdc4",
		"#ffe66d",
		"#7bd88f",
		"#a78bfa",
		"#f59e0b",
		"#38bdf8",
		"#f472b6",
		"#c084fc",
		"#84cc16",
	}

	for i := 0; i < count; i++ {
		x, y := w.randomWalkablePoint()
		c := creature{
			id:        i + 1,
			x:         x,
			y:         y,
			sizeTiles: 1,
			speed:     randomBetween(w.rng, 1.6, 3.2),
			color:     palette[i%len(palette)],
		}
		c.targetX, c.targetY = w.randomWalkablePoint()
		w.creatures = append(w.creatures, c)
	}
}

func (w *World) randomWalkablePoint() (float64, float64) {
	for range 10_000 {
		x := w.rng.Intn(w.info.Columns)
		y := w.rng.Intn(w.info.Rows)
		if w.isTileWalkable(x, y) {
			return float64(x) + 0.5, float64(y) + 0.5
		}
	}

	return 0.5, 0.5
}

func (w *World) isPointWalkable(x float64, y float64) bool {
	tileX := int(math.Floor(x))
	tileY := int(math.Floor(y))
	return w.isTileWalkable(tileX, tileY)
}

func (w *World) isTileWalkable(x int, y int) bool {
	if x < 0 || x >= w.info.Columns || y < 0 || y >= w.info.Rows {
		return false
	}

	tile := w.tiles[y*w.info.Columns+x]
	return tile == TileGrass || tile == TileSand || tile == TileMud
}

func (w *World) normalizeTileWindow(x int, y int, columns int, rows int) (int, int, int, int) {
	if columns <= 0 {
		columns = DefaultTileWindow
	}
	if rows <= 0 {
		rows = DefaultTileWindow
	}

	columns = min(columns, MaxTileWindow)
	rows = min(rows, MaxTileWindow)
	x = clampInt(x, 0, w.info.Columns-1)
	y = clampInt(y, 0, w.info.Rows-1)
	columns = min(columns, w.info.Columns-x)
	rows = min(rows, w.info.Rows-y)

	return x, y, columns, rows
}

func normalizeMinimapSize(width int, height int) (int, int) {
	if width <= 0 {
		width = DefaultMinimapSize
	}
	if height <= 0 {
		height = DefaultMinimapSize
	}

	return min(width, MaxMinimapSize), min(height, MaxMinimapSize)
}

func summarizeTileRegion(tiles []TileKind, columns int, startX int, startY int, endX int, endY int) TileKind {
	var counts [5]int

	for y := startY; y < endY; y++ {
		rowStart := y * columns
		for x := startX; x < endX; x++ {
			counts[tiles[rowStart+x]]++
		}
	}

	total := max(1, (endX-startX)*(endY-startY))
	if float64(counts[TileWater])/float64(total) >= 0.35 {
		return TileWater
	}
	if float64(counts[TileMud])/float64(total) >= 0.30 {
		return TileMud
	}
	if float64(counts[TileSand])/float64(total) >= 0.35 {
		return TileSand
	}
	if float64(counts[TileStone])/float64(total) >= 0.15 {
		return TileStone
	}

	best := TileGrass
	for _, tile := range []TileKind{TileGrass, TileWater, TileSand, TileStone, TileMud} {
		if counts[tile] > counts[best] {
			best = tile
		}
	}

	return best
}

func generateTiles(seed int64, columns int, rows int) []TileKind {
	tiles := make([]TileKind, columns*rows)
	for y := 0; y < rows; y++ {
		for x := 0; x < columns; x++ {
			tiles[y*columns+x] = generateTile(seed, columns, rows, x, y)
		}
	}
	return tiles
}

func generateTile(seed int64, columns int, rows int, x int, y int) TileKind {
	nx := float64(x) / float64(max(1, columns-1))
	ny := float64(y) / float64(max(1, rows-1))
	elevation := layeredNoise(seed+17, nx*3.9, ny*3.9)
	moisture := layeredNoise(seed+53, nx*6.4, ny*6.4)
	ridge := math.Abs(layeredNoise(seed+97, nx*8.2, ny*8.2)-0.5) * 2

	if elevation < 0.27 {
		return TileWater
	}

	if elevation < 0.34 || (moisture > 0.74 && elevation < 0.48) {
		return TileMud
	}

	if elevation < 0.40 || (moisture < 0.23 && elevation < 0.68) {
		return TileSand
	}

	if ridge > 0.83 && elevation > 0.52 {
		return TileStone
	}

	return TileGrass
}

func layeredNoise(seed int64, x float64, y float64) float64 {
	return valueNoise(seed, x, y)*0.58 +
		valueNoise(seed+101, x*2.1, y*2.1)*0.28 +
		valueNoise(seed+211, x*4.3, y*4.3)*0.14
}

func valueNoise(seed int64, x float64, y float64) float64 {
	x0 := int(math.Floor(x))
	y0 := int(math.Floor(y))
	x1 := x0 + 1
	y1 := y0 + 1
	sx := smoothstep(x - float64(x0))
	sy := smoothstep(y - float64(y0))

	n0 := lerp(hashFloat(seed, x0, y0), hashFloat(seed, x1, y0), sx)
	n1 := lerp(hashFloat(seed, x0, y1), hashFloat(seed, x1, y1), sx)
	return lerp(n0, n1, sy)
}

func hashFloat(seed int64, x int, y int) float64 {
	value := uint64(seed) ^ uint64(x)*0x9e3779b185ebca87 ^ uint64(y)*0xc2b2ae3d27d4eb4f
	value ^= value >> 33
	value *= 0xff51afd7ed558ccd
	value ^= value >> 33
	value *= 0xc4ceb9fe1a85ec53
	value ^= value >> 33
	return float64(value&0xffffff) / float64(0xffffff)
}

func smoothstep(value float64) float64 {
	return value * value * (3 - 2*value)
}

func lerp(a float64, b float64, amount float64) float64 {
	return a + (b-a)*amount
}

func randomBetween(rng *rand.Rand, min float64, max float64) float64 {
	return min + rng.Float64()*(max-min)
}

func clamp(value float64, min float64, max float64) float64 {
	return math.Max(min, math.Min(max, value))
}

func clampInt(value int, minValue int, maxValue int) int {
	return max(minValue, min(maxValue, value))
}
