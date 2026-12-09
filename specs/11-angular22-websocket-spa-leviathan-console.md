# SPEC-11: Leviathan Console — Full-Duplex Resumable WebSocket Protocol & Zero-Reload Angular 22 Zoneless Signals SPA

Status: Approved (Stage 2 Real-Time WebSocket Multiplex & Google-Search-Console–Inspired Observability SPA Contract — Pre-Code)
License: Apache License 2.0
Parent Specs: `SPEC-00` through `SPEC-10` (Supersedes legacy Wails desktop window, Server-Sent Events [SSE], in-app rich-text editors, and GUI tuning/setup forms with **Leviathan Console** at `[http://127.0.0.1:7777](http://127.0.0.1:7777)` + `ws://127.0.0.1:7777/ws/console`)
Owning Modules & Frontend Tier: `modules/mod_shell` (`internal/ws`, `internal/http`) + `ui/` (Angular 22 Zoneless Signals Single-Page Application embedded via Go `embed.FS`)
Traceability Prefix: `SPEC-11-*`

---

## 1. Google-Search-Console Philosophy, Strict Non-Goals & Lifecycle Controls

### SPEC-11-PHIL-001: "Leviathan Console" Pure Observability & Operational Health Role
1. **Modeled Directly on Google Search Console (GSC):**
   - **Leviathan Console** (`[http://127.0.0.1:7777](http://127.0.0.1:7777)`) exists so a beginner or power operator can open a browser tab at any moment and see—live, in plain English, without refreshing the page—whether the engine is healthy, how background crawling/indexing/scoring jobs are running or stuck, which newly published WordPress posts or XenForo threads/resources were just detected and indexed into `LSI`, how pages are progressing through Support Rounds and 28-day GSC indexation, where link authority and cannibalization sit across `60,000+` URLs, and how ready the corpus is for **Google AI Overviews (AIO / GEO)**.
2. **Hard Separation of Concerns (Explicit Non-Goals Excluded From UI):**
   - **Zero Word Processor or Copy Studio:** Articles are NEVER drafted, edited, or copied inside **Leviathan Console**; all plans and finished articles are written in **Claude Code Desktop** chat and copied directly from Claude's chat (`SPEC-10-HOST-001`).
   - **Zero Setup Forms, Weight Sliders or Plugin Editors:** Setting up DataForSEO, Windsor (`GSC`, `GA4`, `Bing`), WordPress, and XenForo credentials, tuning ranking weights or thresholds, steering `TPE/qNEHVI/NSGA-II`, and installing or authoring `wazero` WASM / Claude `SKILL.md` plugins happen `100%` inside **Claude Code Desktop** chat.
   - **Permitted Operational Controls Only:** The sole mutating actions exposed in **Leviathan Console** are operational safety and lifecycle commands:
     1. **Job Flow Control:** `Pause Job`, `Resume Job`, `Pause All Jobs`, `Resume All Jobs`, and `Repair Stuck / Failed Job` (`SPEC-08-HA-001`).
     2. **Real-Time Ingestion Nudge:** `Check for New Published Posts Now` (triggers immediate conditional-GET Percolator delta sweep).
     3. **OBS Broadcast Safety:** `Streamer Privacy Mode` toggle (`ON` / `OFF`, redacting domains, URLs, slugs, and raw queries live).
     4. **Visual Accessibility:** `Theme Toggle` (`Kraken Obsidian Dark` $\leftrightarrow$ `GOV.UK High-Contrast Light`).
     5. **Clean Engine Power-Off:** `Shut Down Engine` button (executes the deterministic 7-step `< 3.0 s` graceful checkpoint-and-drain teardown in `SPEC-08-LIFE-002` down to `0` processes, `0 MB` RAM, and `0 MB` VRAM).

