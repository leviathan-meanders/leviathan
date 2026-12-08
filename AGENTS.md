# AGENTS.md — Leviathan Authoritative Engineering Constitution

This file is the single authoritative contract for all AI agents (OpenCode,
Claude Code, Gemini CLI, Codex CLI, and Antigravity) working in this
repository. Every agent MUST read and obey these rules without exception.

## 1. Public Open-Source Identity & Privacy Boundary

- **License:** Apache License 2.0 public desktop software product.
- **Zero Private Leaks:** Never include personal usernames, private domains,
  real API keys, or machine-specific user paths in code, tests, docs, or
  commit messages. All site setups happen in the desktop Setup Wizard.
- **Portable Split-Folder Layout:**
  - `./` holds the replaceable engine (`Go`, `C++23`, `CUDA`, `Angular 22`),
    portable runtimes (`pgsql`, `temporal`, `native`), and `./.cache/`.
  - `../leviathan-vault/` (outside Git) holds `pgdata/`, `jetstream/`,
    `temporal/`, quantized models, DPAPI keys, `.env`, backups, and
    `policy/skills.lock`.
- **Git Object Format:** This repository uses **Git SHA-256** (64-hex object
  and tree hashes). All tooling and receipts MUST expect 64-hex hashes.

## 2. Mandatory Four-Stage Build Order (Never Skip Ahead)

1. **Stage 1 — Governance, Skills & Language Configs:** Lock `AGENTS.md`,
   builder coding skills, 8 independent subagent reviewer skills, and strict
   project linter/compiler configs before writing specs or code.
2. **Stage 2 — Researched Specifications (`specs/01`–`specs/09`):** Research
   and complete all architecture, schema, C++/CUDA ML, math, CMS, UI, and
   gate specs before writing a single line of application logic.
3. **Stage 3 — Modular Monolith Implementation:** Write clean-room code
   strictly traceable to requirement IDs in `specs/`.
4. **Stage 4 — Hard-Blocking Quality Gates:** Every commit, push, and release
   hard-blocks on `leviathan-gate`, 8-subagent DPAPI-signed receipts, `100%`
   test pass rate, `>= 95%` line and branch coverage, `>= 95%` mutation kill
   rate, Google Benchmark non-regression, CDP E2E suites, Meta Infer
   (`infer run --fail-on-issue`, `0` findings), Meta JiTTest (`0` unproved
   regressions), and LLVM sanitizers/fuzzers (`-fno-sanitize-recover=all`:
   ASan, UBSan, TSan, `libFuzzer`) plus Go `-race`.

## 3. Simultaneous Dual-CMS Parity: WordPress & XenForo

- **Active Together (Multi-Connector Workspaces):** A single workspace can
  connect **WordPress (REST API v2)** and **XenForo 2.x (REST API)** at the
  exact same time via concurrent read-only CMS connectors.
- **Unified Corpus & Cross-CMS Graph:** WordPress posts/pages and XenForo
  threads share one 1024-d vector index, anti-cannibalization space, Search
  Console property, and PageRank link graph without topic collisions.
- **Strictly Read-Only Connectors:** Connectors fetch content and metadata
  read-only (`GET` only). Agents and app code MUST NEVER auto-publish, edit,
  merge, redirect, or delete remote CMS content.
- **Equal Taxonomy Treatment:** Every WordPress category/post-type and every
  XenForo forum/sub-forum receives identical ranking eligibility. Never
  quarantine nodes or build thread-merge/consolidation audit queues.
- **Dual-Output Snippet Rendering:** All syntactic and neural snippet gates
  validate canonical rendered HTML, while every finished draft exports both
  WordPress Gutenberg/HTML markup and XenForo 2.x BBCode (`[nosnippet]` /
  `<span data-nosnippet>`).

## 4. High-Performance Stack, 8 GB RAM Budget & All-Core Compute

- **Desktop, Gin API & MCP Host (`Go 1.24+`):** Native Windows `Wails`
  (Edge WebView2) binary mounting an in-memory **Gin** HTTP/SSE router onto
  Wails `AssetServer` middleware and doubling as a headless `stdio` MCP
  server (`leviathan.exe mcp`). Zero Python anywhere in the stack.
- **Messaging & Durable Workflows:**
  - **Embedded NATS JetStream:** Runs in-process inside `leviathan.exe`
    (`<= 64 MB` RAM cap, vault file store) for decoupled module events, C++
    engine work queues, and live Gin SSE UI telemetry.
  - **Temporal Workflows:** Demand-started single portable binary
    (`temporal.exe server start-dev --headless`, tuned history cache
    `<= 180 MB` RAM) orchestrating durable sync, GPU, and learning sagas.
- **Native Multicore `C++23` + `CUDA` Engine (`engine_cpp/`):**
  - Uses **100% of logical CPU cores by default** (`GOMAXPROCS = NumCPU()`,
    C++23 `std::jthread` work-stealing pool = `hardware_concurrency()`,
    `AVX2` SIMD, and async `cudaStream_t`).
  - Executes 12-family SEO/patent checks, snippet parsers, HDBSCAN/BERTopic,
    Contextual Bandits (LinUCB/Thompson), native C++23 TPE Bayesian
    hyperparameter tuning (Optuna-equivalent), and NSGA-II Pareto optimization.
  - Links prebuilt C/CUDA runtimes (`onnxruntime-gpu` w/ DirectML fallback,
    `ggml-cuda` `llama.cpp`, `libxgboost` CUDA) plus custom CUDA kernels for
    1024-d `ColBERTv2` MaxSim, CSR Personalized PageRank, and Residual MLP
    online gradient descent (`NDCG@10 >= 0.95` internal benchmark; **0–100
    Content Rank Score**).
  - Standardizes on **1024-d** models (`Qwen3-Embedding-0.6B`,
    `Qwen3-Reranker-0.6B`, `BGE-M3`) plus `DeBERTa-v3-NLI`,
    `DeBERTa-v3-SQuAD2`, `GLiNER-medium`, and `Qwen2.5-1.5B` GGUF.
