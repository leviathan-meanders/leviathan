# SPEC-08: Automated Indexing Sagas, Temporal + NATS Backbone, <= 8 GB Lifecycle Daemon, Fenced Checkpointing & Chaos Suite

Status: Approved (Stage 2 High-Availability Runtime, Automated Google-Style Indexing & Lifecycle Contract — Pre-Code)
License: Apache License 2.0
Parent Specs: `SPEC-00` through `SPEC-07` (Extends the 16 GB host / `<= 8192 MB` Win32 Job Object / `127.0.0.1:7777` browser-console baseline ratified by `SPEC-01-ADR-013`)
Owning Module & Orchestration Tier: `modules/mod_shell` (`shell.*` schema, `role_shell`) coordinating Tier 1–4 module `ports` via Embedded NATS JetStream & Portable Headless Temporal
Traceability Prefix: `SPEC-08-*`

---

## 1. 16 GB Workstation / `<= 8 GB` Win32 Job Object Budget & Clean Start/Shutdown Lifecycle

### SPEC-08-LIFE-001: Hard `<= 8192 MB` Win32 Job Object Memory Ceiling & Warm-RAM Allocation
1. **OS-Enforced `<= 8 GB` Total Footprint on 16 GB Windows 11 Workstations:**
   - At startup, `leviathan.exe` creates a single supervisory Win32 Job Object configured with:
     - `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` (guarantees `0` orphan `postgres.exe`, `temporal.exe`, or `leviathan-engine.exe` processes even if `leviathan.exe` terminates abruptly).
     - `JOB_OBJECT_LIMIT_JOB_MEMORY = 8,589,934,592` bytes (`8192 MiB` hard ceiling across ALL Leviathan processes combined; descriptor-configurable down to `2048 MiB`, never exceeding `8192 MiB`).
     - Per-process `JOB_OBJECT_LIMIT_PROCESS_MEMORY` caps: PG19 `<= 1536 MiB`, engine `<= 2048 MiB`, Go/Gin/MCP `<= 640 MiB`, Temporal `<= 320 MiB`.
     - `BELOW_NORMAL_PRIORITY_CLASS` across all background compute and sync workers (`0` audio dropouts or 60fps OBS frame hitches).
   - **Effective-cap guard:** `effective_job_cap = min(8192, max(2048, physical_available_mb - host_reserve_mb))` with `host_reserve_mb >= 4096`, re-evaluated at startup and before any large batch. A Job Object completion port delivers memory-limit notifications; at `7168 MiB` (87.5%) `mod_shell` trims the engine `mmap` cache, pauses low-priority batches, and reserves headroom for PG19/NATS/Temporal. If an allocation still fails, the batch aborts with a typed `ErrJobMemoryPressure` and a checkpoint—never an unhandled OOM.
2. **Warm-RAM Subsystem Partitioning Inside the `<= 8192 MB` Envelope (Nominal Active `~2.2–3.5 GB`):**

| Managed Process / Runtime | Configured Memory Cap | Architectural Speedup Unlocked by `<= 8 GB` App Budget |
| :--- | :--- | :--- |
| Portable `PostgreSQL 19` + `Apache AGE` + `pgvector` | `<= 1536 MB` (`shared_buffers = 1024MB`, `work_mem = 4MB`, `max_connections = 16`, `max_parallel_workers = 2`, `effective_cache_size = 4096MB`) | Keeps `100%` of `60,000+` `halfvec(1024)` HNSW vectors (`~360 MB`), Link Graph edges, and PG19 Ledger B-trees permanently warm in RAM (`< 1.5 ms` queries, `0` SSD page-fault stalls); the Spec-02 worst-case formula bounds concurrency below `1536 MB`. |
| `leviathan-engine.exe` (C++23 / Abseil / MISRA / CUDA) | `<= 2048 MB` fixed host arena + `mmap` weights (`<= 3800 MB` sequential `< 2 ms` CUDA VRAM lease on 6 GB GPU) | Keeps hot `ONNX` / `GGUF` / `SafeTensors` tokenizers, `libxgboost` boosters, `ZSTD_CDict`, and CSR adjacency arrays memory-mapped warm between GPU leases (`obs64.exe` `>= 1500 MB` VRAM & `2`-thread OBS/DAW yield preserved). |
| `leviathan.exe` (Go 1.24+ `Gin` `127.0.0.1:7777` + MCP + Embedded NATS) | `<= 640 MB` (`GOMEMLIMIT = 512MiB`, Embedded NATS `JetStreamMaxMemory = 128MB`) | Serves the Angular 22 **Leviathan Console** in the user's browser, SSE streams, and sub-millisecond Claude Code Desktop MCP tool calls with `0` Wails/WebView2 wrapper overhead. |
| Portable `temporal.exe` (`server start-dev --headless`) | `<= 320 MB` (`GOMEMLIMIT = 256MiB`, `history.cacheMaxSize = 16`) | Durable crash-resumable saga execution persisted to `../leviathan-vault/temporal/state.db`. |
| Safety Headroom Inside Job Object | `~3648 MB` burst margin below `8192 MB` cap | Absorbs large initial `60k+` corpus imports, HDBSCAN* MST builds, and PG19 `REPACK (CONCURRENTLY)` maintenance with `0` OOM faults. |