### SPEC-11-PHIL-002: Seamless Browser SPA + Windows System Tray Lifecycle Parity
1. Opening `[http://127.0.0.1:7777](http://127.0.0.1:7777)` (via `leviathan.exe`, Desktop/Start-Menu shortcut, or Windows System Tray -> `Open Leviathan Console`) loads the embedded Angular 22 SPA in `< 120 ms` from Go `embed.FS` memory (`0` external CDN requests, `100%` offline-capable local fonts and assets).
2. Closing the browser tab leaves the lightweight background daemon running if pinned in the Windows System Tray (or lets MCP `idle_auto_exit_minutes` shut it down when demand-started by Claude Code Desktop).
3. Clicking **Shut Down Engine** in the SPA top bar transmits `CMD_ENGINE_SHUTDOWN` over the WebSocket, waits for the server's `EVT_SHUTDOWN_SEALED` confirmation frame (`state = 'CHECKPOINTED'`, PG19 & `LSI` cleanly flushed), and transitions the SPA in place—without a broken browser error page—to a calm static **"Leviathan Engine Offline — 0 MB RAM / 0 MB VRAM in Use"** card explaining how to restart via `leviathan.exe` or automatically from Claude Code Desktop.

---

## 2. Full-Duplex Resumable WebSocket Protocol (`ws://127.0.0.1:7777/ws/console`)

### SPEC-11-WS-001: `[github.com/coder/websocket](https://github.com/coder/websocket)` Server Engine & CSWSH / DNS-Rebinding Security
1. **Idiomatic Zero-Alloc Go WebSocket Transport (`ISC` Permissive License, SSE Retired):**
   - `mod_shell/internal/ws` implements `GET /ws/console` using **`[github.com/coder/websocket](https://github.com/coder/websocket)` (v1.8.14+)** (`0` external transitive dependencies, full RFC 6455 Autobahn compliance, zero-alloc frame reads/writes, concurrent write safety, and `context.Context` cancellation). SSE endpoints are completely removed.
   - Server handlers derive connection lifetime from the daemon's supervised `shutdownCtx` (`context.WithCancel(daemonCtx)`), never raw `r.Context()`, avoiding `net/http` hijacker premature-cancellation races.
2. **Three-Layer Loopback Handshake Defense (`OWASP ASVS v5.0`):**
   - **Host & Origin Pinning:** `websocket.Accept` sets `OriginPatterns: []string{"127.0.0.1:7777", "localhost:7777"}` and pre-verifies `Host` $\in$ `{"127.0.0.1:7777", "localhost:7777"}`—hard-rejecting cross-site WebSocket hijacking (`CSWSH`) and DNS-rebinding upgrades with `HTTP 403`.
   - **DPAPI Ephemeral Bootstrap Ticket:** When `GET [http://127.0.0.1:7777/](http://127.0.0.1:7777/)` serves `index.html` (or via `GET /api/v1/console/bootstrap` with `SameSite=Strict; HttpOnly` loopback cookie), `leviathan.exe` issues a short-lived (`60 s` TTL, single-use) Windows DPAPI `HMAC-SHA256` WebSocket ticket passed on upgrade (`X-Leviathan-Ticket` / subprotocol `leviathan.v1.<ticket>`), rotated transparently in-band over the open socket.
   - **Frame Size & Rate Guard:** Enforces `c.SetReadLimit(65536)` (`64 KiB` max client command frame) and a token-bucket limit (`30` upstream commands/sec) so malformed frames close immediately with `websocket.StatusPolicyViolation`.

### SPEC-11-WS-002: Stateful Sequence-Numbered Multiplex Envelope & Gap-Free Reconnect Replay
1. **Canonical Wire Envelope (UTF-8 JSON Control & Telemetry Frames + Optional `ZSTD`/Binary Bulk Snapshots):**
   - **Downstream Frame (`Server -> SPA`):**
     ```json
     {
       "v": 1,
       "seq_id": 104829,
       "ts_unix_ms": 1796812200125,
       "topic": "jobs.progress",
       "kind": "DELTA",
       "privacy_masked": false,
       "payload": {}
     }
     ```
   - **Upstream Command Frame (`SPA -> Server`):**
     ```json
     {
       "v": 1,
       "req_id": "c7f2a190-4b11-4d8e-9a2b-810293847561",
       "cmd": "JOB_PAUSE",
       "idempotency_key": "pause-job-91a4-seq-104829",
       "expected_fencing_token": 14,
       "payload": { "job_id": "91a4..." }
     }
     ```
   - Every upstream command receives an explicit deterministic `CMD_ACK` frame (`req_id`, `accepted: bool`, `new_fencing_token`, `error_code`, `plain_english_msg`) within `< 25 ms`.
