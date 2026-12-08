# SPEC-01: Architecture Decision Records (ADRs 001-012)

Status: Approved (Stage 2 Architecture Baseline - Pre-Code)
License: Apache License 2.0
Parent Charter: `SPEC-00`
Traceability Prefix: `SPEC-01-*`

---

## SPEC-01-ADR-001: Go 1.24+ Wails Desktop, In-Memory Gin & Stdio MCP Host

- **Context:** Leviathan must serve non-technical Windows 11 desktop users and
  AI agents (OpenCode, Claude, Gemini, Codex, Antigravity) without Docker,
  browser tabs, or external network listeners (`0` `0.0.0.0` bindings).
- **Decision:** Compile a single Go 1.24+ host (`leviathan.exe`,
  `GOMEMLIMIT=420MiB`, `GOMAXPROCS=runtime.NumCPU()`) embedding Wails (native
  Edge WebView2, `0 MB` bundled Chromium), mounting an in-memory **Gin**
  router onto Wails `AssetServer` middleware (`/api/v1/*` REST + SSE, plus
  optional authenticated `127.0.0.1` loopback access), and exposing a headless
  `stdio` Model Context Protocol (`leviathan.exe mcp`) server sharing the same
  module `ports` and fenced topic-slot leases.
- **Consequences:** Incremental builds stay `< 5s`; GUI views, Gin SSE streams,
  and MCP agents execute against one strongly typed in-process boundary.

## SPEC-01-ADR-002: Split-Folder Engine vs. DPAPI Vault & `< 2 GB` Cache Jail

- **Context:** Upgrades must never overwrite user databases, models, mods, or
  learned weights, and caches must respect a `50 GB` free SSD budget.
- **Decision:**
  1. **Replaceable Engine (`./`):** Stateless binaries, Angular 22 assets,
     portable runtimes (`runtime/pgsql`, `runtime/temporal`, `runtime/native`),
     and `./.cache/` (7-day reaper; LRU eviction from `1800 MB` down to
     `1400 MB`; hard `< 2 GB` ceiling).
  2. **Permanent Vault (`../leviathan-vault/`):** Stores `pgdata/`,
     `jetstream/`, `temporal/`, `models/`, `mods/`, `backups/`,
     `policy/skills.lock`, and secrets protected via Windows DPAPI
     (`CryptProtectData`, CurrentUser scope, immediate buffer zeroization).
  3. **Pre-Migration Backup:** Schema upgrades automatically run `pg_dump -Fc`
     into `../leviathan-vault/backups/` before executing forward-only
     transactional (`BEGIN; ... COMMIT;`) SQL migrations.
- **Consequences:** Replacing `./` upgrades Leviathan cleanly with zero data
  loss and zero Windows Registry writes.

## SPEC-01-ADR-003: Embedded NATS JetStream Bus & Single-Binary Temporal

- **Context:** Modules need sub-millisecond decoupled pub/sub for live job
  progress bars while multi-step sync, GPU, and learning pipelines require
  durable crash-resumable workflows within an 8 GB RAM machine budget.
- **Decision:**
  1. **Embedded NATS JetStream:** Run NATS Server in-process inside
     `leviathan.exe` (`JetStreamMaxMemory = 64 MB`, file store inside
     `../leviathan-vault/jetstream/`, `127.0.0.1` loopback only) carrying
     versioned subjects (`leviathan.<mod>.v1.*`) and Gin SSE job telemetry.
  2. **Portable Temporal:** Demand-start `temporal.exe server start-dev
     --headless` (`127.0.0.1` loopback, vault state in
     `../leviathan-vault/temporal/`, `history.cacheMaxSize = 16`,
     `GOMEMLIMIT = 180MiB`) only while Leviathan runs. Workflow definitions
     remain 100% deterministic; activities call module `ports` idempotently.
- **Consequences:** Microsecond event backpressure pairs with durable saga
  recovery inside `<= 244 MB` combined messaging and workflow memory.

