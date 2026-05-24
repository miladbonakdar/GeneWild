package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
	gwaddress "github.com/miladbonakdar/GeneWild/internal/address"
	"github.com/miladbonakdar/GeneWild/internal/devstats"
	"github.com/miladbonakdar/GeneWild/internal/envfile"
	"github.com/miladbonakdar/GeneWild/internal/sim"
	"github.com/miladbonakdar/GeneWild/internal/worldstore"
)

const maxGeneratedTiles = 25_000_000

type healthResponse struct {
	OK bool `json:"ok"`
}

type addressResponse struct {
	Address string `json:"address"`
	Column  int    `json:"column"`
	Row     int    `json:"row"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type worldsResponse struct {
	ActiveID string             `json:"activeId"`
	Worlds   []sim.WorldSummary `json:"worlds"`
}

type createWorldRequest struct {
	Name     string `json:"name"`
	Columns  int    `json:"columns"`
	Rows     int    `json:"rows"`
	TileSize int    `json:"tileSize"`
	Seed     *int64 `json:"seed"`
}

type loadWorldResponse struct {
	ActiveID string           `json:"activeId"`
	World    sim.WorldSummary `json:"world"`
}

type serverConfig struct {
	host           string
	port           string
	environment    string
	devStats       bool
	allowedOrigins []string
	tickRate       int
	snapshotRate   int
	webDir         string
	worldDir       string
	initialWorldID string
	world          sim.Config
}

func main() {
	if err := envfile.Load(".env"); err != nil {
		log.Printf("load .env: %v", err)
	}

	config := loadServerConfig()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	worldStore := worldstore.New(config.worldDir)
	world := sim.NewWorld(sim.DefaultSeed, config.world)
	loadInitialWorld(world, worldStore, config)
	done := make(chan struct{})
	go world.Run(done, config.tickRate)
	defer close(done)

	mux := http.NewServeMux()
	stats := devstats.New(devstats.Config{
		Environment:  config.environment,
		StartedAt:    time.Now(),
		TickRate:     config.tickRate,
		SnapshotRate: config.snapshotRate,
	})

	mux.HandleFunc("GET /api/health", writeHealth)
	mux.HandleFunc("GET /api/state", writeState(world))
	mux.HandleFunc("GET /api/tiles", writeTiles(world))
	mux.HandleFunc("GET /api/minimap", writeMinimap(world))
	mux.HandleFunc("GET /api/address", writeAddress(world))
	mux.HandleFunc("GET /api/worlds", writeWorlds(world, worldStore))
	mux.HandleFunc("POST /api/worlds", createWorld(worldStore))
	mux.HandleFunc("DELETE /api/worlds/{id}", deleteWorld(world, worldStore))
	mux.HandleFunc("POST /api/worlds/{id}/load", loadWorld(world, worldStore, config))
	if config.devStats {
		mux.HandleFunc("GET /api/dev/stats", stats.Handler(world))
		mux.HandleFunc("GET "+devstats.PagePath, devstats.PageHandler())
	}
	mux.HandleFunc("GET /ws", streamWorld(world, config))
	if config.webDir != "" {
		mux.HandleFunc("GET /", serveWeb(config.webDir))
	}

	handler := logRequests(stats.Middleware(withCORS(mux, config)))
	server := &http.Server{
		Addr:              config.address(),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("GeneWild server listening on http://%s", config.address())
		if config.devStats {
			log.Printf("dev stats available at http://%s/api/dev/stats", config.address())
			log.Printf("dev stats page available at http://%s%s", config.address(), devstats.PagePath)
		}
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server failed: %v", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("server shutdown failed: %v", err)
	}
}

func loadServerConfig() serverConfig {
	environment := envString("GENEWILD_ENV", "development")
	return serverConfig{
		host:           envString("GENEWILD_HOST", "127.0.0.1"),
		port:           envString("GENEWILD_PORT", envString("PORT", "8080")),
		environment:    environment,
		devStats:       envBool("GENEWILD_DEV_STATS", environment == "development"),
		allowedOrigins: envList("GENEWILD_ALLOWED_ORIGINS", "*"),
		tickRate:       envInt("GENEWILD_TICK_RATE", 30),
		snapshotRate:   envInt("GENEWILD_SNAPSHOT_RATE", 10),
		webDir:         envString("GENEWILD_WEB_DIR", ""),
		worldDir:       envString("GENEWILD_WORLD_DIR", worldstore.DefaultDirectory),
		initialWorldID: envString("GENEWILD_WORLD_ID", ""),
		world: sim.Config{
			Columns:       envInt("GENEWILD_WORLD_COLUMNS", sim.DefaultTileColumns),
			Rows:          envInt("GENEWILD_WORLD_ROWS", sim.DefaultTileRows),
			TileSize:      envInt("GENEWILD_TILE_SIZE", sim.DefaultTileSize),
			CreatureCount: envInt("GENEWILD_CREATURE_COUNT", sim.DefaultCreatureCount),
		},
	}
}

func loadInitialWorld(world *sim.World, store *worldstore.Store, config serverConfig) {
	if config.initialWorldID == "" {
		return
	}

	document, err := store.Load(config.initialWorldID)
	if err != nil {
		log.Printf("load initial world %q: %v", config.initialWorldID, err)
		return
	}
	if err := world.ResetFromDocument(document, config.world.CreatureCount); err != nil {
		log.Printf("activate initial world %q: %v", config.initialWorldID, err)
	}
}

func (c serverConfig) address() string {
	return fmt.Sprintf("%s:%s", c.host, c.port)
}

func writeHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, healthResponse{OK: true})
}

func writeState(world *sim.World) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, world.Snapshot())
	}
}

func writeTiles(world *sim.World) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		x := queryInt(query.Get("x"), 0)
		y := queryInt(query.Get("y"), 0)
		columns := queryInt(query.Get("columns"), sim.DefaultTileWindow)
		rows := queryInt(query.Get("rows"), sim.DefaultTileWindow)
		writeJSON(w, world.TileWindowSnapshot(x, y, columns, rows))
	}
}

func writeMinimap(world *sim.World) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		width := queryInt(query.Get("width"), sim.DefaultMinimapSize)
		height := queryInt(query.Get("height"), sim.DefaultMinimapSize)
		writeJSON(w, world.MinimapSnapshot(width, height))
	}
}

func writeAddress(world *sim.World) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tile, err := gwaddress.Parse(r.URL.Query().Get("address"))
		if err != nil {
			writeJSONStatus(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}

		info := world.Info()
		if err := gwaddress.Validate(tile, info.Columns, info.Rows); err != nil {
			writeJSONStatus(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}

		writeJSON(w, addressResponse{
			Address: gwaddress.Format(tile),
			Column:  tile.Column,
			Row:     tile.Row,
		})
	}
}

func writeWorlds(world *sim.World, store *worldstore.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		worlds, err := store.List()
		if err != nil {
			writeJSONStatus(w, http.StatusInternalServerError, errorResponse{Error: err.Error()})
			return
		}

		writeJSON(w, worldsResponse{
			ActiveID: world.Info().ID,
			Worlds:   worlds,
		})
	}
}

func createWorld(store *worldstore.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

		var request createWorldRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil && !errors.Is(err, io.EOF) {
			writeJSONStatus(w, http.StatusBadRequest, errorResponse{Error: "invalid JSON request"})
			return
		}

		config, err := generationConfigFromRequest(request)
		if err != nil {
			writeJSONStatus(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}

		options := sim.WorldGenerationOptions{
			Name:          strings.TrimSpace(request.Name),
			Config:        config,
			PreviewWidth:  sim.DefaultPreviewSize,
			PreviewHeight: sim.DefaultPreviewSize,
		}
		if request.Seed != nil {
			options.Seed = *request.Seed
		}

		summary, err := store.Create(options)
		if err != nil {
			writeWorldStoreError(w, err)
			return
		}

		writeJSONStatus(w, http.StatusCreated, summary)
	}
}

func deleteWorld(world *sim.World, store *worldstore.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == world.Info().ID {
			writeJSONStatus(w, http.StatusConflict, errorResponse{Error: "cannot delete the active world"})
			return
		}

		if err := store.Delete(id); err != nil {
			writeWorldStoreError(w, err)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func loadWorld(world *sim.World, store *worldstore.Store, config serverConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		document, err := store.Load(r.PathValue("id"))
		if err != nil {
			writeWorldStoreError(w, err)
			return
		}

		if err := world.ResetFromDocument(document, config.world.CreatureCount); err != nil {
			writeJSONStatus(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}

		summary := document.Summary()
		writeJSON(w, loadWorldResponse{
			ActiveID: summary.ID,
			World:    summary,
		})
	}
}

func streamWorld(world *sim.World, config serverConfig) http.HandlerFunc {
	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 4096,
		CheckOrigin: func(r *http.Request) bool {
			return config.originAllowed(r.Header.Get("Origin"))
		},
	}

	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("websocket upgrade failed: %v", err)
			return
		}
		defer conn.Close()

		conn.SetReadLimit(512)
		go drainReads(conn)

		ticker := time.NewTicker(time.Second / time.Duration(config.snapshotRate))
		defer ticker.Stop()

		for {
			select {
			case <-r.Context().Done():
				return
			case <-ticker.C:
				if err := conn.WriteJSON(world.Snapshot()); err != nil {
					return
				}
			}
		}
	}
}

func serveWeb(webDir string) http.HandlerFunc {
	fileServer := http.FileServer(http.Dir(webDir))

	return func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}

		filePath := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if filePath == "." || filePath == "" {
			filePath = "index.html"
		}

		if _, err := os.Stat(filepath.Join(webDir, filePath)); err == nil {
			fileServer.ServeHTTP(w, r)
			return
		}

		http.ServeFile(w, r, filepath.Join(webDir, "index.html"))
	}
}

func drainReads(conn *websocket.Conn) {
	for {
		if _, _, err := conn.NextReader(); err != nil {
			return
		}
	}
}

func withCORS(next http.Handler, config serverConfig) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); config.originAllowed(origin) {
			if slices.Contains(config.allowedOrigins, "*") {
				w.Header().Set("Access-Control-Allow-Origin", "*")
			} else if origin != "" {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Add("Vary", "Origin")
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (c serverConfig) originAllowed(origin string) bool {
	return origin == "" || slices.Contains(c.allowedOrigins, "*") || slices.Contains(c.allowedOrigins, origin)
}

func writeJSON(w http.ResponseWriter, value any) {
	writeJSONStatus(w, http.StatusOK, value)
}

func writeJSONStatus(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("json encode failed: %v", err)
	}
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}

func envString(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func envInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		log.Printf("invalid %s=%q, using %d", key, value, fallback)
		return fallback
	}

	return parsed
}

func envBool(key string, fallback bool) bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if value == "" {
		return fallback
	}

	switch value {
	case "1", "true", "yes", "y", "on":
		return true
	case "0", "false", "no", "n", "off":
		return false
	default:
		log.Printf("invalid %s=%q, using %t", key, value, fallback)
		return fallback
	}
}

func envList(key string, fallback string) []string {
	value := envString(key, fallback)
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	if len(result) == 0 {
		return []string{fallback}
	}
	return result
}

func queryInt(value string, fallback int) int {
	if strings.TrimSpace(value) == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func generationConfigFromRequest(request createWorldRequest) (sim.Config, error) {
	config := sim.Config{
		Columns:       valueOrDefault(request.Columns, sim.DefaultTileColumns),
		Rows:          valueOrDefault(request.Rows, sim.DefaultTileRows),
		TileSize:      valueOrDefault(request.TileSize, sim.DefaultTileSize),
		CreatureCount: sim.DefaultCreatureCount,
	}

	if config.Columns <= 0 || config.Rows <= 0 || config.TileSize <= 0 {
		return sim.Config{}, fmt.Errorf("columns, rows, and tile size must be positive")
	}
	if config.Columns > maxGeneratedTiles/config.Rows {
		return sim.Config{}, fmt.Errorf("world is too large; maximum is %d tiles", maxGeneratedTiles)
	}

	return config, nil
}

func valueOrDefault(value int, fallback int) int {
	if value <= 0 {
		return fallback
	}
	return value
}

func writeWorldStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, worldstore.ErrInvalidID):
		writeJSONStatus(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
	case errors.Is(err, worldstore.ErrNotFound):
		writeJSONStatus(w, http.StatusNotFound, errorResponse{Error: err.Error()})
	case errors.Is(err, worldstore.ErrAlreadyExists):
		writeJSONStatus(w, http.StatusConflict, errorResponse{Error: err.Error()})
	default:
		writeJSONStatus(w, http.StatusInternalServerError, errorResponse{Error: err.Error()})
	}
}