3. **Host-Level Headroom Proof (16 GB Host):** `>= 8 GiB` stays outside the Job Object for Windows 11 (`<= 3.5 GiB` baseline), the browser console tab (`<= 1.0 GiB`), Claude Code Desktop (`<= 1.5 GiB`), OBS Studio (`<= 1.0 GiB`), and FL Studio (`<= 1.0 GiB`). The effective-cap guard lowers the Job Object below `8192 MiB` whenever host commit would fall under the `4096 MiB` reserve, so OBS/DAW/Claude coexistence is a measured startup gate, not an assumption.

### SPEC-08-LIFE-002: Authenticated Single-Instance Start, Demand-Start & Graceful Shutdown
1. **Single-Instance Named Mutex, ACL & Listener Proof:**
   - `leviathan.exe` creates `Local\LeviathanEngineSingleton_v1` with an explicit DACL restricted to the current user SID, then binds `127.0.0.1:7777` (configurable loopback port in the registered `runtime_ha_v1.json`; `0.0.0.0` hard-blocked). If the mutex exists, the new process performs an authenticated `GET /api/v1/system/identity` nonce handshake and verifies the listener PID's image path and ACP `owner SID` match this installation before opening the Console; a foreign/pre-created mutex or unverifiable listener aborts with `ErrUntrustedInstance` instead of opening an attacker page.
2. **Three Supported Ways to Open / Start Leviathan:**
   - **Interactive Console Launch:** Double-clicking `leviathan.exe` boots the supervised runtime stack, registers a native **Windows System Tray icon** (`Open Leviathan Console`, `Pause All Jobs`, `Resume All Jobs`, `Shut Down Leviathan`), and opens `http://127.0.0.1:7777` in the user's browser.
   - **CLI Daemon Start:** `leviathan.exe start [--open-browser=false]` from terminal or Claude Code Desktop.
   - **Authenticated Headless MCP Demand-Start:** `leviathan.exe mcp` is parent-bound: the MCP host must present a per-install DPAPI-sealed capability token and a consented parent PID. If the daemon is offline, `leviathan.exe` boots headlessly in `< 1.8 s`, attaches the MCP session, and—only when started exclusively by MCP without the user pinning the Tray/Console—runs graceful shutdown after `idle_auto_exit_minutes` (default `15`) of zero MCP requests and zero `RUNNING` jobs. MCP tools use least-privilege grants; destructive tools (`engine.shutdown`, model delete, `learn_rollback_champion`) require a DPAPI-signed confirmation and are rate-limited. **MCP exposes no promote/override tool** (`SPEC-07-TUNE-004`): agent promotion is impossible and any human override remains DPAPI-signed and must pass the same CV/golden-cohort/safety-floor checks pre-activation.
3. **Three Supported Ways to Shut Down Leviathan (`<= 8.0 s` Worst-Case Drain, `<= 3.0 s` Idle):**
   - **Leviathan Console Top-Bar Power Button:** 1-click **Shut Down Engine** (`POST /api/v1/system/shutdown`) guarded by an exact `Host`/`Origin`/`Sec-Fetch-Site` allowlist, a DPAPI-backed `X-Leviathan-CSRF` token, a confirmation dialog, and a per-install rate limit.
   - **Windows System Tray Menu:** Right-click tray icon -> **Shut Down Leviathan**.
   - **Claude Code Desktop / CLI Command:** `leviathan.exe stop` or MCP `engine.shutdown` under the same authenticated-confirmation rule.
   - **Active-job guard:** shutdown is refused (HTTP `409` with a plain-English explanation) while a `RUNNING` job is in a non-cancellable commit window; otherwise cancellation is requested and the drain proceeds.
4. **Deterministic Eight-Step Teardown Sequence (`0` Data Loss):**
   1. Flip `accepting_jobs = false`, reject new MCP mutations, and broadcast `leviathan.shell.v1.shutting_down` over SSE.
   2. Cancel every active Temporal activity context first (bounded `<= 250 ms` per activity), then seal atomic `shell.job_checkpoints` with `state = 'CHECKPOINTED'` and JSONB `cursor_payload`; no step waits on a 45 s external HTTP call.
   3. Drain in-flight `leviathan-engine.exe` IPC requests, `cudaStreamSynchronize` every stream, assert every tracking `cudaEvent` has completed, then release the VRAM lease and close `UnmapViewOfFile` views before terminating the engine.
   4. Stop Temporal worker pollers and send graceful `CTRL_BREAK_EVENT` to `temporal.exe` (WAL checkpointed).
   5. Flush and close Embedded NATS JetStream streams (`../leviathan-vault/jetstream/`).
   6. Execute `pg_ctl -D ../leviathan-vault/pgdata stop -m fast -t 5` (`0` dirty PostgreSQL 19 pages).
   7. Remove the tray icon, release `Local\LeviathanEngineSingleton_v1`, and close the Job Object handle.
   8. Leave `0` processes, `0%` CPU, `0 MB` RAM, and `0 MB` VRAM; if any step exceeds its budget, the supervisor checkpoints first and force-kills only after a second bounded grace period.

