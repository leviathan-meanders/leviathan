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

1. **Stage 1 — Governance, Skills & Language Configs:** Lock `AGENTS.md`, 6
   builder skills, 10 independent subagent reviewer skills, and strict
   project linter/compiler configs before writing specs or code.
2. **Stage 2 — Researched Specifications (`specs/01`–`specs/09`):** Research
   and complete all architecture, schema, C++/CUDA ML, math, CMS, UI, chaos,
   and gate specs before writing a single line of application logic.
3. **Stage 3 — Modular Monolith Implementation:** Write clean-room code
   strictly traceable to requirement IDs in `specs/`.
4. **Stage 4 — Hard-Blocking Quality Gates (Every Commit, Push & Release):**
   - **10-Subagent DPAPI Jury:** `leviathan-gate` signed 10/10 `PASS` receipt.
   - **Meta Infer (`infer run --fail-on-issue`):** `0` memory, null, bounds
     (`InferBO`), leak, or concurrency (`RacerD` / `Pulse`) findings.
   - **Meta JiTTest (`jittest`):** Differential pre-change (`BASE`) vs.
     post-change (`CANDIDATE`) test execution with signed receipts.
   - **LLVM/Clang Sanitizers & Fuzzers:** `ASan` (`-fsanitize=address`),
     `UBSan` (`-fsanitize=undefined`), `TSan` (`-fsanitize=thread`),
     `libFuzzer` (`-fsanitize=fuzzer`), and Go `-race` (`0` faults).
   - **Test, Mutation, Benchmark & Chaos Floors:** `100%` test pass rate,
     `>= 95%` line/branch coverage, `>= 95%` mutation kill rate, Google
     Benchmark non-regression (`0 allocs/op` hot paths), `NDCG@10 >= 0.95`
     retrieval benchmark, WebView2 CDP E2E, and Chaos Suite (`>= 99.9%`
     zero-crash availability).

## 3. Simultaneous Dual-CMS Parity: WordPress & XenForo

- **Active Together (Multi-Connector Workspaces):** Connect **WordPress (REST
  API v2)** and **XenForo 2.x (REST API)** simultaneously in the same
  workspace via concurrent read-only (`GET` only) connectors.
- **Unified Corpus & Cross-CMS Graph:** Both platforms share one 1024-d vector
  index, anti-cannibalization space, Search Console property, and PageRank
  link graph with equal ranking across all categories and sub-forums (zero
  node quarantining, zero merge/redirect queues, zero remote writes).
- **Dual-Output Snippet Rendering:** Gates validate canonical rendered HTML
  and export side-by-side WordPress Gutenberg/HTML and XenForo 2.x BBCode
  (`[nosnippet]` / `<span data-nosnippet>`).

## 4. High-Performance Native Stack, 8 GB RAM, OBS/DAW & `>= 99.9%` HA

- **Desktop, Gin API & MCP Host (`Go 1.24+`):** Native Windows `Wails`
  (Edge WebView2) mounting an in-memory **Gin** REST/SSE router onto Wails
  `AssetServer` and doubling as a headless `stdio` MCP server. Zero Python.
- **Messaging & Durable Workflows:** Embedded **NATS JetStream** (`<= 64 MB`
  RAM) + demand-started single-binary **Temporal** (`<= 180 MB` RAM).
- **All-Core `C++23` + `Abseil` + `MISRA` + `CUDA` Engine (`engine_cpp/`):**
  - Uses 100% of CPU cores by default (`GOMAXPROCS`, `std::jthread` pool,
    `AVX2` SIMD, `alignas(64)`) under Google Standards (`-fno-exceptions`,
    `-fno-rtti`, `absl::StatusOr`, `absl::Mutex` `-Wthread-safety`), MISRA
    C++:2023 safety rules, and Google Benchmark verification.
  - Native C++23 12-family SEO/patent gates, snippet parsers, BPE/WordPiece
    tokenizers, TPE Bayesian tuning (Optuna replacement), HDBSCAN + SIMD
    c-TF-IDF (BERTopic), LinUCB/Thompson bandits, and NSGA-II Pareto solver.
  - Links prebuilt `onnxruntime-gpu`, `ggml-cuda` (`llama.cpp`), and CUDA
    `libxgboost` plus custom CUDA kernels for 1024-d `ColBERTv2` MaxSim, CSR
    Personalized PageRank, and Residual MLP online backprop (**0–100 Content
    Rank Score**).
  - Standardizes on **1024-d** models (`Qwen3-Embedding-0.6B`,
    `Qwen3-Reranker-0.6B`, `BGE-M3`) plus `DeBERTa-v3-NLI`,
    `DeBERTa-v3-SQuAD2`, `GLiNER-medium`, and `Qwen2.5-1.5B` GGUF.