## SPEC-01-ADR-004: All-Core C++23, Abseil, MISRA & CUDA Engine (Zero Python)

- **Context:** Python's GIL, interpreter overhead, and `~5 GB` PyTorch wheels
  violate ultra-low-latency, safety, and disk constraints.
- **Decision:** Ban Python (`0` `.py` files in repo). Build an OS-portable
  compute worker (`leviathan-engine.exe` from `engine_cpp/`) compiled under
  `-std=c++23 -fno-exceptions -fno-rtti -Wall -Wextra -Wconversion
  -Wsign-conversion -Wshadow -Wthread-safety -Werror`:
  1. **Google Standards & Abseil:** `absl::StatusOr<T>` (`[[nodiscard]]`),
     `absl::Mutex` with `ABSL_GUARDED_BY` / `ABSL_ACQUIRED_BEFORE` compile-time
     lock proofs, `absl::Span`, and cache-local `absl::FixedArray`,
     `absl::InlinedVector`, and `absl::flat_hash_map`.
  2. **MISRA C++:2023 & Zero-Alloc Arenas:** `<cstdint>` fixed-width integers,
     bounded loops (`kMaxIterations`), `0` recursion/`goto`/raw `new`,
     `alignas(64)` worker slots, `std::jthread` pool using 100% of logical CPU
     cores by default, `AVX2` SIMD SoA buffers, and a fixed `<= 480 MB` host
     arena (`0` hot-path heap allocations; read-only `mmap` /
     `CreateFileMappingW` model weights).
  3. **Native ML & Prebuilt C/CUDA Runtimes:** Native C++23 12-family checks,
     HTML/BBCode snippet parsers, BPE/WordPiece/Unigram tokenizers, TPE
     Bayesian autotuner, HDBSCAN + SIMD `c-TF-IDF`, LinUCB/Thompson bandits,
     and NSGA-II; linked with prebuilt `onnxruntime-gpu` (DirectML fallback),
     `ggml-cuda` (`llama.cpp`), and CUDA `libxgboost`, plus custom CUDA kernels
     for 1024-d `ColBERTv2` MaxSim, CSR PageRank `SpMV`, and 3-layer Residual
     MLP online AdamW backprop.
- **Consequences:** Mechanical gates finish in `< 15 ms` at `0 allocs/op`
  (Google Benchmark verified), and CMake build caches stay `< 250 MB`.

## SPEC-01-ADR-005: 8 GB RAM Envelope, Time-Sliced CUDA & OBS/DAW Coexistence

- **Context:** Workstations include 8 GB RAM / 6 GB GPU machines running OBS
  Studio (`obs64.exe`) at 60fps or FL Studio (`FL64.exe`) real-time ASIO.
