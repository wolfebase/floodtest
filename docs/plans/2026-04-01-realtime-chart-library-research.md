# Real-Time Streaming Chart Library Research

**Date:** 2026-04-01  
**Context:** FloodTest network throughput dashboard needs real-time flowing/streaming line charts  
**Current state:** Recharts 2.15.4 (SVG-based), used only for historical charts, not real-time

---

## Current Architecture Baseline

- **WebSocket** pushes aggregate stats every 1 second: `downloadBps`, `uploadBps`, streams, etc.
- **Charts.tsx** uses Recharts `LineChart` for historical data (24h/7d/30d/90d) -- fetched via REST, not streaming
- **Dashboard.tsx** shows live speed numbers but no live graph
- **ServerHealth.tsx** polls every 5 seconds for per-server breakdown (speedBps per server exists)
- Charts lazy chunk is 400KB uncompressed / 110KB gzipped (Recharts + lodash + victory-vendor + react-smooth)
- No real-time chart exists yet -- this research is for adding one

---

## Library-by-Library Evaluation

### 1. Recharts (already installed, v2.15.4)

**Rendering:** SVG via React DOM  
**Bundle:** ~400KB chunk (110KB gz) including lodash, victory-vendor, react-smooth  
**TypeScript:** Yes, first-class  

| Criterion | Rating | Notes |
|-----------|--------|-------|
| Real-time 1s updates | Poor | SVG DOM reconciliation on every update. Each data point = multiple SVG `<path>` recalculations. With 60+ points and 2+ series, you get visible jank. React re-renders the entire chart subtree on each `setState`. |
| Stacked area chart | Good | `AreaChart` with `stackId` prop works out of the box |
| Animation quality | Mediocre | `react-smooth` (spring-based) was designed for static chart transitions, not streaming. Animations fight data updates -- you get "elastic" wobble as new points arrive before old transitions complete |
| Tab visibility | None | No built-in handling. SVG re-renders resume immediately but can cause a burst of accumulated state updates |
| Dark theme | Good | Fully stylable via props (stroke, fill, tick colors) |
| Customizability | Good | Composable component API, custom tooltips, reference areas |

**Verdict:** Recharts is excellent for the historical charts where it is already used. It is a poor choice for a live-streaming dashboard chart. The SVG DOM overhead at 1-second update rates with 60-300 data points causes measurable frame drops. Recharts v3 (released 2025) switched to Redux internally but still renders SVG -- the fundamental bottleneck remains.

**Keep Recharts for:** Historical charts (Charts.tsx) where data loads once and the user interacts with it.

---

### 2. uPlot (v1.6.32) -- RECOMMENDED

**Rendering:** Canvas 2D  
**Bundle:** 51KB uncompressed / 22KB gzipped (+ 1.8KB CSS)  
**TypeScript:** Built-in `.d.ts` shipped with package  
**React wrapper:** `uplot-react` (1.2.4) -- thin wrapper, or write your own in ~40 lines  
**Used by:** Grafana (their primary chart renderer since Grafana 8)  

| Criterion | Rating | Notes |
|-----------|--------|-------|
| Real-time 1s updates | Excellent | Canvas-based, no DOM nodes per data point. `setData()` redraws the entire canvas in <1ms for 1000+ points. Grafana uses this for their live panels with sub-second updates. |
| Stacked area chart | Good | Supports stacked series via `band` fills and `paths` plugins. Requires manual stacking of Y values (not automatic like Recharts), but well-documented. |
| Animation quality | Different | No built-in CSS/spring transitions -- the "flowing" effect comes from shifting the time window and redrawing. This actually looks *better* for monitoring dashboards because there is no animation lag or elastic overshoot. The data simply appears. Grafana, Datadog, and Netdata all use this approach. |
| Tab visibility | Excellent | Canvas drawing is naturally paused when the tab is hidden (browser freezes rAF). On return, you feed the accumulated data points and `setData()` redraws instantly with no transition backlog. |
| Dark theme | Excellent | Full control over colors, grid, axes, cursor via options object. No CSS framework dependency. |
| Customizability | Excellent | Pluggable cursor, tooltip, legend, scales, axes. Can overlay HTML elements. Grafana builds their entire panel UI on top of uPlot's plugin system. |