---

## 2. Embedded NATS JetStream Backbone & Portable Headless Temporal Engine

### SPEC-08-BUS-001: Authenticated Embedded NATS JetStream & Console SSE Bridge
1. `leviathan.exe` embeds `nats-server/v2` in-process. The default is `DontListen: true` with an in-memory client connection; if loopback is enabled it binds `127.0.0.1` on an ephemeral port with per-install NKey/credentials and least-privilege accounts (`ingest`, `index`, `jobs`, `dlq`, `console`) plus subject ACLs. Anonymous loopback clients are rejected. JetStream uses `MaxMemoryStore: 128 MB`, `MaxFileStore: 1024 MB` under `../leviathan-vault/jetstream/`.
2. **Pre-Provisioned Durable Streams & Explicit Retention:**
   - `LEVIATHAN_INGEST_V1` (`leviathan.corpus.v1.*`, `leviathan.telemetry.v1.*`): WorkQueue, `MaxBytes` per-stream, `72h` duplicate `Nats-Msg-Id` window.
   - `LEVIATHAN_INDEX_V1` (`leviathan.gate.v1.*`, `leviathan.graph.v1.*`, `leviathan.discover.v1.*`, `leviathan.learn.v1.*`): Limits retention, `MaxAge 24h`, bounded `MaxMsgs`, `DuplicateWindow 24h`, `Discard Old`.
   - `LEVIATHAN_JOBS_V1` (`leviathan.shell.v1.job.*`): Limits retention, `MaxAge 10m`, `MaxMsgsPerSubject 256`, `Discard Old`; the `10 Hz` SSE bridge uses ephemeral consumers/in-process fan-out so multiple observers never steal frames and a closed Console does not accumulate history.
   - `LEVIATHAN_DLQ_V1` (`leviathan.dlq.v1.*`): Limits retention, `MaxAge 7d`, bounded `MaxMsgs`/`MaxMsgSize`, `Discard Old`; poisoned payloads are stored as strict typed DTOs with capped untrusted text.
   - Sum of stream `MaxBytes` stays `<= 60%` of `MaxFileStore` so a 10 Hz job-progress burst plus a 429/503 storm cannot starve ingest publishes.

### SPEC-08-BUS-002: Portable Single-Binary Temporal Determinism & Saga Rules
1. `mod_shell` supervises `runtime/temporal/temporal.exe server start-dev --headless --ip 127.0.0.1 --port <ephemeral_or_configured> --db-filename ../leviathan-vault/temporal/state.db` with a per-install authorization token required on the frontend; `--headless` disables Temporal's Node/Web UI because **Leviathan Console** exposes all job and step telemetry natively.
2. **Strict Go Workflow Determinism Invariants (`subagent-high-availability` & `subagent-race-conditions` Enforced):**
   - Workflow functions (`internal/workflows/*.go`) MUST NEVER call `time.Now()`, `time.Sleep()`, `math/rand`, `crypto/rand`, goroutines, channels, `os.*`, `net/http`, `pgx`, or iterate Go `map` values in non-sorted key order. They MUST use `workflow.Now(ctx)`, `workflow.Sleep(ctx, d)`, `workflow.SideEffect`, `workflow.Go`, and `workflow.GetVersion` exclusively.
   - The determinism gate is not a per-file AST scan: the sealed `internal/workflows` package may not import `time`, `os`, `net`, `math/rand`, `crypto/rand`, or `reflect`, and CI runs Temporal `workflowcheck`/type-aware SSA call-graph analysis over the transitive workflow closure plus `WorkflowReplayer` fixtures for every branch.
   - Long-running continuous sagas invoke `workflow.NewContinueAsNewError` after at most `500` history events so history stays `O(1)` (`< 2 MB` per execution).
   - Every activity accepts `(ctx context.Context, req DTO)` with an `IdempotencyKey` (`SHA-256` of `(workflow_id, phase, batch_cursor)`) and `FencingToken`, calls `activity.RecordHeartbeat(ctx, progressDTO)` at least every `2 s`, and mutates only through owned module `ports`.

---

## 3. Google-Search-Inspired Continuous Indexing, Graph, AIO-Signal & Ledger Sagas

**Core Separation Principle:** Like the Google Search Engine's crawling, indexing, and signal-serving backend, `leviathan.exe` runs unattended background sagas that import, canonicalize, embed, link-graph, entity-map, and score every page/thread—**never making editorial writing, pass/fail, or tuning decisions on its own**, and instead keeping warm, millisecond-ready first-party data and PG19 Ledger truth ready for **Claude Code Desktop**.

