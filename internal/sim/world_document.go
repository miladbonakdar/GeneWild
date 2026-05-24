package sim

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

const (
	WorldDocumentVersion = 1
	DefaultPreviewSize   = 192
)

type WorldGenerationOptions struct {
	ID            string
	Name          string
	Seed          int64
	CreatedAt     time.Time
	Config        Config
	PreviewWidth  int
	PreviewHeight int
}

type WorldDocument struct {
	Version   int               `json:"version"`
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Seed      int64             `json:"seed"`
	CreatedAt string            `json:"createdAt"`
	World     WorldInfo         `json:"world"`
	Legend    []TileLegendEntry `json:"legend"`
	Preview   MinimapSnapshot   `json:"preview"`
	Tiles     []TileKind        `json:"tiles"`
}

type WorldSummary struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Seed      int64           `json:"seed"`
	CreatedAt string          `json:"createdAt"`
	World     WorldInfo       `json:"world"`
	TileCount int             `json:"tileCount"`
	Preview   MinimapSnapshot `json:"preview"`
}

func GenerateWorldDocument(options WorldGenerationOptions) WorldDocument {
	config := normalizeConfig(options.Config)
	createdAt := options.CreatedAt.UTC()
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}

	seed := options.Seed
	if seed == 0 {
		seed = createdAt.UnixNano()
	}

	name := strings.TrimSpace(options.Name)
	if name == "" {
		name = "Untitled world"
	}

	info := WorldInfo{
		ID:        strings.TrimSpace(options.ID),
		Name:      name,
		Seed:      seed,
		CreatedAt: createdAt.Format(time.RFC3339),
		Columns:   config.Columns,
		Rows:      config.Rows,
		TileSize:  config.TileSize,
	}
	tiles := generateTiles(seed, config.Columns, config.Rows)
	previewWidth := options.PreviewWidth
	if previewWidth <= 0 {
		previewWidth = DefaultPreviewSize
	}
	previewHeight := options.PreviewHeight
	if previewHeight <= 0 {
		previewHeight = DefaultPreviewSize
	}

	return WorldDocument{
		Version:   WorldDocumentVersion,
		ID:        info.ID,
		Name:      name,
		Seed:      seed,
		CreatedAt: info.CreatedAt,
		World:     info,
		Legend:    TileLegend(),
		Preview:   BuildMinimapSnapshot(info, tiles, previewWidth, previewHeight),
		Tiles:     tiles,
	}
}

func (document WorldDocument) Summary() WorldSummary {
	info := documentInfo(document)
	preview := document.Preview
	if (preview.Width == 0 || preview.Height == 0 || len(preview.Tiles) == 0) && len(document.Tiles) == info.Columns*info.Rows {
		preview = BuildMinimapSnapshot(info, document.Tiles, DefaultPreviewSize, DefaultPreviewSize)
	}
	if len(preview.Legend) == 0 {
		preview.Legend = TileLegend()
	}
	if preview.World.Columns == 0 {
		preview.World = info
	}

	return WorldSummary{
		ID:        info.ID,
		Name:      info.Name,
		Seed:      info.Seed,
		CreatedAt: info.CreatedAt,
		World:     info,
		TileCount: len(document.Tiles),
		Preview:   preview,
	}
}

func ValidateWorldDocument(document WorldDocument) error {
	if document.Version != WorldDocumentVersion {
		return fmt.Errorf("unsupported world document version %d", document.Version)
	}

	info := documentInfo(document)
	if strings.TrimSpace(info.ID) == "" {
		return fmt.Errorf("world id is required")
	}
	if info.Columns <= 0 || info.Rows <= 0 {
		return fmt.Errorf("world dimensions must be positive")
	}
	if info.TileSize <= 0 {
		return fmt.Errorf("tile size must be positive")
	}

	expectedTiles := info.Columns * info.Rows
	if len(document.Tiles) != expectedTiles {
		return fmt.Errorf("world has %d tiles, want %d", len(document.Tiles), expectedTiles)
	}

	for index, tile := range document.Tiles {
		if tile < TileGrass || tile > TileMud {
			return fmt.Errorf("tile %d has unknown kind %d", index, tile)
		}
	}

	return nil
}

func (w *World) ResetFromDocument(document WorldDocument, creatureCount int) error {
	if err := ValidateWorldDocument(document); err != nil {
		return err
	}

	info := documentInfo(document)
	tiles := append([]TileKind(nil), document.Tiles...)

	w.mu.Lock()
	defer w.mu.Unlock()

	w.tick = 0
	w.info = info
	w.rng = rand.New(rand.NewSource(info.Seed))
	w.tiles = tiles
	w.creatures = nil
	w.spawnCreatures(creatureCount)

	return nil
}

func documentInfo(document WorldDocument) WorldInfo {
	info := document.World
	if info.ID == "" {
		info.ID = document.ID
	}
	if info.Name == "" {
		info.Name = document.Name
	}
	if info.Seed == 0 {
		info.Seed = document.Seed
	}
	if info.CreatedAt == "" {
		info.CreatedAt = document.CreatedAt
	}
	return info
}