- **Google Standards, MISRA Safety & Benchmarks:** Mandatory Google Go/C++
  Standards (`-fno-exceptions`, `-fno-rtti`), Google Abseil (`abseil-cpp`:
  `absl::StatusOr<T>`, `absl::Mutex` + Clang `-Wthread-safety` lock proofs,
  cache-local containers), MISRA C++:2023 compliance, Google Benchmark gates
  (`0 allocs/op` hot paths), and ultra-low-latency cache-aligned/SIMD /
  pinned-CUDA design.
- **Database & Knowledge Graph:** Demand-started portable Windows
  `PostgreSQL 19 + Apache AGE + pgvector` (`halfvec(1024)`), tuned for 8 GB
  RAM (`shared_buffers = 256MB`) behind `mod_graph/ports.GraphPort`.
- **Noob-Friendly Dashboard:** `Angular 22` (zoneless Signals, `OnPush`,
  strict TypeScript), Material 3 Expressive, Kraken x BBC GEL x GOV.UK
  design, Apache ECharts, and plain-English tooltips on 100% of controls.
- **8 GB System RAM, 3.8 GB VRAM & DAW Audio Safety:**
  - Total active workstation footprint (OS + UI + Go/Gin/NATS + Temporal +
    PG19 + C++ `mmap` engine) MUST fit inside **8 GB system RAM** (`<= 1.9 GB`
    total app RAM) and `<= 3.8 GB` sequential GPU VRAM leases on a 6 GB GPU.
  - Bind all child processes (`postgres`, `temporal`, `leviathan-engine`,
    subagents) to a Win32 Job Object (`KILL_ON_JOB_CLOSE`) at
    `BELOW_NORMAL_PRIORITY_CLASS` (`0%` CPU/RAM/VRAM when closed).
  - Jail all Go, Angular, and CMake/Ninja caches inside `./.cache/` with
    **7-day auto-pruning** and a hard **< 2 GB** ceiling.
- **OBS Studio & DAW Coexistence:** Wails window configured for instant OBS
  Window Capture discovery (`ContentProtectionEnabled: false`, Streamer
  Privacy Mode) plus dynamic `obs64.exe` / `FL64.exe` VRAM (`>= 1500 MB` OBS
  reserve), `< 2 ms` CUDA kernel slicing, and CPU thread headroom so OBS
  never drops 60fps frames and DAWs never crackle.

## 5. Strict Code Geometry & Zero-Suppression Rules

- **File Geometry (All Non-Markdown Files: Go, C++23, CUDA, TS, HTML, SQL):**
  - Max **400 physical lines** per file (including blanks, comments, tests).
  - Max **80 UTF-8 characters** per line.
  - Max **60 physical lines** per function or method.
  - Encoding: **UTF-8 without BOM**, Unix **`LF` (`\n`)** line endings only.
- **Zero Bypass Law:** Inline suppressions (`//nolint`, `NOLINT`,
  `NOLINTNEXTLINE`, `#pragma warning(suppress`, `no_sanitize`,
  `@SuppressLint`, `eslint-disable`, `@ts-ignore`, `@ts-expect-error`) and
  `--no-verify` are forbidden.

## 6. Strict Modular Monolith Boundaries

- **Domain Modules:** `mod_shell`, `mod_corpus`, `mod_graph`, `mod_discover`,
  `mod_gate`, `mod_learn`, and `mod_telemetry`.
- **Encapsulation:** Every module exposes ONLY its `ports` package and hides
  implementations, Gin handlers, Temporal activities, and NATS subjects in
  `internal/`. Only `cmd/leviathan` wires concrete modules together.
- **Database & Engine Isolation:** One exclusive PG19 schema per module; zero
  cross-schema SQL joins. The C++23/CUDA engine is a stateless compute worker
  communicating via NATS/IPC and never accesses PostgreSQL directly.

## 7. Mandatory Skills Architecture

### Builder Skills (Must Load Before Writing Specs or Code)
- `.opencode/skills/strict-language-rules/SKILL.md`
- `.opencode/skills/strict-modular-monolith/SKILL.md`
- `.opencode/skills/google-standards/SKILL.md`
- `.opencode/skills/misra-safety-rules/SKILL.md`
- `.opencode/skills/google-benchmark/SKILL.md`
- `.opencode/skills/ultra-low-latency/SKILL.md`

### Independent Subagent Jury Skills (Executed Only by Isolated Subagents)
1. `.opencode/skills/subagent-code-quality/SKILL.md`
2. `.opencode/skills/subagent-performance/SKILL.md`
3. `.opencode/skills/subagent-defects/SKILL.md`
4. `.opencode/skills/subagent-red-team/SKILL.md`
5. `.opencode/skills/subagent-clean-room/SKILL.md`
6. `.opencode/skills/subagent-regression/SKILL.md`
7. `.opencode/skills/subagent-architecture/SKILL.md`
8. `.opencode/skills/subagent-maintainability/SKILL.md`
