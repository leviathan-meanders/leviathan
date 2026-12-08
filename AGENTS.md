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
    `temporal/`, `models/`, `mods/`, DPAPI keys, `.env`, backups, and
    `policy/skills.lock`.
- **Git Object Format:** This repository uses **Git SHA-256** (64-hex object
  and tree hashes). All tooling and receipts MUST expect 64-hex hashes.

## 2. Enterprise SDLC Four-Stage Order & Hard-Blocking Gates

1. **Stage 1 — Governance, 18 Skills & Early Skill-Firing Hooks:** Lock
   `AGENTS.md`, 6 builder skills, 12 subagent reviewer skills, strict linter
   configs, and early Git hook skill attestation before writing specs/code.
2. **Stage 2 — Enterprise SDLC/SBOM Charter & Researched Specs (`specs/00`–
   `specs/11`):** Lock SDLC/SBOM rules first, then author researched specs
   with embedded Edge-Case & STRIDE matrices (reviewed by independent
   subagents, including `subagent-spec-review`) before docs or code exist.
3. **Stage 3 — Clean-Room Modular Monolith Implementation:** Build strictly
   from approved `SPEC-*` IDs with zero hardcoding anywhere.
4. **Stage 4 — Full Hard-Blocking Enterprise Gate (Commit, Push & Release):**
   - **100% Skill Execution Proof:** All 6 builder skills + 12 independent
     subagent DPAPI-signed `PASS` receipts (zero skipped skills allowed).
   - **Supply-Chain & AppSec:** CycloneDX v1.7 SBOM + AI/ML-BOM + CBOM, OSV /
     CVE scan (`0` Critical/High/KEV), `100%` Apache-2.0 license compliance,
     Gitleaks secret scan, OWASP ASVS v5.0 / LLM-MCP Top 10, SLSA provenance.
   - **Formal & Dynamic C++/Go Analysis:** Meta Infer (`--fail-on-issue`),
     Meta JiTTest differential pre/post execution, LLVM `ASan`, `UBSan`,
     `TSan`, `libFuzzer`, and Go `-race` (`0` findings).
   - **Test, Mutation, Benchmark & Chaos Floors:** `100%` passing tests,
     `>= 95%` line/branch coverage, `>= 95%` mutation kill rate, Google
     Benchmark (`0 allocs/op` hot paths), `NDCG@10 >= 0.95`, WebView2 CDP E2E,
     and Chaos Suite (`>= 99.9%` zero-crash high availability).

## 3. Simultaneous Dual-CMS, WP-Style Mods & LM Studio Model Manager

- **Simultaneous WordPress + XenForo:** Connect WordPress (REST API v2) and
  XenForo 2.x (REST API) concurrently (`GET` read-only) in one workspace with
  shared 1024-d vectors, cross-CMS PageRank, equal category/sub-forum ranking,
  and dual WordPress Gutenberg/HTML + XenForo BBCode (`[nosnippet]`) exports.
- **WordPress-Style Extensibility (Zero Hardcoding Anywhere):** Every check,
  threshold, weight, prompt, stage, connector, exporter, UI widget, and
  autotuner bound registers via a typed **Actions & Filters Hook Bus + Mod
  Registry (`mods/`)** so GUI users and MCP/Gin AI agents can inspect, build
  capability-sandboxed mods, run analysis, and steer the autotuner safely.
- **LM Studio-Style Model Manager:** Hot-swap embedding, reranker, ColBERT,
  NLI, QA, NER, and causal ONNX/GGUF/SafeTensors models in GUI/MCP, and
  **uninstall/delete removed models from disk** (`../leviathan-vault/models/`)
  after fenced lease release to reclaim SSD space (queuing background
  re-indexing automatically when embedding models change).

## 4. Native Stack, Glass-Box Dashboard, 8 GB RAM & OBS/DAW Safety

- **Host, Bus & Workflows (`Go 1.24+`):** Native Windows `Wails` + in-memory
  `Gin` REST/SSE + `stdio` MCP server + Embedded `NATS JetStream` (`<= 64 MB`)
  + single-binary `Temporal` (`<= 180 MB`). Zero Python anywhere.
