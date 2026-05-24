package worldstore

import (
	"errors"
	"testing"

	"github.com/miladbonakdar/GeneWild/internal/sim"
)

func TestStoreCreateListLoadDelete(t *testing.T) {
	store := New(t.TempDir())

	created, err := store.Create(sim.WorldGenerationOptions{
		Name:   "Misty Valley",
		Seed:   123,
		Config: sim.Config{Columns: 32, Rows: 24, TileSize: 12},
	})
	if err != nil {
		t.Fatalf("create world: %v", err)
	}
	if created.ID == "" {
		t.Fatal("created world id is empty")
	}
	if created.World.Columns != 32 || created.World.Rows != 24 {
		t.Fatalf("created world size = %dx%d, want 32x24", created.World.Columns, created.World.Rows)
	}
	if created.Preview.Width != sim.DefaultPreviewSize || created.Preview.Height != sim.DefaultPreviewSize {
		t.Fatalf("preview size = %dx%d, want default", created.Preview.Width, created.Preview.Height)
	}

	worlds, err := store.List()
	if err != nil {
		t.Fatalf("list worlds: %v", err)
	}
	if len(worlds) != 1 {
		t.Fatalf("world count = %d, want 1", len(worlds))
	}
	if worlds[0].ID != created.ID {
		t.Fatalf("listed world id = %q, want %q", worlds[0].ID, created.ID)
	}

	document, err := store.Load(created.ID)
	if err != nil {
		t.Fatalf("load world: %v", err)
	}
	if len(document.Tiles) != 32*24 {
		t.Fatalf("loaded tile count = %d, want %d", len(document.Tiles), 32*24)
	}

	if err := store.Delete(created.ID); err != nil {
		t.Fatalf("delete world: %v", err)
	}
	if _, err := store.Load(created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("load deleted world err = %v, want ErrNotFound", err)
	}
}

func TestStoreRejectsInvalidID(t *testing.T) {
	store := New(t.TempDir())
	document := sim.GenerateWorldDocument(sim.WorldGenerationOptions{
		ID:     "../bad",
		Name:   "Bad",
		Seed:   1,
		Config: sim.Config{Columns: 4, Rows: 4, TileSize: 8},
	})

	if err := store.Save(document); !errors.Is(err, ErrInvalidID) {
		t.Fatalf("save invalid id err = %v, want ErrInvalidID", err)
	}
}