**Key technical advantages for this project:**
1. **20x smaller** than Recharts (22KB vs 110KB gzipped)
2. **No React re-render overhead** -- `setData()` is imperative, bypasses React reconciliation
3. **Grafana uses it** -- proven at scale for exactly this use case (network/infra monitoring)
4. **Columnar data format** -- uPlot takes `[timestamps[], series1[], series2[], ...]` which maps perfectly to the ring buffer pattern needed for streaming
5. **Built-in cursor crosshair** with snap-to-point -- looks professional out of the box

**Limitations:**
- No declarative React API -- you manage the instance imperatively via `useRef`
- Stacked areas require pre-computing cumulative Y values
- Must handle resize manually (`ResizeObserver` + `uplot.setSize()`)
- Learning curve for the plugin system

---

### 3. Visx (v3.12.0) -- D3 primitives for React

**Rendering:** SVG via React  
**Bundle:** Modular -- `@visx/xychart` is 630KB unpackaged, but pulls in significant D3 deps  
**TypeScript:** Yes, first-class  

| Criterion | Rating | Notes |
|-----------|--------|-------|
| Real-time 1s updates | Poor-Mediocre | Same SVG DOM problem as Recharts. Slightly better because it is lower-level (no Redux/reselect overhead), but still creates DOM nodes for every data point. |
| Stacked area chart | Good | `AreaStack` component with D3 stack layout |
| Animation quality | Mediocre | Relies on `react-spring` or custom -- same animation-vs-update conflict |
| Tab visibility | None | Same SVG issues as Recharts |
| Dark theme | Good | Full control over rendering since you compose primitives |
| Customizability | Excellent | Most customizable SVG option -- you build from D3 primitives |

**Verdict:** Visx is great when you need a highly custom static visualization. For real-time streaming it has the same SVG ceiling as Recharts. The DX is also heavier -- you write significantly more code for the same chart. Not recommended for this use case.

---

### 4. Chart.js (v4.5.1) + react-chartjs-2 (v5.3.1)

**Rendering:** Canvas 2D  
**Bundle:** Chart.js is 6.2MB unpackaged (~70KB gz for core + line chart)  
**TypeScript:** Yes  

| Criterion | Rating | Notes |
|-----------|--------|-------|
| Real-time 1s updates | Good | Canvas-based, no DOM overhead. But the `update()` call with `animation: true` can lag when combined with frequent data pushes. Must disable animation or use very short durations. |
| Stacked area chart | Good | `fill: 'origin'` with `stacked: true` -- well documented |
| Animation quality | Good (static) | Chart.js animations are designed for initial load and drill-down, not streaming. The `chartjs-plugin-streaming` plugin (v2.0.0) added native streaming support but is stuck on Chart.js 3.x -- **incompatible with Chart.js 4.x**. |
| Tab visibility | Plugin needed | `chartjs-plugin-streaming` handled this, but it is abandoned (last publish 2021, targets Chart.js 3). Without it, you must implement visibility handling yourself. |
| Dark theme | Good | Configurable via options |
| Customizability | Good | Plugin system, but less flexible than uPlot for monitoring-specific UX |

**Verdict:** Chart.js is a solid general-purpose Canvas library, but its streaming story fell apart when Chart.js 4 shipped and `chartjs-plugin-streaming` was never updated. You would need to implement the streaming window management yourself, at which point you are better served by uPlot which was designed for exactly this. The react-chartjs-2 wrapper also adds a React reconciliation layer that partially negates the Canvas performance benefit.

---

### 5. Tremor (v3.18.7)

**Rendering:** SVG (wraps Recharts internally)  
**Bundle:** ~494KB unpackaged + Recharts + Headless UI + date-fns  
**TypeScript:** Yes  

| Criterion | Rating | Notes |
|-----------|--------|-------|
| Real-time 1s updates | Poor | It is Recharts underneath with additional React component layers. Strictly worse than using Recharts directly for performance. |
| Stacked area chart | Good | `AreaChart` component with `stack` prop |
| Animation quality | Poor | Inherits Recharts animation issues plus additional wrapper overhead |
| Dark theme | Good | Tailwind-native theming |
| Customizability | Limited | Opinionated design system -- good for dashboards but you cannot customize the chart internals (axes, cursor behavior, tooltip positioning) |