- **All-Core `C++23` + `Abseil` + `MISRA` + `CUDA` Engine (`engine_cpp/`):**
  - 100% logical cores by default (`std::jthread`, `AVX2`, `alignas(64)`)
    under Google Standards (`-fno-exceptions`, `-fno-rtti`, `absl::StatusOr`,
    `absl::Mutex` `-Wthread-safety`), MISRA C++:2023, and Google Benchmark.
  - Native C++23 12-family gates, snippet parsers, tokenizers, TPE autotuner,
    HDBSCAN + SIMD c-TF-IDF (BERTopic), LinUCB/Thompson bandits, NSGA-II,
    `onnxruntime-gpu`, `ggml-cuda`, CUDA `libxgboost`, and custom CUDA
    ColBERTv2 1024-d MaxSim, CSR PageRank, and Residual MLP (**0–100 Score**).
  - Default swappable 1024-d lineup: `Qwen3-Embedding-0.6B`,
    `Qwen3-Reranker-0.6B`, `BGE-M3`, `DeBERTa-v3-NLI`, `DeBERTa-v3-SQuAD2`,
    `GLiNER-medium`, and `Qwen2.5-1.5B` GGUF.
- **Database & Graph:** Portable `PostgreSQL 19 + Apache AGE + pgvector`
  (`halfvec(1024)`, `shared_buffers = 256MB`, `127.0.0.1`) behind `GraphPort`.
- **Glass-Box Dashboard & Job Control (`Angular 22`):** Zoneless Signals,
  `OnPush`, strict TypeScript, M3 Expressive, Kraken x BBC GEL x GOV.UK,
  ECharts, 100% beginner tooltips, full Engine Room telemetry, and universal
  progress bars with **Pause**, **Resume**, and **Repair** + idempotent
  auto-resume.
- **8 GB RAM, OBS & DAW Safety:** Active app RAM `<= 1.9 GB`; sequential CUDA
  leases `<= 3.8 GB` (`< 2 ms` slices); OBS Window Capture ready + `>= 1.5 GB`
  VRAM & 2-thread reserve when `obs64.exe` / `FL64.exe` runs; Win32 Job Object
  (`KILL_ON_JOB_CLOSE`, `BELOW_NORMAL_PRIORITY_CLASS`); 7-day `< 2 GB` cache.

## 5. Strict Geometry, Zero-Suppression & Modular Monolith Walls

- **Non-Markdown Geometry:** `<= 400` lines/file, `<= 80` chars/line, `<= 60`
  lines/function, UTF-8 no BOM, Unix `LF` (`\n`), and zero suppressions
  (`//nolint`, `NOLINT`, `NOLINTNEXTLINE`, `#pragma warning(suppress`,
  `no_sanitize`, `@SuppressLint`, `eslint-disable`, `@ts-ignore`,
  `@ts-expect-error`, and `--no-verify` are forbidden).
- **Seven Bounded Modules:** `mod_shell`, `mod_corpus`, `mod_graph`,
  `mod_discover`, `mod_gate`, `mod_learn`, `mod_telemetry` (`ports` only;
  1 PG19 schema per module; `0` cross-schema SQL joins; stateless `engine_cpp`).

## 6. Mandatory 18-Skill Architecture (100% Required on Commit/Push/Release)

- **6 Builder Skills (`.opencode/skills/<name>/SKILL.md`):**
  `strict-language-rules`, `strict-modular-monolith`, `google-standards`,
  `misra-safety-rules`, `google-benchmark`, `ultra-low-latency`.
- **12 Independent Subagent Jury Skills (`.opencode/skills/<name>/SKILL.md`):**
  `subagent-code-quality`, `subagent-performance`, `subagent-defects`,
  `subagent-red-team`, `subagent-clean-room`, `subagent-regression`,
  `subagent-architecture`, `subagent-maintainability`,
  `subagent-race-conditions`, `subagent-high-availability`,
  `subagent-spec-review`, `subagent-security-review`.