All numeric thresholds in this section load from the registered descriptor `../leviathan-vault/config/runtime_ha_v1.json` (canonical replacement for the legacy `portable.toml` name) and register typed filters (`runtime.filter.ledger_thresholds`, `runtime.filter.heartbeat_timeouts`, `runtime.filter.cos_match_floor`) on the `mod_shell` RCU Hook Bus; none are compiled literals, and every value is clamped against immutable `safety_floor_json`.

### SPEC-08-SAGA-001: Continuous Crawl-Canonicalize-Embed-Graph-AIO Indexing Pipeline (`CorpusIndexSaga`)
Triggered automatically on startup delta check, scheduled background interval, or after Claude Code Desktop records a newly written/published article:
1. **Step 1 — Read-Only Incremental Crawl & Canonical Numeric-ID URL Unification (`mod_corpus`):**
   - Pulls delta WordPress (`wp_rest_v2`) and XenForo 2.x (`xf_rest_v2`) items (`GET`/`HEAD`-only mechanical transport lock).
   - Applies deterministic **Canonical URL Unification** before storage/count/comparison: strip query and `#fragment`; strip trailing `/latest`, `/unread`, `/post-<n>`, `/page-<n>`, `/reply`; percent-decode for comparison while preserving clean storage; enforce one trailing slash; bind identity to the numeric thread/resource/post ID (`threads/...<id>/` or `resources/...<id>/`) so retitled forum slugs unify without duplicates (`content_sha256` + `XXH3_128bits` skip unchanged bodies in `O(1)`).
   - Distinguishes `in_link_scope = true` (`FORUM_ROOT` / configured link-target prefix) from out-of-scope sibling host/path pages (indexed for anti-cannibalization and duplication coverage only, never surfaced as internal link targets).
2. **Step 2 — DOM/NLP Parsing, `1024-d` Hybrid Embedding & Deduplication Indexing (`mod_corpus` + `engine_cpp`):**
   - Parses HTML/BBCode into `SectionSoA`, `SentenceSoA`, and `TokenSoA`; computes the active-generation embedding (`halfvec(D)`, `D` resolved from `corpus.embedding_generations.vector_dims`/`shell.model_registry` for the active `model_gen_id`, `64 <= D <= 4000`, with `1024` only as the default descriptor) plus `BGE-M3` lexical sparse weights into warm-RAM PG19 HNSW; records 64-bit `SimHash` fingerprints and `XXH3` 5-gram shingle sketches. A shadow-reindex dimension-swap test proves `1024 -> 768` and `1024 -> 1536` indexing without stale-generation contamination.
3. **Step 3 — Entity Extraction, Knowledge Graph & Personalized PageRank Link Graph (`mod_graph`):**
   - Runs `GLiNER` zero-shot entity recognition and syntactic `(Subject, Predicate, Object)` relation extraction across changed sections, updates `Apache AGE` (`leviathan_kg`) / `NATIVE_CSR` vertices and `LINKS_TO` / `MENTIONS` / `BELONGS_TO` edges, recomputes mass-conserving CSR **Topic-Sensitive Personalized PageRank**, and refreshes the **Cannibalization Watchlist** and **Stranded-PageRank Link Rescue** views.
4. **Step 4 — Clustering, AIO/GEO Passage-Readiness Pre-Scoring & Logged-Out Link Health (`mod_discover` + `mod_gate`):**
   - Updates `HDBSCAN*` + `c-TF-IDF` topic clusters, pre-computes per-document **AI Overview (AIO/GEO) Readiness** signals (query fan-out coverage, atomic-fact/statistic density, entity-home consistency, temporal freshness, logged-out `HTTP 200` link health), and streams live coverage counts to **Leviathan Console**.