**Verdict:** Tremor is a dashboard component library, not a charting library. It provides beautiful static cards and KPI displays but is the wrong tool for real-time streaming. Adding Tremor would also nearly double the bundle for the charts that are already well-served by Recharts.

---

### 6. Raw D3.js (v7.9.0)

**Rendering:** SVG (default) or Canvas (manual)  
**Bundle:** ~871KB unpackaged (~30KB gz for just the modules you need)  
**TypeScript:** `@types/d3` available  

| Criterion | Rating | Notes |
|-----------|--------|-------|
| Real-time 1s updates | Depends | D3-to-Canvas can match uPlot performance, but you build everything from scratch. D3-to-SVG has the same DOM ceiling. |
| Stacked area chart | Excellent | `d3.stack()` is the reference implementation |
| Animation quality | Excellent (manual) | `d3-transition` gives fine-grained control, but integrating with React state is notoriously difficult |
| Tab visibility | Manual | Nothing built-in |
| Dark theme | Manual | You control everything |
| Customizability | Unlimited | It is the lowest level -- everything is possible but nothing is free |

**Verdict:** D3 is the nuclear option. If you need something no library supports, D3 can build it. But for a time-series streaming chart -- which is a well-solved problem -- D3 is massive overkill. You would spend days building what uPlot gives you in 50 lines of configuration. D3+React integration also remains awkward (who owns the DOM -- React or D3?). Not recommended unless you need truly custom visualizations.

---

### 7. Canvas/WebGL Custom (PixiJS, raw Canvas)

**Rendering:** Canvas 2D or WebGL  
**Bundle:** PixiJS is ~500KB gz; raw Canvas is 0KB  

| Criterion | Rating | Notes |
|-----------|--------|-------|
| Real-time 1s updates | Excellent | Maximum possible performance |
| Everything else | Manual | You build axes, labels, tooltips, cursor, legend, resize handling, accessibility, etc. from scratch |

**Verdict:** Only justified if uPlot cannot meet performance requirements, which it can easily do at 1-second intervals with 60+ data points. WebGL (PixiJS/Three.js) is for millions of data points (financial tick data, scientific visualization). This project has ~300 points max per chart. Raw Canvas or WebGL would be massive over-engineering.

---

### Honorable Mention: SmoothieCharts (v1.36.1)

**Rendering:** Canvas 2D  
**Bundle:** 100KB unpackaged (~15KB gz)  
**Purpose:** Purpose-built for real-time streaming data  

This is worth mentioning because it was designed exclusively for the "flowing river" chart pattern. It handles the scrolling time window, smooth interpolation, and canvas rendering in a tiny package. However:
- No React wrapper (DOM-only API)
- No TypeScript types
- No stacked area support
- Very limited customization
- Looks dated compared to modern monitoring tools

It solves the streaming problem but lacks the features and polish needed for a dashboard.

---

## How Professional Tools Render Real-Time Graphs

### Grafana
- **Library:** uPlot (since Grafana 8, replacing Flot)
- **Pattern:** Time-shifting canvas. New data points append to the right, old points scroll off the left. No animation transitions -- pure data redraw.
- **Update frequency:** Configurable, typically 1-10 seconds
- **Tab handling:** Stops rendering on hidden tab via `requestAnimationFrame` natural pause. On return, fetches all missed data points and redraws.
- **Stacking:** Pre-computes cumulative Y values before passing to uPlot

### Datadog
- **Library:** Custom Canvas renderer (evolved from early D3 origins)
- **Pattern:** Similar time-shifting window. Distinguishes between "live tail" mode (streaming) and "historical" mode (static). Live mode uses a fixed-width time window that scrolls.
- **Update frequency:** 1-2 seconds in live mode
- **Rendering:** Double-buffered canvas for zero-flicker updates