2. **Stateful `resume_from_seq` Zero-Reload Continuity:**
   - Every downstream state-mutating event originates from Embedded NATS JetStream (`LEVIATHAN_JOBS_V1` and `LEVIATHAN_INDEX_V1`) carrying a strictly monotonic `uint64` `seq_id` persisted in a `16,384`-event in-memory + file-backed ring buffer.
   - On initial page load (`resume_from_seq: 0`), the server pushes one atomic `SNAPSHOT_INIT` frame containing current engine health, active/recent jobs + checkpoint cursors, coverage totals, and hardware gauges (`seq_id = S_now`), then switches immediately to live streaming deltas (`seq_id > S_now`).
   - If the WebSocket drops briefly (e.g., laptop sleep/wake or daemon hot-restart), the Angular 22 `ConsoleSocketService` reconnects with full-jitter backoff (`100 ms -> 200 ms -> 500 ms -> 2000 ms` cap) and immediately transmits `{"cmd": "RESUME_STREAM", "payload": {"resume_from_seq": last_applied_seq_id, "active_views": [...]}}`:
     - If `last_applied_seq_id` is still inside the JetStream ring window, the server replays exact missed delta frames `(last_applied_seq_id + 1 .. S_now)` in order (`0` lost progress ticks, `0` UI flicker, `0` page reload).
     - If `last_applied_seq_id` aged out (or across a cold daemon reboot with a new `boot_epoch_uuid`), the server transparently emits a fresh `SNAPSHOT_INIT` frame that patches the `SignalStore` atomically in place (`0` `window.location.reload()`).
3. **`30 Hz` Frame-Coalescing Backpressure & Heartbeat Liveness:**
   - High-frequency progress bursts (such as `LSI` scanning `60,000` documents in `< 500 ms`) coalesce server-side per `job_id` into `33 ms` (`30 Hz`) windows (latest cursor + cumulative throughput), keeping browser main-thread scripting `< 2 ms/frame` (`60fps` locked) and outbound socket buffers bounded (`<= 512 KiB` per client; slow tabs drop intermediate cosmetic progress ticks while never dropping terminal `CHECKPOINTED`, `STUCK`, `COMPLETED`, or `FAILED` transitions).
   - Server sends RFC 6455 `c.Ping(ctx)` every `10 s` (`5 s` Pong deadline); the SPA top bar displays live WebSocket RTT latency (`e.g., 0.3 ms loopback`).

### SPEC-11-WS-003: Multiplexed Downstream Event Topics & Viewport-Scoped Subscriptions

| Topic | Coalesce Rate | Payload Contract Streamed Live to Angular 22 `SignalStore` |
| :--- | :--- | :--- |
| `system.health` | `1 Hz` + instant on state change | Win32 Job Object total RAM (`used_mb / 8192`), per-process RAM (`leviathan.exe`, `leviathan-engine.exe`, `postgres.exe`, `temporal.exe`), RTX 3050 sequential CUDA lease (`used_vram_mb / effective_cap_mb`), `obs64.exe` (`1500 MB` VRAM yield) & `FL64.exe` (`2`-thread yield) active flags, connector circuit-breaker lamps, and WebSocket RTT. |
| `jobs.progress` | `30 Hz` coalesced + instant transitions | `job_id`, `job_kind`, `state` (`QUEUED`, `RUNNING`, `PAUSED`, `CHECKPOINTED`, `REPAIRING`, `COMPLETED`, `FAILED`), `items_done`, `items_total`, `percent_complete`, `phase_label`, `throughput_per_sec`, `eta_seconds`, `checkpoint_seq`, `fencing_token`, `heartbeat_age_ms`, `is_stuck`, and `repair_hint_en`. |
| `percolator.live` | Instant (`< 400 ms` from publish) | Real-time *Percolator* observer cascade completions (`SPEC-09-PERC-002`): newly published or updated WordPress post / XenForo thread / XenForo resource, canonical numeric-ID URL, automatic `Written -> Published` Ledger match notice (including retitled-slug matches), `0–100` Content Rank Score, AIO Readiness score, and `LSI` `L0` visibility latency. |
| `coverage.ledger` | Instant on delta | Google-Search-Console–style counts & row deltas across `Published`, `Written`, `Planned`, `Not Indexed (28d)`, `Not Found (42d)`, `Expired`, rolling 60d `not_indexed_ratio` (`> 30%` throttle flag), Support-Round buckets (`Active R1`, `8w Holding`, `Graduated Top-7`, `Active R2`, `Retired`), Google Core Update freeze status, and Topic-Group priority (`Normal` vs. `Low`). |
| `aio.telemetry` | On eval / batch delta | Corpus & per-URL AI Overview Readiness breakdown: single-page Query Fan-Out facet coverage %, GEO verifiable stat & primary-source attribution density, above-the-fold `40–60`w `DeBERTa-SQuAD2` survival rate, `[nosnippet]` hygiene status, and 30d anti-template structural entropy. |
| `graph.watchlist` | View-subscribed (`SUBSCRIBE_VIEW`) | Streamed only while `/graphs` or `/coverage` is active: Active Pillar/Sibling Cannibalization Watchlist alerts, Stranded-PageRank Link Rescue opportunities, `HDBSCAN*` cluster summary points, and `GLiNER` entity neighborhood slices. |
| `plugins.models` | Instant on change | Active `LSI` `L0` + `L1..Ln` segment counts/sizes, 7 neural model slots (`SHA-256`, active lease ref-counts, shadow re-index progress), `wazero` WASM Engine Plugins & discovered Claude Check Skill Plugins (`p50/p99 ms`, fault count, circuit-breaker state). |