### SPEC-08-SAGA-002: Automated 7-Step PG19 Ledger Preflight & Support-Round State-Machine Saga (`LedgerMaintenanceSaga`)
Replaces external Google Sheets polling and browser scraping with an ACID PostgreSQL 19 state machine (`corpus.*`, `telemetry.*`, `discover.*`, `shell.*`) executed on telemetry sync and on `/autopilot`, `/fallback`, or `/pillar` preflight:
1. **Publication Detection (Title + Target-Search Dual Match):** Matches `Written` rows against synced `corpus.documents` by normalized title/ID, then by `target_search` + active-generation cosine. The dimension `D` resolves from `corpus.embedding_generations.vector_dims`/`shell.model_registry` for the active `model_gen_id` (not a hardcoded `1024-d`), and vectors are compared as `halfvec(D)` at 768/1024/1536 dimensions. The cosine boundary rejects embeddings with L2 norm `< 1e-8` or any NaN/Inf as a typed `DegenerateEmbedding` routed to `LEVIATHAN_DLQ_V1` (never a silent no-match), and the SQL predicate is NULL-safe (`similarity IS NOT NULL AND similarity >= floor`); a golden table asserts identical SQL/Go verdicts for zero-norm, tiny-norm, negative, NaN, and `+Inf` cases. Retitled matches record `"matched by search/vector, title changed"`; `Written` rows unfound after the descriptor `not_found_days` (default `42`) become `Not found`, freeing `target_search` while retaining the linked page's 30-day link-velocity count.
2. **14-Day Ranking & Link-Velocity Refresh:** Queries Windsor (`GSC`, `Bing`, `GA4`) with explicit `date_from` and `date_to = today - 3 days` (`90d` window, falling back to `28d` if plan-capped, never scaling `28d` figures), sums impressions across canonical URL variants, computes impression-weighted average position only when total impressions `> 0` (otherwise `position_now = NULL`, `Not indexed`), and recounts descriptor windows `7d` and `30d`.
3. **48-Hour Plan Expiry & `"continue autopilot"` Recovery:** Marks `Planned` rows older than the descriptor `plan_expiry_hours` (default `48`) as `Expired plan`, freeing target searches and link quotas immediately, while keeping younger `Planned` rows intact.
4. **28-Day Post-Publish Indexation Audit & Scaled-Content Auto-Throttle:** Evaluates `Published` articles at `>= 28` days; `0` GSC impressions marks `Not indexed`. `not_indexed_ratio = not_indexed / NULLIF(published_in_window, 0)`; a zero denominator sets `workspace_throttle_advisory = false` with reason `"insufficient mature corpus"` (never `0/0`/NaN). A ratio `>` the descriptor `throttle_ratio` (default `0.30`) sets `workspace_throttle_advisory = true` (`max_recommended_slots = 2`) and a Console banner.
5. **Topic-Group Health Priority Rotation:** Recomputes `6+`-week published impression survival per topic group (`>= 5` matured articles with `< 20%` receiving impressions -> `Priority: Low`; auto-restores `Normal` at `>= 20%`), all descriptor-driven.
6. **Google Core Update Transition Freeze Guard:** Maintains `core_update_window` (active rollout or completed `< 14` days ago); while active, freezes Support-Round `Holding -> Graduated / Round 2 / Retired` mutations until `14` days post-completion.
7. **Deterministic Support-Round & Link-Velocity State Machine:** Evaluates `Round 1` (`<= 3` Support articles spaced `>= 14` days -> `8-week Holding`) and post-hold graduation (`position_now <= 7` -> `Graduated`; improvement `>= +3.0` -> `Active, Round 2` for up to `2` more supports -> `Retired`; `< +3.0` -> `Retired`). A `NULL` position or missing impressions routes to a `cannot-evaluate` hold, never `Retired`, and every state exposes `"earliest_next_eligible_date"`. A DB `CHECK`/domain type rejects NaN/Inf.

---

## 4. Universal Fenced Checkpointing, `Pause / Resume / Repair` & Stuck-Job Watchdog Healer