- **Decision:**
  1. **8 GB System RAM Ceiling:** Cap active Leviathan processes at
     `<= 1900 MB` total RAM (`<= 1784 MB` nominal), preserving `> 3.3 GB` free
     headroom alongside Windows 11.
  2. **Sequential Time-Sliced CUDA Leases:** Permit one GPU stage lease at a
     time (`base_cap = 3800 MB`) over `cudaMallocHost` pinned ring buffers and
     `cudaStreamNonBlocking` streams, slicing kernel launches to `< 2 ms` per
     dispatch and synchronizing `cudaEvent` prior to buffer reuse or teardown.
  3. **OBS Window Capture & Dynamic OBS/DAW Yielding:** Configure Wails with
     `ContentProtectionEnabled: false`, stable window title `"Leviathan"`, DWM
     hardware composition, and UI **Streamer Privacy Mode** secret masking.
     When `obs64.exe` runs, clamp `effective_vram = min(3800 MB, free_vram -
     1500 MB)` for OBS D3D11/NVENC; when `obs64.exe` or `FL64.exe` runs,
     reserve 2 logical CPU threads. Bind all child processes to a Win32 Job
     Object (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`) at
     `BELOW_NORMAL_PRIORITY_CLASS`.
- **Consequences:** Instant OBS Window Capture with zero black screens, zero
  dropped 60fps frames, zero ASIO audio glitches, and `0%` idle footprint.

## SPEC-01-ADR-006: Portable PostgreSQL 19, pgvector & Apache AGE GraphPort

- **Context:** PostgreSQL 19 (Nov 2026) introduces default `lz4` TOAST
  compression and `REPACK (CONCURRENTLY)`, while SQL/PGQ deferred to PG 20 and
  Windows `age.dll` builds can lag point releases.
- **Decision:** Demand-start portable PostgreSQL 19 (`127.0.0.1` loopback,
  `shared_buffers = 256MB`, `work_mem = 16MB`) with `pgvector` (`halfvec(1024)`
  HNSW; `O(N log N)` build, `O(log N)` query). Isolate all Knowledge Graph and
  Topic-Sensitive Personalized PageRank logic behind `mod_graph/ports.GraphPort`
  with parameterized `ag_catalog.cypher(...)` when PG19 `age.dll` is loaded and
  an identical native PG19 `graph.vertices` / `graph.edges` + CUDA/C++23 CSR
  `SpMV` driver (`O(k * (V + E))`, `k <= 50`) as automatic fallback.
- **Consequences:** `60,000+` 1024-d vectors fit `< 400 MB` disk with zero
  Docker dependency and zero Cypher leakage across modules.

## SPEC-01-ADR-007: Seven-Schema Monolith & WP-Style Zero-Hardcoding Hook Bus

- **Context:** Maintainability demands strict module boundaries while users and
  AI agents require WordPress-style runtime extensibility without code edits.
- **Decision:**
  1. Partition `modules/` into seven acyclic modules (`mod_shell`,
     `mod_corpus`, `mod_graph`, `mod_discover`, `mod_gate`, `mod_learn`,
     `mod_telemetry`), each owning one exclusive PG19 schema (`0` cross-schema
     `JOIN`/FK/reads; `ports`-only exports; wired solely in `cmd/leviathan`).
  2. Enforce `SPEC-00-EXT-001` (zero hardcoded thresholds, weights, prompts,
     checks, CMS rules, or model filenames). Expose typed **Actions
     (`DoAction`) & Filters (`ApplyFilters`)** (`O(H)` atomic RCU snapshot
     dispatch, `< 50 us`, `0 allocs/op`) and capability-sandboxed
     `../leviathan-vault/mods/` manifests (`<= 16 MB`, `<= 5 ms` filter budget,
     3-fault circuit breaker, tamper-evident audit log, 1-click rollback).
- **Consequences:** GUI users and MCP agents extend and steer Leviathan safely
  without violating modular monolith encapsulation.

## SPEC-01-ADR-008: Simultaneous Read-Only WordPress & XenForo Parity

- **Context:** Hybrid domains operate WordPress editorial sites and XenForo 2.x
  forums concurrently inside one workspace.
- **Decision:** Run concurrent, strictly read-only (`GET`-only; `0` remote
  publish/edit/merge/redirect/delete endpoints) **WordPress REST API v2** and
  **XenForo 2.x REST API** connectors in `mod_corpus`, normalizing items into
  canonical `CorpusDocument` DTOs with identical ranking eligibility across all
  categories and sub-forums. Evaluate gates on canonical rendered HTML and
  export side-by-side WordPress Gutenberg/HTML and XenForo 2.x BBCode
  (`[nosnippet]` / `<span data-nosnippet>`).
- **Consequences:** Shared 1024-d anti-cannibalization, cross-CMS PageRank link
  equity, and mathematical certainty that remote sites are never mutated.

## SPEC-01-ADR-009: LM Studio-Style Seven-Slot Model Manager & Disk Uninstall

- **Context:** Users need GUI/MCP model hot-swapping and safe on-disk deletion
  of unused models to reclaim SSD space without racing in-flight inference.
- **Decision:** Resolve all seven neural slots (`embedding`, `reranker`,
  `sparse_colbert`, `nli`, `extractive_qa`, `entity_ner`, `causal_lm`) via
  `../leviathan-vault/models/registry.json` (`ONNX`, `GGUF`, `SafeTensors`
  only; `SHA-256` verified; `0` `pickle`). Default 1024-d retrieval pairs
  `Qwen3-Embedding-0.6B`, `BGE-M3` (dynamic in-VRAM 1024-d ColBERT MaxSim on
  top-50 candidates only), and `Qwen3-Reranker-0.6B` (`NDCG@10 >= 0.95`).
  Model removal advances a monotonic `fencing_token`, drains `active_leases ==
  0` under `absl::Mutex` + `cudaEventSynchronize`, closes `mmap`/CUDA handles,
  deletes model files from disk, updates CycloneDX AI/ML-BOM, and runs shadow
  HNSW re-indexing when embedding models change.
- **Consequences:** Crash-free hot-swapping and immediate SSD space recovery.

## SPEC-01-ADR-010: Angular 22 Glass-Box UI & Universal Job Control Center

- **Context:** Beginners need calm simplicity while power users and AI agents
  need 100% visibility into every job, check, mod, and autotuner decision.
- **Decision:** Build the UI in Angular 22 (zoneless Signals, `OnPush`, strict
  TS) using Material 3 Expressive, Kraken x BBC GEL x GOV.UK layout rules,
  Apache ECharts, a clean-slate Setup Wizard, and 1-2 sentence plain-English
  beginner tooltips on 100% of metrics and inputs. Combine the top-level
  **0-100 Content Rank Score** with a **Universal Job Control Center** (live
  `%`, `items_done / items_total`, phase, ETA, state: `QUEUED`, `RUNNING`,
  `PAUSED`, `CHECKPOINTED`, `REPAIRING`, `COMPLETED`, `FAILED`, plus **Pause**,
  **Resume**, and **Repair** buttons) and a **Glass-Box Engine Room** exposing
  every NATS event, Temporal step, hook/mod, SHAP weight, TPE trial, and arena.
- **Consequences:** Effortless noob UX backed by total glass-box transparency.

## SPEC-01-ADR-011: >= 99.9% Zero-Crash HA, Fencing, Watchdog & Chaos Suite

- **Context:** Multi-hour indexing and GPU jobs must survive power loss, worker
  crashes, transient HTTP/DB drops, and lock contention without corruption.
- **Decision:** Require `idempotency_key` + monotonic `fencing_token` checks
  (`FOR UPDATE SKIP LOCKED` / optimistic version guards) across all PG19
  mutations, slot leases, and atomic `shell.job_checkpoints`. Auto-resume
  interrupted `RUNNING` / `CHECKPOINTED` jobs on startup, supervise
  `leviathan-engine.exe` with transparent restart, run a **Watchdog Deadlock &
  Stuck-Job Healer** that fences expired heartbeats and rolls back partial
  chunks, and verify every stateful workflow via offline **Chaos Tests**.
- **Consequences:** Battle-tested `>= 99.9%` zero-crash availability and
  self-healing job continuity.

## SPEC-01-ADR-012: Zero-CLI 18-Skill DPAPI Gate, Infer, JiTTest & Sanitizers

- **Context:** Spawning headless Node/Bun agent CLIs hogs gigabytes of RAM, yet
  enterprise C++23/CUDA/Go code requires strict formal and dynamic proof.
- **Decision:** Use native 64-hex Git SHA-256 trees and spawn `0` headless
  agent CLIs: execute all 12 subagent reviews in-session and verify 18/18 skill
  receipts via `< 15 MB` Windows DPAPI `gate.key` HMAC-SHA256 signatures.
  Hard-block every commit, push, and release on **Meta Infer** (`Pulse`,
  `RacerD`, `InferBO`), **Meta JiTTest** differential pre-change (`BASE`) vs.
  post-change (`CANDIDATE`) test execution, Clang `ASan`/`UBSan`/`TSan`/
  `libFuzzer`, Go `-race`, `100%` test pass rate, `>= 95%` coverage & mutation
  kill rate, Google Benchmark non-regression, CycloneDX v1.7 SBOM/ML-BOM/CBOM
  zero-CVE checks, and targeted OpenEvolve runs on hot-path compute kernels.
- **Consequences:** Enterprise-grade defect and supply-chain prevention with
  zero background RAM bloat.

---

## SPEC-01-BUDGET-001: 8 GB RAM, 6 GB VRAM & 60k+ Corpus Complexity Budgets

| Subsystem | Budget Cap | 60k+ Corpus Complexity |
| :--- | :--- | :--- |
| WebView2 (Angular 22) | `<= 260 MB` RAM | `O(V_vis)` virtual DOM |
| `leviathan.exe` (Go/Gin) | `<= 420 MB` RAM | `O(1)` RCU hook lookup |
| Embedded NATS JetStream | `<= 64 MB` RAM | `O(1)` stream fan-out |
| Portable `temporal.exe` | `<= 180 MB` RAM | `O(S)` active shards |
| Portable PG19 + AGE | `<= 380 MB` RAM | `O(log N)` HNSW (<400MB) |
| `leviathan-engine.exe` | `<= 480 MB` RAM | `O(T)` SIMD; `mmap` |
| Sequential CUDA Lease | `<= 3800 MB` VRAM | `< 2 ms`; `1.5 GB` OBS |
| **Total Active App** | **`<= 1784 MB` RAM** | **Fits 8 GB RAM PC** |

---

## SPEC-01-EDGE-001: Boundary Edge-Case, Failure-Mode & STRIDE Threat Matrix

| ID | Boundary Scenario / Failure | STRIDE | Architectural Mitigation |
| :--- | :--- | :--- | :--- |
| E1 | 0-doc / 1-doc cold-start boot | D | Safe priors; `0` NaN/div-0 |
| E2 | PG19 `age.dll` absent on boot | D | Native CSR `GraphPort` |
| E3 | `obs64.exe` starts mid-CUDA | D | Clamp VRAM (`free - 1500 MB`) |
| E4 | `leviathan-engine.exe` crash | D, T | Job Object + fenced replay |
| E5 | Concurrent Pause + Repair | T, R | Monotonic `fencing_token` |
| E6 | Hostile WP/XF HTML or BBCode | S, T, E | `libFuzzer` + XSS/prompt |
| E7 | Model deleted while leased | D, T | Wait until `leases == 0` |
| E8 | Mod exceeds `5 ms` or faults | D, E | 3-fault breaker + rollback |
| E9 | Cache dir exceeds `1800 MB` | D | Reaper prunes LRU to `1400 MB` |
| E10 | Secret in UI stream or log | I | DPAPI + Streamer Privacy Mode |

---

## SPEC-01-DOD-001: SBOM/CBOM Impact & Measurable Definition of Done

1. **CycloneDX v1.7 SBOM / ML-BOM / CBOM Traceability:** Every runtime, library,
   model slot, and cryptographic primitive (`DPAPI`, `TLS 1.3`, `AES-256-GCM`,
   `ChaCha20-Poly1305`, `HMAC-SHA256`, `SHA-256`, `Ed25519`) selected in ADRs
   001-012 registers under `SPEC-00-SBOM-001` with `0` Critical/High/KEV CVEs.
2. **Geometry & Zero Hardcoding:** `specs/01-architecture-decision-records.md`
   is UTF-8 (no BOM), `LF`-only, `<= 400` lines, and `<= 80` chars/line, with
   greppable `SPEC-01-*` IDs and data-driven registry boundaries throughout.
3. **18-Skill DPAPI Gate:** Verified `PASS` across all 6 builder skills and 12
   in-session subagent reviewers on both `pre-commit` and `pre-push`.
