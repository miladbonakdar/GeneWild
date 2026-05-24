package sim

import (
	"testing"
	"time"
)

func TestGenerateWorldDocumentShape(t *testing.T) {
	document := GenerateWorldDocument(WorldGenerationOptions{
		ID:        "test-world",
		Name:      "Test World",
		Seed:      42,
		CreatedAt: time.Date(2026, 5, 24, 12, 0, 0, 0, time.UTC),
		Config:    Config{Columns: 64, Rows: 48, TileSize: 12},
	})

	if document.Version != WorldDocumentVersion {
		t.Fatalf("version = %d, want %d", document.Version, WorldDocumentVersion)
	}
	if document.ID != "test-world" || document.World.ID != "test-world" {
		t.Fatalf("document id = %q world id = %q, want test-world", document.ID, document.World.ID)
	}
	if len(document.Tiles) != 64*48 {
		t.Fatalf("tile count = %d, want %d", len(document.Tiles), 64*48)
	}
	if document.Preview.Width != DefaultPreviewSize || document.Preview.Height != DefaultPreviewSize {
		t.Fatalf("preview size = %dx%d, want %dx%d", document.Preview.Width, document.Preview.Height, DefaultPreviewSize, DefaultPreviewSize)
	}
	if len(document.Preview.Tiles) != DefaultPreviewSize*DefaultPreviewSize {
		t.Fatalf("preview tile count = %d, want %d", len(document.Preview.Tiles), DefaultPreviewSize*DefaultPreviewSize)
	}
	if err := ValidateWorldDocument(document); err != nil {
		t.Fatalf("validate world document: %v", err)
	}
}

func TestWorldCanResetFromDocument(t *testing.T) {
	document := GenerateWorldDocument(WorldGenerationOptions{
		ID:     "loaded-world",
		Name:   "Loaded World",
		Seed:   99,
		Config: Config{Columns: 40, Rows: 30, TileSize: 10},
	})
	world := NewWorld(DefaultSeed, Config{Columns: 12, Rows: 12, TileSize: 8, CreatureCount: 1})

	if err := world.ResetFromDocument(document, 3); err != nil {
		t.Fatalf("reset from document: %v", err)
	}

	snapshot := world.Snapshot()
	if snapshot.Tick != 0 {
		t.Fatalf("tick = %d, want 0", snapshot.Tick)
	}
	if snapshot.World.ID != "loaded-world" {
		t.Fatalf("world id = %q, want loaded-world", snapshot.World.ID)
	}
	if snapshot.World.Columns != 40 || snapshot.World.Rows != 30 || snapshot.World.TileSize != 10 {
		t.Fatalf("world info = %+v, want 40x30 tileSize 10", snapshot.World)
	}
	if len(snapshot.Creatures) != 3 {
		t.Fatalf("creature count = %d, want 3", len(snapshot.Creatures))
	}
}

func TestValidateWorldDocumentRejectsWrongTileCount(t *testing.T) {
	document := GenerateWorldDocument(WorldGenerationOptions{
		ID:     "broken-world",
		Name:   "Broken World",
		Seed:   11,
		Config: Config{Columns: 8, Rows: 8, TileSize: 10},
	})
	document.Tiles = document.Tiles[:len(document.Tiles)-1]

	if err := ValidateWorldDocument(document); err == nil {
		t.Fatal("validate world document succeeded with wrong tile count")
	}
}