### SPEC-08-HA-001: Formal Job State Machine & Atomic Authenticated Checkpoints
1. Every background saga and Claude-triggered batch registers a row in `shell.jobs` and writes chunk-granular checkpoints into `shell.job_checkpoints` inside the same PG19 transaction as its batch state mutation:
   - **Closed State Set:** `QUEUED`, `RUNNING`, `PAUSED`, `CHECKPOINTED`, `STUCK`, `REPAIRING`, `COMPLETED`, `FAILED`, with one generated enum shared by the PG19 `CHECK` constraint, the Go state machine, and the SSE/Console decoder. Legal edges include `RUNNING -> STUCK -> REPAIRING -> RUNNING`, `FAILED -> REPAIRING`, `PAUSED -> RUNNING`, and `CHECKPOINTED -> RUNNING`. The state-machine test asserts every non-initial state has an inbound edge, every non-terminal state has an outbound edge, `QUEUED` has no inbound edge, and `COMPLETED` has no outbound edge; mutation fixtures cover the state graph.
   - **Initial Fence Grant:** the `QUEUED -> RUNNING` transition atomically allocates `fencing_token = nextval(...)`, initializes `row_version = 0`, `heartbeat_at = clock_timestamp()`, and `started_at` under the same row lock, and delivers the token to the worker in its start DTO. A first-run test proves the worker can present `$5/$6` immediately and that the watchdog can fence a job that dies before its first heartbeat.
   - **Payload Integrity (`cursor_payload` stays JSONB):** `cursor_payload` is schema-validated JSONB (never a compressed opaque blob), bounded to `<= 64 KB` and validated against the phase schema before use. A separate `checkpoint_hmac` (`HMAC-SHA256` over canonical `(job_id, phase, fencing_token, row_version, remaining_digest, cursor_payload)`) is bound to the job lineage; Resume/Repair/StartupRecovery recompute and reject mismatched or oversized payloads before use, and `remaining_digest` is the `SHA-256` of remaining work IDs.
   - **Two-Stage Fenced Write Protocol:** (1) `SELECT fencing_token, row_version, state, pause_requested FROM shell.jobs WHERE job_id = $1 FOR UPDATE`; (2) if `fencing_token != $5` -> `ErrStaleFencingToken` (confirmed zombie, abort); if `fencing_token == $5 AND row_version != $6` -> `ErrOwnCursorReplayed` (the worker's own COMMIT ACK was lost): reload `row_version`, `cursor_payload`, and `remaining_digest`, verify HMAC/schema, and continue idempotently from the already-committed window instead of failing the job. Temporal marks `ErrStaleFencingToken` non-retryable and `ErrOwnCursorReplayed` retryable-with-reload. Worker batch/checkpoint writes require `state IN ('RUNNING','REPAIRING')`; control-plane fence grants (Resume, StartupRecovery) explicitly allow `PAUSED`/`CHECKPOINTED` in the same predicate.
   - **Atomic Fence Grants:** Resume, Repair, Watchdog, and StartupRecovery never do an unguarded `fencing_token + 1`; each performs `UPDATE shell.jobs SET fencing_token = nextval(...), row_version = row_version + 1, heartbeat_at = clock_timestamp(), ... WHERE job_id = $1 AND row_version = $2 RETURNING fencing_token` under a workspace advisory lock, so one token is granted to exactly one owner and the grant itself starts a fresh heartbeat window.
2. **Idempotent `Pause`, `Resume` & `Repair` Semantics (Leviathan Console & Claude Code Chat):**
   - **Pause:** Sets `pause_requested = TRUE`; the active worker finishes the current micro-batch (`< 250 ms`), runs the three-stage VRAM barrier (cancel/drain IPC -> `cudaStreamSynchronize` + `cudaEventQuery` -> release lease and unmap), seals `state = 'PAUSED'`, and halts.
   - **Resume:** A single fenced write atomically sets `pause_requested = FALSE`, `state = 'RUNNING'`, `fencing_token = nextval(...)`, `row_version = row_version + 1`, `heartbeat_at = clock_timestamp()` `WHERE state IN ('PAUSED','CHECKPOINTED') AND row_version = $2`, then continues from `cursor_payload` with `0` re-processed items. A property test toggles Pause/Resume `N` times and asserts monotonic `items_done`, no duplicate processing, and completion.
   - **Repair:** Grants a new fence (with `heartbeat_at = clock_timestamp()`), transitions `FAILED / STUCK -> REPAIRING`, validates model/index `SHA-256`/`CRC32`/HMAC checksums, re-verifies the last uncommitted cursor window idempotently, clears connector/mod breakers after health probes, and resumes `RUNNING`.

### SPEC-08-HA-002: Watchdog Stuck-Job & Deadlock Healer + Crash Auto-Resume (`>= 99.9%` HA)
1. **2-Second Watchdog Loop (`mod_shell/internal/watchdog`):**
   - Scans `shell.jobs WHERE state IN ('RUNNING','STUCK','REPAIRING')` every `2 s`. For `RUNNING`, the healer performs one atomic CAS transaction: `WITH fenced AS (UPDATE shell.jobs SET state='REPAIRING', fencing_token = nextval(...), row_version = row_version + 1, heartbeat_at = clock_timestamp(), stuck_reason = $2 WHERE job_id = $1 AND state = 'RUNNING' AND fencing_token = $3 AND row_version = $4 AND COALESCE(heartbeat_at, started_at, NOW()) < NOW() - ($5 || ' seconds')::interval RETURNING job_id) SELECT ...`; the same transaction verifies checkpoint HMAC/`remaining_digest` and reschedules from the last committed checkpoint, so there is no committed `STUCK` gap and no immediate re-fence. `RowsAffected() == 0` means the worker won the race and no action is taken. `STUCK`/`REPAIRING` rows with stale heartbeats are re-fenced and resumed by the same loop. The `QUEUED -> RUNNING` transition initializes `heartbeat_at = clock_timestamp()` and the initial fence, so a worker that dies before its first heartbeat is still fenced. `StartupRecoveryCoordinator` includes `RUNNING`, `CHECKPOINTED`, `STUCK`, and `REPAIRING` and refreshes `heartbeat_at` on every grant; a CHAOS case kills the host between the STUCK CAS and the repair grant and during REPAIRING, proving no durable limbo state, and a Pause >15 s followed by Resume must not be re-fenced before the first worker heartbeat.
   - **Dual liveness bridge:** activities persist `heartbeat_at` at `<= 5 s` cadence through a fenced lightweight heartbeat upsert (or `shell.job_heartbeats`), so the `15 s` local threshold tolerates `<= 3` missed heartbeats and the `45 s` HTTP threshold tolerates `<= 9` missed heartbeats (5 s cadence). Non-chunkable phases declare `max_step_budget_sec`; a phase that legitimately exceeds it emits explicit progress heartbeats. Three self-heals precede `FAILED` with `repair_hint_en`.
   - Reclaims expired `shell.slot_leases` (`expires_at < NOW()`), supervises `leviathan-engine.exe` (`< 250 ms` restart), and monitors PG19 `pg_stat_activity` for blocked locks (`lock_timeout = '2s'`, `statement_timeout = '30s'`).
2. **Power-Loss & Reboot Startup Auto-Resume:** `StartupRecoveryCoordinator` runs before MCP/HTTP traffic: verifies PG19 WAL, grants a new fence on interrupted `RUNNING`/`CHECKPOINTED` rows, verifies checkpoint HMAC/`remaining_digest`, and resumes from the exact cursor. A TSan-scheduled interleaving test races the healer CAS against worker checkpoints and asserts zero lost transitions.

---

## 5. Offline Chaos Engineering Suite (`>= 99.9%` Zero-Crash Availability Proof)

### SPEC-08-CHAOS-001: Deterministic Fault-Injection Scenarios
`leviathan-gate.exe` (Stage 4) runs an automated offline Chaos Suite against ephemeral local PG19 + Temporal + NATS + `leviathan-engine.exe` instances (`0` live internet calls; mock CMS/Windsor/DFS loopback servers) requiring `100%` recovery, `0` panics/crashes, and `0` corrupted or duplicate PG19 rows. Injection is deterministic: build-tagged (not suppressed) barriers `chaos_before_commit`, `chaos_before_checkpoint_seal`, and `chaos_before_cuda_lease_release` block the worker at an exact statement boundary and are released by the test; `LEVIATHAN_CHAOS_SEED` feeds every RNG, a fake clock replaces wall-clock sleeps, and assertions are invariants (respawn counter, fence delta, `items_done` monotonicity, zero duplicate rows) rather than tight wall-clock deadlines. Timing figures live in Google Benchmark with statistically bounded thresholds.
1. **`CHAOS-01` (`TerminateProcess` Mid-CUDA Batch):** Force-kills `leviathan-engine.exe` mid-embedding/NLI batch; asserts supervisor respawn, VRAM lease release, and exact batch replay via the fence.
2. **`CHAOS-02` (Simulated Power Loss at Doc `31,400 / 60,000`):** Kills the entire Job Object mid-sync; asserts `0` surviving child processes and exact cursor auto-resume with `0` duplicate documents/embeddings.
3. **`CHAOS-03` (Transient PG19 Restart & Lost COMMIT ACK):** Cycles PG19 mid-workflow and drops a COMMIT acknowledgement; asserts `ErrOwnCursorReplayed` reloads and resumes (not `ErrStaleFencingToken`), with `pgxpool` backoff and no lost JetStream events.
4. **`CHAOS-04` (Upstream `429`/`503` Storm + DataForSEO Quota Zero):** Asserts 3-fault connector breaker isolation and a clean `DATAFORSEO -> FALLBACK` switch without crashing or inventing numbers.
5. **`CHAOS-05` (Split-Brain Zombie Worker at Exact Pre-Commit Barrier):** Pauses Worker A at `chaos_before_commit`, grants the fence to Worker B, releases A; asserts the fenced write rejects A and no state regression occurs. A mutation fixture proves the test fails if the fence predicate is removed.
6. **`CHAOS-06` (Job Object Pressure + Simultaneous `obs64.exe` & `FL64.exe`):** Under heavy `60k`-doc indexing, asserts immediate `1500 MB` VRAM yield, `2`-thread CPU park, strict `<= 8192 MB` Job Object compliance, a fault-injected near-limit OOM that aborts with a checkpoint, and full `GOMAXPROCS`/all-core restoration within a bounded time after OBS/DAW exit.

---

## 6. Boundary Edge-Case, Failure-Mode & STRIDE Threat Matrix

### SPEC-08-EDGE-001: Mandatory Runtime, Saga, Lifecycle & Security Failure Coverage

| ID | Edge Case / Failure Mode | STRIDE | Deterministic Recovery & Proof |
| :--- | :--- | :--- | :--- |
| `E01` | User clicks `leviathan.exe` twice or while the MCP daemon is already up | D | ACL-restricted `Local\LeviathanEngineSingleton_v1` + nonce handshake + listener PID/image check opens the verified Console or aborts with `ErrUntrustedInstance`. |
| `E02` | User clicks **Shut Down Engine** during a `60k`-doc embedding job | D, T | Cancels activities, seals `CHECKPOINTED` JSONB checkpoints, drains CUDA safely, stops PG19 within the honest `<= 8.0 s` worst case, and auto-resumes next start. |
| `E03` | Forum thread slug is retitled after `Written` state | T | Numeric-ID URL parser + descriptor-driven target-search/active-generation (`halfvec(D)`) cosine match; zero-norm/NaN embeddings route to DLQ instead of corrupting the ledger. |
| `E04` | `> 30%` of 60-day published articles show `0` 28-day GSC impressions | D | `LedgerMaintenanceSaga` marks `Not indexed`, raises the Console alert, and flags `<= 2`-slot throttle; zero denominators use `NULLIF` and `cannot-evaluate`, never NaN. |
| `E05` | Google Core Update rolls out as a Support page finishes 8w Hold | T, D | `core_update_window` guard postpones `Graduated`/`Retired` until `14` days post-completion. |
| `E06` | Non-deterministic Go code (`time.Now()` / map loop) enters a workflow | T, D | Sealed workflow package import ban + Temporal `workflowcheck`/SSA transitive analysis + `WorkflowReplayer` branch fixtures hard-block commit. |
| `E07` | Poison/corrupt HTML frame crashes an activity `3` times | D | Strict typed DLQ DTO with capped untrusted text, text-only rendering, `repair_hint_en`; sibling batches continue. |
| `E08` | Malicious local page attempts cross-origin `POST /shutdown` or DNS rebinding | S, E | Exact `Host`/`Origin`/`Sec-Fetch-Site` allowlists (null/absent rejected), DPAPI CSRF on every mutating route, CSP/COOP/CORP, bound port only; cross-site requests get `403`. |
| `E09` | Temporal workflow exceeds `500` events during 30-day uptime | D | Mandatory `ContinueAsNew` resets history (`O(1)` memory, `0` bloat). |
| `E10` | Disk free space drops below `2048 MB` before sync or checkpoint | D | Pre-flight disk guard pauses non-critical ingestion, runs the 7-day `< 2 GB` cache reaper, and alerts the Console. |
| `E11` | Stuck external HTTP socket hangs past the descriptor deadline | D | Per-request context deadline + Watchdog CAS fence + connector breaker; no shutdown waits on the socket. |
| `E12` | Combined child processes approach the `8192 MB` Job Object cap | D | Per-process caps + completion-port notifications + `7168 MB` backpressure + `ErrJobMemoryPressure` checkpointed abort; CHAOS-06 injects a near-limit OOM. |
| `E13` | Console/SSE/DLQ/MCP payload leaks domains, tokens, queries, or vault paths | I | DTO-boundary **Streamer Privacy Mode** redaction before DLQ persistence and every SSE/NATS/MCP frame; golden-file test asserts `0` secret substrings escape. |
| `E14` | Local process forges job/audit frames or tampers with checkpoint state | R, T | Authenticated NATS accounts/ACLs (or in-memory `DontListen`), HMAC-bound checkpoints, atomic fence grants, and append-only hash-chained audit evidence. |
| `E15` | Job Object OOM or a runaway child starves PG19/NATS/Temporal | D | Per-process caps, reserved headroom, completion-port notification, `7168 MB` trim, and a checkpointed `ErrJobMemoryPressure` abort; no unhandled OOM. |

---

## 7. CycloneDX v1.7 SBOM / CBOM Impact & Measurable Definition of Done

### SPEC-08-DOD-001: Verification Criteria for `SPEC-08`
1. **CycloneDX v1.7 SBOM & License Compliance:** Embedded `nats-server/v2` (`Apache-2.0`), `nats.go` (`Apache-2.0`), `temporal.exe` & `go.temporal.io/sdk` (`MIT`), `libzstd` (`BSD-3-Clause`), and Win32 Job Object / System Tray syscalls (`golang.org/x/sys/windows`, `BSD-3-Clause`) register pinned `SHA-256` digests under `SPEC-00-SBOM-001` (`0` Critical/High/KEV CVEs, `0` Wails or GPL dependencies).
2. **Complete Lifecycle, Google-Style Indexing Saga & HA Coverage:** Defines the 16 GB host / `<= 8192 MB` Job Object budget with per-process caps and host-headroom proof, clean Start/Demand-Start/Shutdown (`0 MB` idle), authenticated Embedded NATS JetStream + headless Temporal determinism rules, continuous `CorpusIndexSaga` + 7-step `LedgerMaintenanceSaga`, atomic JSONB + HMAC checkpoints (`Pause/Resume/Repair`), closed eight-state job machine, Watchdog Stuck-Job Healer, 6-scenario deterministic Chaos Suite, and the 15-row STRIDE matrix.
3. **Measured Performance & Benchmark Gate:** A DoD benchmark matrix ships named `google/benchmark` targets (`DoNotOptimize`, `ClobberMemory`, `ThreadRange`, `UseManualTime`) and Go `testing.B` targets (`b.ReportAllocs`, `0 allocs/op`, `RunParallel`) for checkpoint seal/restore, `10 Hz` SSE fan-out, watchdog scan, MCP round-trip, shutdown drain, and MCP demand-start, with `p50/p99` gates proven on both an idle and an OBS+FL+Claude-loaded 16 GB host. `GOMAXPROCS = runtime.NumCPU()` and the `std::jthread` 100%-logical-core default are asserted, and CHAOS-06 proves full core restoration after OBS/DAW exit.
4. **Security & Privacy Gate:** Authenticated singleton/console/MCP/control-plane paths, HMAC-bound checkpoints, atomic fence grants, DNS-rebinding/CSRF defenses, DLQ XSS/prompt-injection containment, and DTO-boundary Streamer Privacy Mode redaction for Console/SSE/NATS/DLQ/MCP pass (`0` token/path/secret leaks, `0` forged frames).
5. **Encoding, Privacy & 18-Skill DPAPI Gate:** Encoded as UTF-8 without BOM with Unix `LF` (`\n`) line endings (`0` `CRLF`), `0` private/banned terms, and verified `PASS` across all 6 builder skills and all 12 in-session subagent reviewers on both `pre-commit` and `pre-push`.