### Netdata
- **Library:** Dygraphs (Canvas-based, similar philosophy to uPlot but older)
- **Pattern:** Continuous scrolling time window with configurable retention
- **Update frequency:** 1 second default, supports sub-second
- **Tab handling:** Web Workers for data processing, pauses rendering on hidden tab, catches up on return

### Common patterns across all three:
1. **Canvas, not SVG** -- unanimously. None of them use SVG for real-time panels.
2. **No CSS/spring animations** -- the "flowing" effect comes from shifting the time window, not animating individual data points. This prevents animation lag from compounding.
3. **Ring buffer data model** -- fixed-size array, oldest points dropped when full
4. **Imperative chart updates** -- bypass the framework's render cycle for chart data updates
5. **Separate live vs. historical modes** -- live streaming charts and historical exploration charts use different rendering strategies

---

## Best Patterns for Tab Visibility + WebSocket

### Page Visibility API Pattern

```typescript
// useVisibility.ts
import { useEffect, useRef, useCallback } from 'react'

export function usePageVisibility(onVisible: () => void, onHidden: () => void) {
  const callbacksRef = useRef({ onVisible, onHidden })
  callbacksRef.current = { onVisible, onHidden }

  useEffect(() => {
    const handler = () => {
      if (document.hidden) {
        callbacksRef.current.onHidden()
      } else {
        callbacksRef.current.onVisible()
      }
    }
    document.addEventListener('visibilitychange', handler)
    return () => document.removeEventListener('visibilitychange', handler)
  }, [])
}
```

### WebSocket + Visibility Integration Pattern

```typescript
// Enhanced useWebSocket.ts sketch
function useWebSocket() {
  const [stats, setStats] = useState<WsStats>(EMPTY)
  const [connected, setConnected] = useState(false)
  const wsRef = useRef<WebSocket | null>(null)
  const bufferRef = useRef<WsStats[]>([])   // buffer while hidden
  const hiddenRef = useRef(false)

  // When tab becomes visible, flush buffered data to chart
  usePageVisibility(
    () => {
      hiddenRef.current = false
      // Flush buffer -- chart can process all at once
      const buffered = bufferRef.current
      bufferRef.current = []
      // The chart component reads this to catch up
      onCatchUp?.(buffered)
    },
    () => {
      hiddenRef.current = true
    }
  )

  // In onmessage:
  ws.onmessage = (event) => {
    const data = JSON.parse(event.data) as WsStats
    if (hiddenRef.current) {
      // Buffer while hidden (cap at 600 = 10 minutes)
      if (bufferRef.current.length < 600) {
        bufferRef.current.push(data)
      }
    } else {
      setStats(data)
    }
  }
}
```

### requestAnimationFrame vs setInterval for Chart Updates

**For this project, neither is the right framing.** The data arrives via WebSocket at 1-second intervals. The correct pattern is:

1. **WebSocket `onmessage`** appends to a ring buffer (plain array mutation, not React state)
2. **requestAnimationFrame** reads the latest buffer state and calls `uplot.setData()` -- but only if the buffer has new data since last frame
3. **No setInterval needed** -- rAF naturally pauses when the tab is hidden and resumes when visible

```typescript
// Sketch of the update loop
const rafRef = useRef<number>()
const dirtyRef = useRef(false)

// WebSocket pushes data
ws.onmessage = (event) => {
  const data = JSON.parse(event.data)
  appendToRingBuffer(data) // mutate buffer, don't setState
  dirtyRef.current = true
}

// rAF loop reads dirty flag
function tick() {
  if (dirtyRef.current && uplotRef.current) {
    dirtyRef.current = false
    uplotRef.current.setData(ringBufferToUplotFormat())
  }
  rafRef.current = requestAnimationFrame(tick)
}

useEffect(() => {
  rafRef.current = requestAnimationFrame(tick)
  return () => cancelAnimationFrame(rafRef.current!)
}, [])
```

This pattern:
- Decouples data ingestion (WebSocket) from rendering (rAF)
- Naturally handles tab visibility (rAF pauses, WebSocket keeps buffering)
- Batches multiple WebSocket messages that arrive within one frame
- Avoids React re-renders for chart data entirely

---

## Top 3 Recommendations