---

## 3. Angular 22 Zoneless Signals SPA Architecture & Strict Code Discipline (`ui/`)

### SPEC-11-SPA-001: Angular 22 (June 2026+) Zoneless, Default-`OnPush` & TypeScript 6 Contract
1. **Zoneless & Default `OnPush` Reactivity (`0` `zone.js`):**
   - Bootstraps with `provideZonelessChangeDetection()`, `provideRouter(CONSOLE_ROUTES, withComponentInputBinding())`, and Angular 22's built-in default `ChangeDetectionStrategy.OnPush`.
   - `ChangeDetectionStrategy.Eager` (Angular 22's legacy check-always escape hatch) is **mechanically banned** across `ui/` by ESLint and `leviathan-gate.exe`.
   - Services use Angular 22's root `@Service()` decorator and `inject()`; heavy analytical dependencies (`echarts` WebGL/Canvas renderers) load strictly on route entry via Angular 22 `injectAsync()` + lazy `loadComponent` routes so initial shell JS stays `< 180 KB` gzipped and renders in `< 120 ms`.
2. **Strict TypeScript & Geometry Compliance (`strict-language-rules` & `strict-modular-monolith`):**
   - Enforces `"strict": true`, `"noImplicitAny": true`, `"noUncheckedIndexedAccess": true`, `"exactOptionalPropertyTypes": true`, `"noImplicitOverride": true`, and `"strictTemplates": true` (`0` `any`, `0` `!` non-null assertions, `0` `as unknown as T` casts, `0` linter suppressions).
   - Every component splits cleanly into `.ts`, `.html`, and `.scss` files (`<= 400` lines/file, `<= 80` chars/line, `<= 60` lines/function).
   - Feature slices under `ui/src/app/features/<slice>/` (`overview`, `jobs`, `coverage`, `performance`, `lsi-inspector`, `aio-readiness`, `graphs`, `system`) are strictly isolated (`0` cross-feature imports; shared pure state lives exclusively in `ui/src/app/core/store/` and dumb presentational primitives in `ui/src/app/shared/`).

### SPEC-11-SPA-002: `@ngrx/signals` `SignalStore` Single Source of Truth & Virtualized `60k+` Lists
1. **Immutable SignalStore State Tree (`~6 KB`, `0` RxJS Subscription Leaks):**
   - `ConsoleSignalStore` (`signalStore({ providedIn: 'root' }, withState(...), withComputed(...), withMethods(...))`) owns normalized entity maps (`jobsById`, `recentPercolatorDocs`, `coverageSummary`, `lsiInspectionResult`, `systemHealth`, `lastAppliedSeqId`, `connectionState`, `privacyMasked`).
   - Incoming WebSocket frames batch inside a single `requestAnimationFrame`-aligned `patchState` commit so simultaneous bursts across `20` jobs trigger at most one fine-grained signal graph propagation per `16.6 ms` display frame.
2. **Bounded Browser RAM (`<= 220 MB`) & `60,000+` Corpus Virtualization:**
   - Every table or log feed capable of exceeding `100` rows (`Corpus Coverage`, `LSI Search Inspector`, `Cannibalization Watchlist`, `Job Event Trail`) MUST use `@angular/cdk/scrolling` (`cdk-virtual-scroll-viewport` with fixed `itemSize` and `track` by immutable numeric/UUID key) keeping live DOM node counts $O(V_{vis}) \le 60$ rows regardless of whether the site holds `60,000` or `500,000` threads.

---

## 4. Design System: Material 3 Expressive + Kraken.com × BBC GEL × GOV.UK ("Designed for Noobs")

### SPEC-11-UX-001: Visual Tokens, Beginner Clarity & `@angular/aria` Accessibility
1. **Color Architecture (Kraken.com Precision Dark Default + 1-Click GOV.UK High-Contrast Light):**
   - **Kraken Obsidian Dark (Default):** Canvas `#0B0E17`, Elevated Surface `#131722`, Interactive Card `#1A2030`, Hairline Border `#232A3B`, Primary Text `#F3F5F9`, Muted Text `#9BA4B5`, Kraken Electric Indigo Accent `#5741D9` / `#7B61FF`, Healthy/Indexed Emerald `#00C896`, Holding/Throttle Amber `#FFB020`, Stuck/Blocker Coral `#FF4D6A`.
   - **GOV.UK High-Contrast Light:** Canvas `#F3F2F1`, Card `#FFFFFF`, Border `#B1B4B6`, Ink `#0B0C0B`, Focus Ring `#FFDD00` (`3px` high-visibility keyboard outline), exceeding WCAG 2.2 AA (`>= 7:1` body contrast).
2. **BBC GEL Typography × GOV.UK "One Clear Status Per Card" Rule:**
   - Top-level cards lead with plain, human numbers and status sentences (*"Engine Healthy — Watching WordPress & XenForo Live (Last Check 9s Ago)"*, *"2 Background Jobs Running — 0 Stuck Jobs"*, *"68,412 Pages Indexed in LSI (0.8 ms Search Speed)"*) rather than raw internal struct names.
3. **Mandatory 100% Plain-English Beginner Tooltips (`@angular/aria` Accessible):**
   - Every metric label, column header, status pill, Support-Round state (`Holding`, `Graduated`, `Retired`), AIO score, PageRank value, RAM/VRAM bar, and ECharts series header wraps a `<lev-help-tip>` primitive built on production `@angular/aria` (`aria-describedby`, keyboard `Focus` + `Escape` dismissible, `0` layout shift) rendering a **1–2 sentence jargon-free explanation**: (Sentence 1) what this number means in plain English, and (Sentence 2) what healthy looks like or what to tell **Claude Code Desktop** if attention is needed.

### SPEC-11-UX-002: OBS Studio 60fps Capture & Dual-Layer Streamer Privacy Mode
1. Smooth GPU-composited CSS transforms (`transform` / `opacity` only on progress bars; `0` layout-thrashing width reflows) keep browser composition `< 1.5 ms/frame` so OBS Studio (`obs64.exe`) captures **Leviathan Console** cleanly at 60fps with zero tearing.
2. Toggling **Streamer Privacy Mode (`ON`)** sends `CMD_PRIVACY_MODE_SET` over the WebSocket: `mod_shell` masks workspace domains, canonical URLs (`https://[workspace]/threads/thread-76365/`), raw GSC queries (`[query-a8f2]`), and connector endpoints *before* frames leave Go, and Angular pipes immediately mask already-cached store strings in `< 1 ms` (`0` accidental secret/domain leaks on live streams).

---

## 5. Eight Zero-Reload SPA Views of Leviathan Console (Google Search Console Layout)

A persistent left navigation rail (`Overview`, `Live Jobs & Checkpoints`, `Indexing & Ledger Coverage`, `Search Performance`, `LSI URL & Query Inspector`, `AI Overview Readiness`, `Knowledge & Link Graphs`, `Engine & Plugins Health`) and persistent **Top System Bar** (`Engine Status Pill`, `RAM <= 8192 MB Meter`, `VRAM Lease & OBS/DAW Yield Pill`, `Active/Stuck Job Badge`, `Streamer Privacy Shield`, `Theme Switch`, and **`Shut Down Engine`** button) frame eight client-routed views:

### SPEC-11-VIEW-001: View 1 (`/overview`) — Console Overview (GSC-Style Executive Pulse)
- **Four Hero Pulse Cards:** (1) *Search Clicks & Impressions* (`90d`/`28d` sparkline with `today - 3d` GSC data-lag badge), (2) *Corpus & `LSI` Indexing Coverage* (`Indexed` vs. `28d Not Indexed` + `< 2 ms` `LSI` latency badge), (3) *AI Overview (AIO/GEO) Citation Readiness* (`0–100` corpus median + Fan-Out coverage trend), and (4) *Active & Stuck Jobs* (`Running`, `Paused`, `Checkpointed`, `Stuck` with 1-click jump to repair).
- **Live *Percolator* Real-Time Publish Stream:** Scrolling live feed showing articles, threads, and XenForo resources detected within seconds of publication, their automatic `Written -> Published` Ledger match status, and instant `0–100` Rank & AIO scores.

### SPEC-11-VIEW-002: View 2 (`/jobs`) — Live Jobs, Resumable Checkpoints & Stuck-Job Monitor
- Displays every active, paused, checkpointed, repairing, recently completed, and DLQ job with `30 Hz` smooth GPU-transform progress bars (`%`, `items_done / items_total`, `phase_label`, `items/sec`, `ETA`), live `checkpoint_seq` + `fencing_token` + `heartbeat_age_ms` badges, and instant WebSocket **Pause**, **Resume**, and **Repair** buttons.
- **Stuck-Job & DLQ Spotlight Banner:** Whenever `Watchdog` detects a stalled heartbeat (`> 15 s` local / `> 45 s` external HTTP) or poison payload, pins a coral alert card at the top with `repair_hint_en` and a 1-click **Repair & Fence Stale Worker** button.

### SPEC-11-VIEW-003: View 3 (`/coverage`) — Corpus Indexing & PG19 Ledger Coverage (GSC Page Indexing Equivalent)
- **GSC-Style Two-Bucket Stacked Trend + Filterable Virtual Table (`60,000+` rows):**
  - *Ledger Lifecycle Tabs:* `Published`, `Written (Watching for Publish)`, `Planned (<48h Active)`, `Not Indexed (28d 0 Impressions)`, `Not Found (>42d)`, and `Expired Plans`. Displays a prominent amber **Scaled-Content Auto-Throttle Banner** whenever rolling 60-day `Not Indexed` exceeds `30%` (`"Autopilot throttled to <= 2 slots until indexation recovers"`).
  - *Support-Round & Link-Velocity State Tabs:* `Active (Round 1)`, `8-Week Holding`, `Graduated (Top 7)`, `Active (Round 2)`, and `Retired`, showing each page's `7d` (`<= 1`) and `30d` (`<= 4`) link velocity, exact `earliest_next_eligible_date`, Topic-Group priority (`Normal` / `Low`), and an active **Google Core Update Freeze** badge whenever graduations/retirements are paused (`SPEC-08-SAGA-002`).

### SPEC-11-VIEW-004: View 4 (`/performance`) — Search & Engagement Performance (GSC Performance Equivalent)
- Lazy-loaded **Apache ECharts** interactive time-series comparing Windsor `GSC` + `Bing` `Clicks`, `Impressions`, `CTR`, and `Impression-Weighted Position` alongside `GA4` `Engaged Dwell Seconds` and **Clickbait Bounce-Divergence** warnings (`high CTR lift + low GA4 dwell`), filterable by CMS (`WordPress` vs. `XenForo Threads` vs. `XenForo Resources`) and Topic Group in memory (`0` page reload).

### SPEC-11-VIEW-005: View 5 (`/lsi-inspector`) — `LSI` URL & Query Inspection Bar (GSC URL Inspection Equivalent)
- Instant read-only search/URL bar querying C++23 `LSI` (`< 2.0 ms` round-trip) to inspect how the engine understands any URL or test query: canonical numeric-ID URL unification, logged-out `HTTP 200` link-target health, indexed content across zones `Z0..Z7` (including **aggregated `Z5: INBOUND_ANCHOR` phrases** pointing to that page), top-10 `1024-d` `ScaNN`/HNSW + `ColBERTv2` semantic neighbors, `0–100` Content Rank Score with GPU `TreeSHAP` waterfall drivers, and extracted `GLiNER` `(Subject, Predicate, Object)` facts.

### SPEC-11-VIEW-006: View 6 (`/aio-readiness`) — AI Overview (AIO / GEO / AISEO) Citation Readiness Report
- Visualizes all five `SPEC-10-AIO-001..005` diagnostic pillars across published and tracked pages:
  1. **Query Fan-Out Sub-Query Coverage Heatmap** (showing covered vs. missing implied sub-questions per topic cluster and flagging any multi-page fan-out overlap risk).
  2. **GEO Quantitative & Named-Source Corroboration Meter** (verifiable stats/units + plain-words primary-source attributions vs. keyword-stuffing KL penalty).
  3. **Above-the-Fold `40–60`w Answer & `DeBERTa-SQuAD2` Span Survival Gauge** + `[nosnippet]`/`data-nosnippet` safety check.
  4. **30-Day Anti-Template Variety Radar** (word-count spread across `740–850`, `2` vs. `3` `H2` balance, opening-style rotation, and `Qwen2.5-1.5B` burstiness health).

### SPEC-11-VIEW-007: View 7 (`/graphs`) — Knowledge Graph, Link Graph & Cannibalization Watchlist
- Lazy-loaded **Apache ECharts** (`echarts-gl` / Canvas progressive rendering capped at `<= 2,500` visible viewport nodes with cluster level-of-detail zoom) displaying:
  - **2D `HDBSCAN*` + `c-TF-IDF` Topic Cluster Map** (equal visibility across all WordPress categories and XenForo sub-forums).
  - **Interactive `GLiNER` Entity & Personalized PageRank Link Hub Explorer** + **Stranded-PageRank Link Rescue** table (high-authority threads/posts missing links to cluster hubs).
  - **Active Pillar & Sibling Cannibalization Watchlist** (highlighting newly published posts or automated news threads colliding $\ge 0.85$ cosine with existing pillars, annotated with SERP `"Discussions and Forums"` vs. editorial modality guidance).

### SPEC-11-VIEW-008: View 8 (`/system`) — Engine, `LSI` Segments, Models & Unified Plugins Health
- Read-only operational dashboard showing:
  - **Win32 Job Object `<= 8192 MB` Memory Breakdown** (`leviathan-engine.exe` `LSI` `L0` + `L1..Ln` `mmap` segments, `postgres.exe`, `leviathan.exe`, `temporal.exe`), `.cache/` `< 2 GB` reaper status, and RTX 3050 VRAM lease + `obs64.exe` / `FL64.exe` coexistence yield indicators.
  - **7-Slot Neural Model Status** (`embedding`, `sparse_colbert`, `reranker`, `entity_ner`, `nli`, `extractive_qa`, `causal_lm`: active model name, format, verified `SHA-256` prefix, active lease count, and shadow re-index progress if an embedding swap was initiated in Claude Code chat).
  - **Unified Plugins Health Table** (all active `wazero` WASM Engine Plugins and auto-discovered Claude Code Check Skill Plugins `skills/checks/*/SKILL.md` with execution `p50/p99 ms`, fault counters, and 3-fault circuit-breaker status lamps).

---

## 6. Boundary Edge-Case, Failure-Mode & STRIDE Threat Matrix

### SPEC-11-EDGE-001: Mandatory WebSocket, SPA, Accessibility & Security Failure Coverage

| ID | Edge Case / Failure Mode | STRIDE | Deterministic Recovery & Proof |
| :--- | :--- | :--- | :--- |
| `E01` | Daemon restarts or laptop wakes from sleep while SPA tab is open | D | `ConsoleSocketService` reconnects with jittered backoff and sends `RESUME_STREAM(last_seq_id)`, replaying missed NATS deltas or `SNAPSHOT_INIT` with `0` page reload. |
| `E02` | External website in another browser tab attempts `new WebSocket("ws://127.0.0.1:7777/ws/console")` | S, T, E | `coder/websocket` `OriginPatterns` + `Host` check + single-use DPAPI `X-Leviathan-Ticket` reject upgrade with `HTTP 403` (`CSWSH` blocked). |
| `E03` | `60,000`-doc batch emits `50,000` progress events in `1` second | D | Server `30 Hz` (`33 ms`) per-job coalescer + SPA `requestAnimationFrame` `patchState` batching keep CPU `< 2 ms/frame` and `60fps` smooth. |
| `E04` | User clicks `Pause` twice rapidly or while Claude CLI already paused the job | T, R | `idempotency_key` + `expected_fencing_token` make `JOB_PAUSE` idempotent; server returns clean `CMD_ACK` reflecting current `PAUSED` state. |
| `E05` | Scraped thread title or SERP query contains `<script>alert(1)</script>` HTML | T, E | Angular 22 template text interpolation escapes DOM strings by default; `DomSanitizer.bypassSecurityTrust*` and `innerHTML` on untrusted fields are banned by ESLint. |
| `E06` | User clicks **Shut Down Engine** while `3` background jobs are `RUNNING` | D | Button enters `"Checkpointing & Stopping..."` spinner until `EVT_SHUTDOWN_SEALED` confirms all `3` jobs flushed `CHECKPOINTED` cursors, then renders clean offline card. |
| `E07` | `0`-document brand-new workspace before Claude configures connectors | D | All 8 views render calm zero-state GOV.UK guidance cards (*"Run `/setup-leviathan` in Claude Code Desktop to connect WordPress, XenForo, Windsor & DataForSEO"*); `0` empty-chart NaN errors. |
| `E08` | Backgrounded browser tab throttles JS timers, causing outbound WS queue growth | D | Per-client send ring capped at `512 KiB`; intermediate `30 Hz` ticks coalesce while terminal state frames force `SNAPSHOT_INIT` resync on tab wake. |
| `E09` | Streamer toggles **Streamer Privacy Mode** live on OBS Studio mid-crawl | I | Server flips `privacy_masked = true` on WebSocket stream immediately and Angular pipes redact all in-memory URLs/domains/queries in `< 16 ms`. |
| `E10` | User navigates across all `8` SPA routes repeatedly over an 8-hour session | D | Angular 22 `DestroyRef` / route `EnvironmentInjector` disposes ECharts WebGL/Canvas instances on route exit (`0` detached DOM/canvas memory leaks, verified in Playwright heap soak). |

---

## 7. CycloneDX v1.7 SBOM Impact & Measurable Definition of Done

### SPEC-11-DOD-001: Verification Criteria for `SPEC-11`
1. **CycloneDX v1.7 SBOM & License Compliance:** `[github.com/coder/websocket](https://github.com/coder/websocket)` (`ISC`), `@angular/core` / `@angular/router` / `@angular/cdk` / `@angular/aria` / `@angular/material` v22 (`MIT`), `@ngrx/signals` (`MIT`), and `echarts` (`Apache-2.0`) register pinned `SHA-256` integrity hashes under `SPEC-00-SBOM-001` (`0` Wails packages, `0` rich-text editor bloat, `0` `GPL`/`AGPL` packages, `0` Critical/High/KEV CVEs).
2. **Complete WebSocket, Zero-Reload SPA & Google-Search-Console Parity:** `specs/11-angular22-websocket-spa-leviathan-console.md` specifies **Leviathan Console**'s strict observability-only scope, `coder/websocket` CSWSH-hardened handshake + `resume_from_seq` gap-free replay + `30 Hz` coalescing, Angular 22 Zoneless default-`OnPush` + `@ngrx/signals` + `@angular/aria` + lazy ECharts architecture, 100% plain-English beginner tooltips, OBS Streamer Privacy Mode, Open/Shut Down (`0 MB` idle) parity, all 8 SPA views, and the 10-row STRIDE matrix.
3. **Encoding, Privacy & 18-Skill DPAPI Gate:** Encoded as UTF-8 without BOM with Unix `LF` (`\n`) line endings (`0` `CRLF`), `0` private/banned terms, and verified `PASS` across all 6 builder skills and all 12 in-session subagent reviewers on both `pre-commit` and `pre-push`.
