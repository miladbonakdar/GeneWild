package devstats

import "net/http"

const PagePath = "/dev-stats.html"

func PageHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(pageHTML))
	}
}

const pageHTML = `<!doctype html>
<html lang="en">
  <head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <link rel="icon" href="data:,">
    <title>GeneWild Dev Stats</title>
    <style>
      :root {
        font-family: Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
        color: #edf5f0;
        background: #0a0f12;
        font-synthesis: none;
        text-rendering: optimizeLegibility;
        -webkit-font-smoothing: antialiased;
        -moz-osx-font-smoothing: grayscale;
      }

      * { box-sizing: border-box; }

      html, body {
        min-width: 320px;
        min-height: 100%;
        margin: 0;
      }

      body {
        background:
          linear-gradient(180deg, rgba(37, 74, 69, 0.28), transparent 280px),
          linear-gradient(145deg, #090d10 0%, #10191c 48%, #16141a 100%);
      }

      .app {
        width: min(1180px, calc(100% - 28px));
        margin: 0 auto;
        padding: 22px 0 32px;
      }

      .header {
        display: flex;
        align-items: flex-start;
        justify-content: space-between;
        gap: 18px;
        padding: 18px 0 20px;
      }

      .eyebrow {
        margin: 0 0 7px;
        color: #79dac5;
        font-size: 12px;
        font-weight: 800;
        letter-spacing: 0.08em;
        text-transform: uppercase;
      }

      h1, h2, p { margin: 0; }

      h1 {
        font-size: clamp(34px, 8vw, 68px);
        line-height: 0.96;
        letter-spacing: 0;
      }

      .endpoint {
        margin-top: 10px;
        color: rgba(237, 245, 240, 0.62);
        font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
        font-size: 13px;
        overflow-wrap: anywhere;
      }

      .status-pill {
        display: inline-flex;
        align-items: center;
        gap: 8px;
        min-height: 34px;
        padding: 0 12px;
        border: 1px solid rgba(237, 245, 240, 0.14);
        border-radius: 999px;
        background: rgba(8, 13, 16, 0.72);
        color: #ffd166;
        font-size: 13px;
        font-weight: 700;
        white-space: nowrap;
        box-shadow: 0 10px 30px rgba(0, 0, 0, 0.26);
      }

      .status-dot {
        width: 9px;
        height: 9px;
        border-radius: 50%;
        background: currentColor;
        box-shadow: 0 0 18px currentColor;
      }

      .status-pill[data-state="live"] { color: #72df8c; }
      .status-pill[data-state="offline"] { color: #ff6b6b; }

      .metric-grid {
        display: grid;
        grid-template-columns: repeat(6, minmax(0, 1fr));
        gap: 10px;
        margin-bottom: 14px;
      }

      .metric, .panel {
        border: 1px solid rgba(237, 245, 240, 0.12);
        border-radius: 8px;
        background: rgba(12, 18, 22, 0.82);
        box-shadow: 0 18px 38px rgba(0, 0, 0, 0.24);
      }

      .metric {
        min-height: 112px;
        padding: 13px;
      }

      .metric span, .metric small, .panel-title span {
        color: rgba(237, 245, 240, 0.58);
      }

      .metric span, .metric small {
        display: block;
        font-size: 12px;
        line-height: 1.2;
      }

      .metric strong {
        display: block;
        margin: 10px 0 7px;
        color: #f8fff9;
        font-size: clamp(24px, 3vw, 36px);
        line-height: 1;
        letter-spacing: 0;
        overflow-wrap: anywhere;
      }

      .panel-grid {
        display: grid;
        grid-template-columns: repeat(2, minmax(0, 1fr));
        gap: 14px;
      }

      .panel {
        padding: 16px;
      }

      .panel-wide {
        grid-column: 1 / -1;
      }

      .panel-title {
        display: flex;
        align-items: baseline;
        justify-content: space-between;
        gap: 12px;
        margin-bottom: 12px;
      }

      .panel-title h2 {
        color: #f5fff8;
        font-size: 18px;
        line-height: 1.1;
      }

      .panel-title span {
        font-size: 12px;
        white-space: nowrap;
      }

      dl {
        display: grid;
        grid-template-columns: minmax(92px, 0.74fr) minmax(0, 1fr);
        gap: 1px 12px;
        margin: 0;
      }

      dt, dd {
        min-width: 0;
        padding: 9px 0;
        border-top: 1px solid rgba(237, 245, 240, 0.08);
        font-size: 13px;
        line-height: 1.25;
      }

      dt { color: rgba(237, 245, 240, 0.54); }

      dd {
        margin: 0;
        color: #f5fff8;
        font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
        text-align: right;
        overflow-wrap: anywhere;
      }

      .error {
        min-height: 22px;
        margin-top: 14px;
        color: #ff8d8d;
        font-size: 13px;
      }

      @media (max-width: 960px) {
        .metric-grid { grid-template-columns: repeat(3, minmax(0, 1fr)); }
      }

      @media (max-width: 720px) {
        .app {
          width: min(100% - 20px, 1180px);
          padding-top: 14px;
        }

        .header { display: grid; }
        .metric-grid, .panel-grid { grid-template-columns: 1fr; }
        .metric { min-height: 94px; }
        dl { grid-template-columns: minmax(88px, 0.8fr) minmax(0, 1fr); }
      }

      @media (max-width: 440px) {
        .metric-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
        .metric {
          min-height: 88px;
          padding: 11px;
        }
        .metric strong { font-size: 24px; }
        .panel { padding: 13px; }
      }
    </style>
  </head>
  <body>
    <div class="app">
      <header class="header">
        <div>
          <p class="eyebrow">GeneWild backend</p>
          <h1>Dev Stats</h1>
          <p id="endpoint" class="endpoint">GET /api/dev/stats</p>
        </div>
        <div id="status-pill" class="status-pill" data-state="connecting">
          <span class="status-dot"></span>
          <span id="status-text">connecting</span>
        </div>
      </header>

      <main>
        <section class="metric-grid" aria-label="Live metrics">
          <article class="metric"><span>CPU</span><strong id="metric-cpu">0%</strong><small>process</small></article>
          <article class="metric"><span>Heap</span><strong id="metric-heap">0 B</strong><small>allocated</small></article>
          <article class="metric"><span>Tick</span><strong id="metric-tick">0</strong><small>simulation</small></article>
          <article class="metric"><span>Creatures</span><strong id="metric-creatures">0</strong><small>active</small></article>
          <article class="metric"><span>Requests</span><strong id="metric-requests">0/s</strong><small>backend</small></article>
          <article class="metric"><span>Goroutines</span><strong id="metric-goroutines">0</strong><small>runtime</small></article>
        </section>

        <section class="panel-grid">
          <section class="panel">
            <div class="panel-title"><h2>Simulation</h2><span id="updated-at">waiting</span></div>
            <dl id="simulation-list"></dl>
          </section>
          <section class="panel">
            <div class="panel-title"><h2>Runtime</h2><span id="uptime">0s</span></div>
            <dl id="runtime-list"></dl>
          </section>
          <section class="panel">
            <div class="panel-title"><h2>Memory</h2><span id="gc-count">0 GC</span></div>
            <dl id="memory-list"></dl>
          </section>
          <section class="panel">
            <div class="panel-title"><h2>Process</h2><span id="process-id">pid 0</span></div>
            <dl id="process-list"></dl>
          </section>
          <section class="panel panel-wide">
            <div class="panel-title"><h2>HTTP</h2><span id="http-total">0 requests</span></div>
            <dl id="http-list"></dl>
          </section>
        </section>
        <p id="error-message" class="error" aria-live="polite"></p>
      </main>
    </div>

    <script>
      const endpoint = "/api/dev/stats";
      const numberFormat = new Intl.NumberFormat(undefined);
      const compactNumberFormat = new Intl.NumberFormat(undefined, { notation: "compact", maximumFractionDigits: 1 });
      const timeFormat = new Intl.DateTimeFormat(undefined, { hour: "2-digit", minute: "2-digit", second: "2-digit" });
      const elements = {
        endpoint: requireElement("endpoint"),
        statusPill: requireElement("status-pill"),
        statusText: requireElement("status-text"),
        errorMessage: requireElement("error-message"),
        updatedAt: requireElement("updated-at"),
        uptime: requireElement("uptime"),
        gcCount: requireElement("gc-count"),
        processID: requireElement("process-id"),
        httpTotal: requireElement("http-total"),
        metricCPU: requireElement("metric-cpu"),
        metricHeap: requireElement("metric-heap"),
        metricTick: requireElement("metric-tick"),
        metricCreatures: requireElement("metric-creatures"),
        metricRequests: requireElement("metric-requests"),
        metricGoroutines: requireElement("metric-goroutines"),
        simulationList: requireElement("simulation-list"),
        runtimeList: requireElement("runtime-list"),
        memoryList: requireElement("memory-list"),
        processList: requireElement("process-list"),
        httpList: requireElement("http-list")
      };

      elements.endpoint.textContent = "GET " + endpoint;
      refreshStats();
      window.setInterval(refreshStats, 1000);

      async function refreshStats() {
        try {
          const response = await fetch(endpoint, { cache: "no-store", headers: { Accept: "application/json" } });
          if (!response.ok) {
            throw new Error("stats request failed with " + response.status);
          }

          const stats = await response.json();
          renderStats(stats);
          setStatus("live", stats.ok ? "live" : "unhealthy");
          elements.errorMessage.textContent = "";
        } catch (error) {
          setStatus("offline", "offline");
          elements.errorMessage.textContent = error instanceof Error ? error.message : "stats request failed";
        }
      }

      function renderStats(stats) {
        const updatedAt = new Date(stats.timestamp);
        elements.updatedAt.textContent = Number.isNaN(updatedAt.getTime()) ? "updated now" : "updated " + timeFormat.format(updatedAt);
        elements.uptime.textContent = formatDuration(stats.uptimeSeconds);
        elements.gcCount.textContent = numberFormat.format(stats.memory.numGc) + " GC";
        elements.processID.textContent = "pid " + numberFormat.format(stats.process.pid);
        elements.httpTotal.textContent = numberFormat.format(stats.http.requestsTotal) + " requests";
        elements.metricCPU.textContent = formatPercent(stats.process.cpuPercent);
        elements.metricHeap.textContent = formatBytes(stats.memory.heapAllocBytes);
        elements.metricTick.textContent = compactNumberFormat.format(stats.simulation.tick);
        elements.metricCreatures.textContent = numberFormat.format(stats.simulation.creatureCount);
        elements.metricRequests.textContent = formatDecimal(stats.http.requestsPerSec) + "/s";
        elements.metricGoroutines.textContent = numberFormat.format(stats.go.goroutines);

        renderRows(elements.simulationList, [
          ["Tick", numberFormat.format(stats.simulation.tick)],
          ["World", numberFormat.format(stats.simulation.world.columns) + " x " + numberFormat.format(stats.simulation.world.rows) + " tiles"],
          ["Tile size", numberFormat.format(stats.simulation.world.tileSize) + " px"],
          ["Tiles", numberFormat.format(stats.simulation.tileCount)],
          ["Creatures", numberFormat.format(stats.simulation.creatureCount)],
          ["Tick rate", numberFormat.format(stats.simulation.tickRate) + " / sec"],
          ["Snapshot rate", numberFormat.format(stats.simulation.snapshotRate) + " / sec"]
        ]);

        renderRows(elements.runtimeList, [
          ["Environment", stats.environment],
          ["Go version", stats.go.version],
          ["Target", stats.go.os + "/" + stats.go.arch],
          ["Logical CPUs", numberFormat.format(stats.go.numCpu)],
          ["GOMAXPROCS", numberFormat.format(stats.go.gomaxprocs)],
          ["Goroutines", numberFormat.format(stats.go.goroutines)]
        ]);

        renderRows(elements.memoryList, [
          ["Alloc", formatBytes(stats.memory.allocBytes)],
          ["Heap alloc", formatBytes(stats.memory.heapAllocBytes)],
          ["Heap sys", formatBytes(stats.memory.heapSysBytes)],
          ["Heap in use", formatBytes(stats.memory.heapInuseBytes)],
          ["Heap idle", formatBytes(stats.memory.heapIdleBytes)],
          ["Heap released", formatBytes(stats.memory.heapReleasedBytes)],
          ["Stack in use", formatBytes(stats.memory.stackInuseBytes)],
          ["Runtime sys", formatBytes(stats.memory.sysBytes)],
          ["Total alloc", formatBytes(stats.memory.totalAllocBytes)],
          ["Next GC", formatBytes(stats.memory.nextGcBytes)],
          ["Last GC", stats.memory.lastGcTime ? timeFormat.format(new Date(stats.memory.lastGcTime)) : "none"],
          ["GC CPU", formatPercent(stats.memory.gcCpuFraction * 100)],
          ["Pause total", formatDecimal(stats.memory.pauseTotalNs / 1000000) + " ms"],
          ["Mallocs / frees", numberFormat.format(stats.memory.mallocs) + " / " + numberFormat.format(stats.memory.frees)]
        ]);

        renderRows(elements.processList, [
          ["PID", numberFormat.format(stats.process.pid)],
          ["Parent PID", numberFormat.format(stats.process.ppid)],
          ["CPU user", formatDecimal(stats.process.cpuUserSeconds) + " s"],
          ["CPU system", formatDecimal(stats.process.cpuSystemSeconds) + " s"],
          ["CPU total", formatDecimal(stats.process.cpuTotalSeconds) + " s"],
          ["CPU percent", formatPercent(stats.process.cpuPercent)],
          ["Max RSS", formatBytes(stats.process.maxRssBytes)]
        ]);

        renderRows(elements.httpList, [
          ["Requests total", numberFormat.format(stats.http.requestsTotal)],
          ["Requests per second", formatDecimal(stats.http.requestsPerSec)],
          ["In flight", numberFormat.format(stats.http.inFlight)],
          ["Average duration", formatDecimal(stats.http.averageDurationMs) + " ms"],
          ["Total duration", formatDecimal(stats.http.totalDurationMs) + " ms"],
          ["WebSocket total", numberFormat.format(stats.http.webSocketTotal)],
          ["WebSocket open", numberFormat.format(stats.http.webSocketInFlight)]
        ]);
      }

      function renderRows(target, rows) {
        target.replaceChildren();
        for (const row of rows) {
          const term = document.createElement("dt");
          const description = document.createElement("dd");
          term.textContent = row[0];
          description.textContent = row[1];
          target.append(term, description);
        }
      }

      function setStatus(state, text) {
        elements.statusPill.dataset.state = state;
        elements.statusText.textContent = text;
      }

      function formatBytes(bytes) {
        if (!Number.isFinite(bytes) || bytes <= 0) return "0 B";
        const units = ["B", "KB", "MB", "GB", "TB"];
        let value = bytes;
        let unitIndex = 0;
        while (value >= 1024 && unitIndex < units.length - 1) {
          value /= 1024;
          unitIndex++;
        }
        return formatDecimal(value) + " " + units[unitIndex];
      }

      function formatPercent(value) {
        return formatDecimal(Math.max(0, value)) + "%";
      }

      function formatDecimal(value) {
        if (!Number.isFinite(value)) return "0";
        return new Intl.NumberFormat(undefined, { maximumFractionDigits: value >= 10 ? 1 : 2 }).format(value);
      }

      function formatDuration(seconds) {
        const safeSeconds = Math.max(0, seconds);
        const hours = Math.floor(safeSeconds / 3600);
        const minutes = Math.floor((safeSeconds % 3600) / 60);
        const wholeSeconds = Math.floor(safeSeconds % 60);
        if (hours > 0) return hours + "h " + minutes + "m " + wholeSeconds + "s";
        if (minutes > 0) return minutes + "m " + wholeSeconds + "s";
        return wholeSeconds + "s";
      }

      function requireElement(id) {
        const element = document.getElementById(id);
        if (!element) throw new Error("missing #" + id);
        return element;
      }
    </script>
  </body>
</html>`