### #1: uPlot (Strong Recommendation)

**Why:** It is what Grafana uses. It is purpose-built for time-series monitoring. It is 20x smaller than Recharts. It renders via Canvas which eliminates the SVG DOM bottleneck. It handles exactly this use case (1-second network throughput updates with multiple series) better than any other library.

**Estimated integration effort:** 2-3 hours for a basic real-time chart. 1-2 days for a polished component with per-server stacking, tooltips, and visibility handling.

**Bundle impact:** Adds ~22KB gzipped. If the real-time chart replaces the historical Recharts chart, net bundle savings would be substantial.

**Approach:** Keep Recharts for the historical Charts.tsx page (it works well there). Use uPlot for the new real-time streaming chart on the Dashboard.

### #2: Chart.js (Acceptable Alternative)

**Why:** Canvas-based, well-documented, large community. If someone on the team already knows Chart.js deeply, it can work. But you must build the streaming window management yourself since `chartjs-plugin-streaming` is abandoned.

**When to prefer over uPlot:** If you need the broader Chart.js ecosystem (annotations plugin, zoom plugin, etc.) for features beyond time-series streaming.

**Drawback:** The react-chartjs-2 wrapper adds a React reconciliation layer. You should use Chart.js directly with `useRef` for streaming charts, which negates the benefit of the wrapper.

### #3: Keep Recharts (Only for Historical)

**Why:** Already integrated, works well for the historical charts page. The animation and SVG overhead do not matter when data loads once. Not suitable for real-time streaming, but no reason to rip it out of Charts.tsx.

---

## Recommended Architecture

```
Dashboard.tsx (real-time)
  +-- RealtimeChart (uPlot, Canvas)
  |     - Ring buffer of last 60-300 seconds
  |     - Fed directly from WebSocket via rAF loop
  |     - No React state for chart data
  |     - Stacked area: download + upload
  |     - Optional: per-server breakdown toggle
  |
  +-- Speed cards (existing, React state from WebSocket)
  +-- Server health table (existing, REST polling)

Charts.tsx (historical)
  +-- Recharts LineChart (existing, unchanged)
        - 24h/7d/30d/90d views
        - Data loaded via REST
        - SVG is fine for static data
```

### uPlot Integration Sketch

```typescript
// components/RealtimeChart.tsx
import { useRef, useEffect, useCallback } from 'react'
import uPlot from 'uplot'
import 'uplot/dist/uPlot.min.css'
import { WsStats } from '../hooks/useWebSocket'

const MAX_POINTS = 120 // 2 minutes of 1-second data

interface Props {
  stats: WsStats
}

export default function RealtimeChart({ stats }: Props) {
  const containerRef = useRef<HTMLDivElement>(null)
  const uplotRef = useRef<uPlot | null>(null)
  const dataRef = useRef<uPlot.AlignedData>([
    [],  // timestamps (seconds)
    [],  // download bps
    [],  // upload bps
  ])

  // Initialize uPlot
  useEffect(() => {
    if (!containerRef.current) return

    const opts: uPlot.Options = {
      width: containerRef.current.clientWidth,
      height: 300,
      cursor: {
        show: true,
        drag: { x: false, y: false }, // disable zoom for live chart
      },
      scales: {
        x: { time: true },
        y: { auto: true },
      },
      axes: [
        {
          stroke: '#6b7280',
          grid: { stroke: '#1f2937', width: 1 },
          ticks: { stroke: '#374151' },
          font: '11px system-ui',
        },
        {
          stroke: '#6b7280',
          grid: { stroke: '#1f2937', width: 1 },
          ticks: { stroke: '#374151' },
          font: '11px system-ui',
          values: (_self, ticks) =>
            ticks.map(v => {
              if (v >= 1e9) return `${(v / 1e9).toFixed(1)} Gbps`
              return `${(v / 1e6).toFixed(0)} Mbps`
            }),
        },
      ],
      series: [
        {}, // x-axis (timestamps)
        {
          label: 'Download',
          stroke: '#22d3ee', // cyan-400
          fill: 'rgba(34, 211, 238, 0.1)',
          width: 2,
        },
        {
          label: 'Upload',
          stroke: '#a78bfa', // violet-400
          fill: 'rgba(167, 139, 250, 0.1)',
          width: 2,
        },
      ],
    }

    const u = new uPlot(opts, dataRef.current, containerRef.current)
    uplotRef.current = u

    // Handle resize
    const ro = new ResizeObserver(entries => {
      for (const entry of entries) {
        u.setSize({
          width: entry.contentRect.width,
          height: 300,
        })
      }
    })
    ro.observe(containerRef.current)

    return () => {
      ro.disconnect()
      u.destroy()
    }
  }, [])

  // Append data on each WebSocket update
  useEffect(() => {
    const [timestamps, dlSeries, ulSeries] = dataRef.current
    const now = Math.floor(Date.now() / 1000)

    timestamps.push(now)
    dlSeries.push(stats.downloadBps)
    ulSeries.push(stats.uploadBps)

    // Trim to max window
    while (timestamps.length > MAX_POINTS) {
      timestamps.shift()
      dlSeries.shift()
      ulSeries.shift()
    }

    // Redraw -- this is a single Canvas draw call, <1ms
    uplotRef.current?.setData(dataRef.current)
  }, [stats])

  return (
    <div className="bg-gray-900 rounded-xl border border-gray-800 p-4">
      <div ref={containerRef} />
    </div>
  )
}
```

