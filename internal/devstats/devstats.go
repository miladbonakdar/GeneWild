package devstats

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/miladbonakdar/GeneWild/internal/sim"
)

type Config struct {
	Environment  string
	StartedAt    time.Time
	TickRate     int
	SnapshotRate int
}

type Collector struct {
	environment  string
	startedAt    time.Time
	tickRate     int
	snapshotRate int

	requestCount      atomic.Uint64
	totalRequestNanos atomic.Int64
	inFlightRequests  atomic.Int64
	webSocketCount    atomic.Uint64
	webSocketInFlight atomic.Int64

	mu             sync.Mutex
	lastWall       time.Time
	lastCPUSeconds float64
	lastCPUPercent float64
}

type Payload struct {
	OK            bool            `json:"ok"`
	Timestamp     string          `json:"timestamp"`
	Environment   string          `json:"environment"`
	UptimeSeconds float64         `json:"uptimeSeconds"`
	Simulation    SimulationStats `json:"simulation"`
	Go            GoStats         `json:"go"`
	Process       ProcessStats    `json:"process"`
	Memory        MemoryStats     `json:"memory"`
	HTTP          HTTPStats       `json:"http"`
}

type SimulationStats struct {
	Tick          uint64        `json:"tick"`
	World         sim.WorldInfo `json:"world"`
	TileCount     int           `json:"tileCount"`
	CreatureCount int           `json:"creatureCount"`
	TickRate      int           `json:"tickRate"`
	SnapshotRate  int           `json:"snapshotRate"`
}

type GoStats struct {
	Version    string `json:"version"`
	OS         string `json:"os"`
	Arch       string `json:"arch"`
	Goroutines int    `json:"goroutines"`
	NumCPU     int    `json:"numCpu"`
	GOMAXPROCS int    `json:"gomaxprocs"`
}

type ProcessStats struct {
	PID              int     `json:"pid"`
	PPID             int     `json:"ppid"`
	CPUUserSeconds   float64 `json:"cpuUserSeconds"`
	CPUSystemSeconds float64 `json:"cpuSystemSeconds"`
	CPUTotalSeconds  float64 `json:"cpuTotalSeconds"`
	CPUPercent       float64 `json:"cpuPercent"`
	MaxRSSBytes      uint64  `json:"maxRssBytes"`
}

type MemoryStats struct {
	AllocBytes        uint64  `json:"allocBytes"`
	TotalAllocBytes   uint64  `json:"totalAllocBytes"`
	SysBytes          uint64  `json:"sysBytes"`
	HeapAllocBytes    uint64  `json:"heapAllocBytes"`
	HeapSysBytes      uint64  `json:"heapSysBytes"`
	HeapIdleBytes     uint64  `json:"heapIdleBytes"`
	HeapInuseBytes    uint64  `json:"heapInuseBytes"`
	HeapReleasedBytes uint64  `json:"heapReleasedBytes"`
	StackInuseBytes   uint64  `json:"stackInuseBytes"`
	NextGCBytes       uint64  `json:"nextGcBytes"`
	LastGCTime        string  `json:"lastGcTime,omitempty"`
	NumGC             uint32  `json:"numGc"`
	GCCPUFraction     float64 `json:"gcCpuFraction"`
	PauseTotalNs      uint64  `json:"pauseTotalNs"`
	Mallocs           uint64  `json:"mallocs"`
	Frees             uint64  `json:"frees"`
}

type HTTPStats struct {
	RequestsTotal     uint64  `json:"requestsTotal"`
	RequestsPerSec    float64 `json:"requestsPerSec"`
	InFlight          int64   `json:"inFlight"`
	AverageDurationMs float64 `json:"averageDurationMs"`
	TotalDurationMs   float64 `json:"totalDurationMs"`
	WebSocketTotal    uint64  `json:"webSocketTotal"`
	WebSocketInFlight int64   `json:"webSocketInFlight"`
}

func New(config Config) *Collector {
	startedAt := config.StartedAt
	if startedAt.IsZero() {
		startedAt = time.Now()
	}

	return &Collector{
		environment:  config.Environment,
		startedAt:    startedAt,
		tickRate:     config.TickRate,
		snapshotRate: config.SnapshotRate,
	}
}

func (c *Collector) Handler(world *sim.World) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(c.Snapshot(world)); err != nil {
			log.Printf("dev stats encode failed: %v", err)
		}
	}
}

func (c *Collector) Middleware(next http.Handler) http.Handler {
	if c == nil {
		return next
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isWebSocketRequest(r) {
			c.webSocketInFlight.Add(1)
			c.webSocketCount.Add(1)
			defer c.webSocketInFlight.Add(-1)
			next.ServeHTTP(w, r)
			return
		}

		start := time.Now()
		c.inFlightRequests.Add(1)
		defer func() {
			c.inFlightRequests.Add(-1)
			c.requestCount.Add(1)
			c.totalRequestNanos.Add(int64(time.Since(start)))
		}()

		next.ServeHTTP(w, r)
	})
}

