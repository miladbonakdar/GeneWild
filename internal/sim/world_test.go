package sim

import (
	"testing"
	"time"
)

func TestNewWorldSnapshotShape(t *testing.T) {
	world := NewWorld(DefaultSeed, DefaultConfig())
	snapshot := world.Snapshot()

	if snapshot.World.Columns != DefaultTileColumns || snapshot.World.Rows != DefaultTileRows {
		t.Fatalf("world size = %dx%d, want %dx%d", snapshot.World.Columns, snapshot.World.Rows, DefaultTileColumns, DefaultTileRows)
	}

	if snapshot.World.TileSize != DefaultTileSize {
		t.Fatalf("tile size = %d, want %d", snapshot.World.TileSize, DefaultTileSize)
	}

	if len(snapshot.Creatures) != DefaultCreatureCount {
		t.Fatalf("creature count = %d, want %d", len(snapshot.Creatures), DefaultCreatureCount)
	}

	for i, creature := range snapshot.Creatures {
		wantID := i + 1
		if creature.ID != wantID {
			t.Fatalf("creature[%d].ID = %d, want %d", i, creature.ID, wantID)
		}
		if creature.Color == "" {
			t.Fatalf("creature[%d] has empty color", i)
		}
		if creature.SizeTiles < 1 {
			t.Fatalf("creature[%d].SizeTiles = %f, want at least 1", i, creature.SizeTiles)
		}
	}
}

func TestTileMapShape(t *testing.T) {
	world := NewWorld(DefaultSeed, Config{Columns: 32, Rows: 24, TileSize: 12, CreatureCount: 4})
	tileMap := world.TileWindowSnapshot(3, 4, 8, 6)

	if tileMap.World.Columns != 32 || tileMap.World.Rows != 24 || tileMap.World.TileSize != 12 {
		t.Fatalf("tile world = %+v, want 32x24 tileSize 12", tileMap.World)
	}

	if tileMap.X != 3 || tileMap.Y != 4 || tileMap.Columns != 8 || tileMap.Rows != 6 {
		t.Fatalf("tile window = %d,%d %dx%d, want 3,4 8x6", tileMap.X, tileMap.Y, tileMap.Columns, tileMap.Rows)
	}

	if len(tileMap.Tiles) != 8*6 {
		t.Fatalf("tile count = %d, want %d", len(tileMap.Tiles), 8*6)
	}

	if len(tileMap.Legend) != 5 {
		t.Fatalf("legend count = %d, want 5", len(tileMap.Legend))
	}
}

func TestTileWindowClampsToWorld(t *testing.T) {
	world := NewWorld(DefaultSeed, Config{Columns: 32, Rows: 24, TileSize: 12, CreatureCount: 4})
	tileMap := world.TileWindowSnapshot(30, 22, 20, 20)

	if tileMap.X != 30 || tileMap.Y != 22 || tileMap.Columns != 2 || tileMap.Rows != 2 {
		t.Fatalf("tile window = %d,%d %dx%d, want 30,22 2x2", tileMap.X, tileMap.Y, tileMap.Columns, tileMap.Rows)
	}

	if len(tileMap.Tiles) != 4 {
		t.Fatalf("tile count = %d, want 4", len(tileMap.Tiles))
	}
}

func TestTileWindowCapsToMaxSize(t *testing.T) {
	world := NewWorld(DefaultSeed, Config{Columns: 1000, Rows: 1000, TileSize: 12, CreatureCount: 4})
	tileMap := world.TileWindowSnapshot(10, 20, MaxTileWindow*2, MaxTileWindow*2)

	if tileMap.Columns != MaxTileWindow || tileMap.Rows != MaxTileWindow {
		t.Fatalf("tile window = %dx%d, want capped %dx%d", tileMap.Columns, tileMap.Rows, MaxTileWindow, MaxTileWindow)
	}

	if len(tileMap.Tiles) != MaxTileWindow*MaxTileWindow {
		t.Fatalf("tile count = %d, want %d", len(tileMap.Tiles), MaxTileWindow*MaxTileWindow)
	}
}

func TestMinimapShape(t *testing.T) {
	world := NewWorld(DefaultSeed, Config{Columns: 128, Rows: 96, TileSize: 12, CreatureCount: 4})
	minimap := world.MinimapSnapshot(32, 24)

	if minimap.World.Columns != 128 || minimap.World.Rows != 96 || minimap.World.TileSize != 12 {
		t.Fatalf("minimap world = %+v, want 128x96 tileSize 12", minimap.World)
	}

	if minimap.Width != 32 || minimap.Height != 24 {
		t.Fatalf("minimap size = %dx%d, want 32x24", minimap.Width, minimap.Height)
	}

	if len(minimap.Tiles) != 32*24 {
		t.Fatalf("minimap tile count = %d, want %d", len(minimap.Tiles), 32*24)
	}

	if len(minimap.Legend) != 5 {
		t.Fatalf("legend count = %d, want 5", len(minimap.Legend))
	}
}

func TestGeneratedWorldIncludesMud(t *testing.T) {
	world := NewWorld(DefaultSeed, Config{Columns: 256, Rows: 256, TileSize: 12, CreatureCount: 4})
	tileMap := world.TileWindowSnapshot(0, 0, 256, 256)

	foundMud := false
	for _, tile := range tileMap.Tiles {
		if tile == TileMud {
			foundMud = true
			break
		}
	}

	if !foundMud {
		t.Fatal("generated world did not include mud")
	}
}

func TestMinimapCapsToMaxSize(t *testing.T) {
	world := NewWorld(DefaultSeed, Config{Columns: 1000, Rows: 1000, TileSize: 12, CreatureCount: 4})
	minimap := world.MinimapSnapshot(MaxMinimapSize*2, MaxMinimapSize*2)

	if minimap.Width != MaxMinimapSize || minimap.Height != MaxMinimapSize {
		t.Fatalf("minimap size = %dx%d, want capped %dx%d", minimap.Width, minimap.Height, MaxMinimapSize, MaxMinimapSize)
	}

	if len(minimap.Tiles) != MaxMinimapSize*MaxMinimapSize {
		t.Fatalf("minimap tile count = %d, want %d", len(minimap.Tiles), MaxMinimapSize*MaxMinimapSize)
	}
}

func TestCreaturesStayInsideWorld(t *testing.T) {
	world := NewWorld(DefaultSeed, DefaultConfig())

	for range 300 {
		world.Step(time.Second / 30)
	}

	snapshot := world.Snapshot()
	if snapshot.Tick != 300 {
		t.Fatalf("tick = %d, want 300", snapshot.Tick)
	}

	for _, creature := range snapshot.Creatures {
		margin := creature.SizeTiles / 2
		if creature.X < margin || creature.X > float64(snapshot.World.Columns)-margin {
			t.Fatalf("creature %d x=%f outside world", creature.ID, creature.X)
		}
		if creature.Y < margin || creature.Y > float64(snapshot.World.Rows)-margin {
			t.Fatalf("creature %d y=%f outside world", creature.ID, creature.Y)
		}
	}
}