### Per-Server Stacked Area (Future Enhancement)

For server-level breakdown, the backend would need to send per-server throughput in the WebSocket message (currently only aggregate `downloadBps`/`uploadBps`). The server health endpoint already tracks `speedBps` per server -- this data just needs to be included in the WebSocket broadcast.

uPlot stacked areas work by pre-computing cumulative Y values:

```typescript
// For servers: [serverA: 1000, serverB: 2000, serverC: 500]
// uPlot data becomes:
// series1 (serverA):         [1000]
// series2 (serverA+B):       [3000]  -- cumulative
// series3 (serverA+B+C):     [3500]  -- cumulative
// Then use band fills between adjacent series
```

---

## Bundle Size Comparison Summary

| Library | Gzipped Size | Rendering | Real-Time Rating |
|---------|-------------|-----------|-----------------|
| **uPlot** | **22 KB** | Canvas | Excellent |
| SmoothieCharts | 15 KB | Canvas | Good (limited features) |
| Chart.js (core+line) | ~70 KB | Canvas | Good (manual streaming) |
| Recharts (current) | 110 KB | SVG | Poor |
| Visx/xychart | ~80 KB | SVG | Poor |
| Tremor | ~150 KB+ | SVG (Recharts) | Poor |
| D3 (custom) | ~30 KB (selective) | Either | Depends on implementation |

---

## Decision Matrix

| Criterion | Weight | uPlot | Chart.js | Recharts | Visx |
|-----------|--------|-------|----------|----------|------|
| Real-time perf | 30% | 10 | 7 | 3 | 3 |
| Bundle size | 15% | 10 | 6 | 3 | 5 |
| Stacked areas | 15% | 7 | 8 | 9 | 8 |
| Dark theme | 5% | 9 | 8 | 8 | 8 |
| Tab visibility | 15% | 9 | 6 | 3 | 3 |
| Customization | 10% | 9 | 7 | 7 | 10 |
| Proven at scale | 10% | 10 (Grafana) | 7 | 5 | 5 |
| **Weighted Total** | | **9.15** | **6.95** | **4.60** | **4.85** |

---

## Final Recommendation

**Use uPlot for the real-time streaming chart. Keep Recharts for historical charts.**

This is the same architecture Grafana uses: uPlot for live panels, with a different renderer for historical/exploratory views. It adds only 22KB to the bundle while providing Grafana-grade real-time rendering performance.

The implementation path:
1. Add `uplot` (22KB gz) as a dependency -- no React wrapper needed, use `useRef`
2. Build `RealtimeChart.tsx` component with ring buffer + rAF update loop
3. Enhance `useWebSocket.ts` with Page Visibility API buffering
4. Mount on Dashboard.tsx between the mode selector and speed cards
5. Future: Add per-server stacking when backend sends per-server throughput in WebSocket
