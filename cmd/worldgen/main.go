package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/miladbonakdar/GeneWild/internal/envfile"
	"github.com/miladbonakdar/GeneWild/internal/sim"
	"github.com/miladbonakdar/GeneWild/internal/worldstore"
)

func main() {
	if err := envfile.Load(".env"); err != nil {
		log.Printf("load .env: %v", err)
	}

	name := flag.String("name", "", "world display name")
	id := flag.String("id", "", "optional world id using lowercase letters, numbers, and dashes")
	dir := flag.String("dir", envString("GENEWILD_WORLD_DIR", worldstore.DefaultDirectory), "directory for generated world JSON files")
	columns := flag.Int("columns", sim.DefaultTileColumns, "world width in tiles")
	rows := flag.Int("rows", sim.DefaultTileRows, "world height in tiles")
	tileSize := flag.Int("tile-size", sim.DefaultTileSize, "logical tile size")
	seed := flag.Int64("seed", 0, "terrain seed; 0 chooses a new seed")
	previewSize := flag.Int("preview-size", sim.DefaultPreviewSize, "saved square preview size in pixels")
	flag.Parse()

	store := worldstore.New(*dir)
	summary, err := store.Create(sim.WorldGenerationOptions{
		ID:            strings.TrimSpace(*id),
		Name:          strings.TrimSpace(*name),
		Seed:          *seed,
		Config:        sim.Config{Columns: *columns, Rows: *rows, TileSize: *tileSize},
		PreviewWidth:  *previewSize,
		PreviewHeight: *previewSize,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("generated %s\n", summary.ID)
	fmt.Printf("name: %s\n", summary.Name)
	fmt.Printf("seed: %d\n", summary.Seed)
	fmt.Printf("size: %d x %d tiles\n", summary.World.Columns, summary.World.Rows)
	fmt.Printf("dir: %s\n", store.Directory())
}

func envString(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