- **Database & Knowledge Graph:** Demand-started portable Windows
  `PostgreSQL 19 + Apache AGE + pgvector` (`halfvec(1024)`, `shared_buffers =
  256MB`) behind `mod_graph/ports.GraphPort`.
- **Noob-Friendly Dashboard & Universal Job Control (`Angular 22`):**
  - Zoneless Signals, `OnPush`, strict TypeScript, Material 3 Expressive,
    Kraken x BBC GEL x GOV.UK design, Apache ECharts, and 100% plain-English
    beginner tooltips.
  - Every job displays live progress bars (`%`, items, phase, ETA, state)
    with **Pause**, **Resume**, and **Repair** controls.
- **Battle-Tested `>= 99.9%` Resilience:** Ubiquitous idempotence
  (`idempotency_key` + monotonic `fencing_token`), atomic checkpointing,
  automatic startup resume of unfinished jobs, watchdog deadlock/stuck-job
  auto-repair, and deterministic chaos testing (`0` crashes).
- **8 GB System RAM, OBS Studio & DAW Coexistence:**
  - Total active app RAM `<= 1.9 GB`; sequential CUDA leases `<= 3.8 GB` VRAM
    with `< 2 ms` kernel slicing.
  - Wails window supports instant **OBS Window Capture**
    (`ContentProtectionEnabled: false`, Streamer Privacy Mode) and dynamically
    reserves `>= 1500 MB` VRAM + 2 CPU threads when `obs64.exe` or `FL64.exe`
    runs. All children bind to a Win32 Job Object (`KILL_ON_JOB_CLOSE`) at
    `BELOW_NORMAL_PRIORITY_CLASS` (`0%` idle footprint when closed).
  - Unified `./.cache/` jail with **7-day auto-pruning** and `< 2 GB` cap.

## 5. Strict Code Geometry & Zero-Suppression Rules

- **Non-Markdown Geometry:** `<= 400` physical lines/file, `<= 80` UTF-8
  chars/line, `<= 60` lines/function, UTF-8 without BOM, Unix `LF` (`\n`).
- **Zero Bypass Law:** `//nolint`, `NOLINT`, `NOLINTNEXTLINE`,
  `#pragma warning(suppress`, `no_sanitize`, `@SuppressLint`,
  `eslint-disable`, `@ts-ignore`, `@ts-expect-error`, and `--no-verify` are
  forbidden.

## 6. Strict Modular Monolith Boundaries

- **Seven Bounded Modules:** `mod_shell`, `mod_corpus`, `mod_graph`,
  `mod_discover`, `mod_gate`, `mod_learn`, and `mod_telemetry`.
- **Encapsulation:** Expose ONLY `ports`; hide implementations in `internal/`;
  wire only in `cmd/leviathan`; 1 exclusive PG19 schema per module (`0`
  cross-schema SQL joins); stateless OS-portable `engine_cpp/` (`0` DB links).

## 7. Mandatory Skills Architecture

### Builder Skills (Must Load All 6 Before Writing Specs or Code)
- `.opencode/skills/strict-language-rules/SKILL.md`
- `.opencode/skills/strict-modular-monolith/SKILL.md`
- `.opencode/skills/google-standards/SKILL.md`
- `.opencode/skills/misra-safety-rules/SKILL.md`
- `.opencode/skills/google-benchmark/SKILL.md`
- `.opencode/skills/ultra-low-latency/SKILL.md`

### Independent Subagent Jury Skills (10 Isolated Subagent Processes)
1. `.opencode/skills/subagent-code-quality/SKILL.md`
2. `.opencode/skills/subagent-performance/SKILL.md`
3. `.opencode/skills/subagent-defects/SKILL.md`
4. `.opencode/skills/subagent-red-team/SKILL.md`
5. `.opencode/skills/subagent-clean-room/SKILL.md`
6. `.opencode/skills/subagent-regression/SKILL.md`
7. `.opencode/skills/subagent-architecture/SKILL.md`
8. `.opencode/skills/subagent-maintainability/SKILL.md`
9. `.opencode/skills/subagent-race-conditions/SKILL.md`
10. `.opencode/skills/subagent-high-availability/SKILL.md`