func (c *Collector) Snapshot(world *sim.World) Payload {
	now := time.Now()
	worldStats := world.Stats()
	process := readProcessStats()
	process.CPUPercent = c.sampleCPU(now, process.CPUTotalSeconds)

	return Payload{
		OK:            true,
		Timestamp:     now.UTC().Format(time.RFC3339Nano),
		Environment:   c.environment,
		UptimeSeconds: now.Sub(c.startedAt).Seconds(),
		Simulation: SimulationStats{
			Tick:          worldStats.Tick,
			World:         worldStats.World,
			TileCount:     worldStats.TileCount,
			CreatureCount: worldStats.CreatureCount,
			TickRate:      c.tickRate,
			SnapshotRate:  c.snapshotRate,
		},
		Go:      readGoStats(),
		Process: process,
		Memory:  readMemoryStats(),
		HTTP:    c.readHTTPStats(now),
	}
}

func (c *Collector) sampleCPU(now time.Time, cpuSeconds float64) float64 {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.lastWall.IsZero() {
		c.lastWall = now
		c.lastCPUSeconds = cpuSeconds
		return c.lastCPUPercent
	}

	wallDelta := now.Sub(c.lastWall).Seconds()
	cpuDelta := cpuSeconds - c.lastCPUSeconds
	if wallDelta > 0 && cpuDelta >= 0 {
		c.lastCPUPercent = cpuDelta / wallDelta * 100
	}

	c.lastWall = now
	c.lastCPUSeconds = cpuSeconds
	return c.lastCPUPercent
}

func (c *Collector) readHTTPStats(now time.Time) HTTPStats {
	requests := c.requestCount.Load()
	totalNano := c.totalRequestNanos.Load()
	uptime := now.Sub(c.startedAt).Seconds()

	var requestsPerSec float64
	if uptime > 0 {
		requestsPerSec = float64(requests) / uptime
	}

	totalMs := float64(totalNano) / float64(time.Millisecond)
	averageMs := 0.0
	if requests > 0 {
		averageMs = totalMs / float64(requests)
	}

	return HTTPStats{
		RequestsTotal:     requests,
		RequestsPerSec:    requestsPerSec,
		InFlight:          c.inFlightRequests.Load(),
		AverageDurationMs: averageMs,
		TotalDurationMs:   totalMs,
		WebSocketTotal:    c.webSocketCount.Load(),
		WebSocketInFlight: c.webSocketInFlight.Load(),
	}
}

func isWebSocketRequest(r *http.Request) bool {
	return strings.EqualFold(r.Header.Get("Upgrade"), "websocket")
}

func readGoStats() GoStats {
	return GoStats{
		Version:    runtime.Version(),
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
		Goroutines: runtime.NumGoroutine(),
		NumCPU:     runtime.NumCPU(),
		GOMAXPROCS: runtime.GOMAXPROCS(0),
	}
}

func readMemoryStats() MemoryStats {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)

	lastGC := ""
	if stats.LastGC > 0 {
		lastGC = time.Unix(0, int64(stats.LastGC)).UTC().Format(time.RFC3339Nano)
	}

	return MemoryStats{
		AllocBytes:        stats.Alloc,
		TotalAllocBytes:   stats.TotalAlloc,
		SysBytes:          stats.Sys,
		HeapAllocBytes:    stats.HeapAlloc,
		HeapSysBytes:      stats.HeapSys,
		HeapIdleBytes:     stats.HeapIdle,
		HeapInuseBytes:    stats.HeapInuse,
		HeapReleasedBytes: stats.HeapReleased,
		StackInuseBytes:   stats.StackInuse,
		NextGCBytes:       stats.NextGC,
		LastGCTime:        lastGC,
		NumGC:             stats.NumGC,
		GCCPUFraction:     stats.GCCPUFraction,
		PauseTotalNs:      stats.PauseTotalNs,
		Mallocs:           stats.Mallocs,
		Frees:             stats.Frees,
	}
}

func readProcessStats() ProcessStats {
	stats := ProcessStats{
		PID:  os.Getpid(),
		PPID: os.Getppid(),
	}

	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		return stats
	}

	stats.CPUUserSeconds = timevalSeconds(usage.Utime)
	stats.CPUSystemSeconds = timevalSeconds(usage.Stime)
	stats.CPUTotalSeconds = stats.CPUUserSeconds + stats.CPUSystemSeconds
	stats.MaxRSSBytes = maxRSSBytes(int64(usage.Maxrss))
	return stats
}

func timevalSeconds(value syscall.Timeval) float64 {
	return float64(value.Sec) + float64(value.Usec)/1_000_000
}

func maxRSSBytes(value int64) uint64 {
	if value <= 0 {
		return 0
	}
	if runtime.GOOS == "darwin" {
		return uint64(value)
	}
	return uint64(value) * 1024
}
