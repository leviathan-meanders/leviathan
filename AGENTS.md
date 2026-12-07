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
  - `./` holds the replaceable application engine, source, and configs.
  - `../leviathan-vault/` (outside Git) holds `pgdata/`, quantized models,
    DPAPI keys, `.env` secrets, backups, and `policy/skills.lock`.
- **Git Object Format:** This repository uses **Git SHA-256** (64-hex object
  and tree hashes). All tooling and receipts MUST expect 64-hex hashes.

## 2. Mandatory Four-Stage Build Order (Never Skip Ahead)

1. **Stage 1 — Governance, Skills & Language Configs:** Lock `AGENTS.md`,
   builder coding skills, 8 independent subagent reviewer skills, and strict
   project linter/compiler configs before writing specs or code.
2. **Stage 2 — Researched Specifications (`specs/01`–`specs/09`):** Research
   and complete all architecture, schema, ML, math, CMS, UI, and gate specs
   before writing a single line of application logic.
3. **Stage 3 — Modular Monolith Implementation:** Write clean-room code
   strictly traceable to requirement IDs in `specs/`.
4. **Stage 4 — Hard-Blocking Quality Gates:** Enforce `leviathan-gate`,
   8-subagent DPAPI-signed receipts, `100%` test pass rate, `>= 95%` line
   and branch coverage, `>= 95%` mutation kill rate, and CDP E2E suites.

## 3. Simultaneous Dual-CMS Parity: WordPress & XenForo

- **Active Together (Multi-Connector Workspaces):** A single workspace can
  connect **WordPress (REST API v2)** and **XenForo 2.x (REST API)** at the
  exact same time (e.g., a WordPress site + a `/community/` XenForo forum on
  one domain, or multiple separate sites) via concurrent CMS connectors.
- **Unified Corpus & Cross-CMS Graph:** WordPress posts/pages and XenForo
  threads share one 1024-d vector index, anti-cannibalization space, Search
  Console property, and PageRank link graph so both platforms pass link
  equity to each other without topic collisions.
- **Strictly Read-Only Connectors:** Connectors fetch posts, threads,
  categories, nodes, and metadata read-only. Agents and app code MUST NEVER
  auto-publish, edit, merge, redirect, or delete remote CMS content.
- **Equal Taxonomy Treatment:** Every WordPress category/post-type and every
  XenForo forum/sub-forum receives identical ranking eligibility. Never
  quarantine nodes or build thread-merge/consolidation audit queues.
- **Dual-Output Snippet Rendering:** All syntactic and neural snippet gates
  validate canonical rendered HTML, while every finished draft exports both
  WordPress Gutenberg/HTML markup and XenForo 2.x BBCode (`[nosnippet]` /
  `<span data-nosnippet>`) ready to copy into either platform.

## 4. Stack, 1024-d ML Engine & Hardware Budgets

- **Desktop & MCP Host:** Native Windows `Go + Wails` (Edge WebView2) binary
  doubling as a headless `stdio` Model Context Protocol (`mcp`) server.
- **Noob-Friendly Dashboard:** `Angular 22` (zoneless Signals, `OnPush`,
  strict TypeScript), Material 3 Expressive, Kraken color palette with
  BBC GEL x GOV.UK clarity, Apache ECharts, and plain-English beginner
  tooltips on every visible stat, chart, and configuration control.
- **Database & Knowledge Graph:** Demand-started portable Windows
  `PostgreSQL 19 + Apache AGE + pgvector` (`halfvec(1024)`), powering the
  Knowledge Graph and Topic-Sensitive Personalized PageRank via `GraphPort`.
- **Strict 1024-d Embeddings & Reranking:** `Qwen3-Embedding-0.6B` (1024-d),
  `Qwen3-Reranker-0.6B` (1024-d hidden state), and `BGE-M3` (sparse lexical
  weights + dynamic in-VRAM 1024-d ColBERTv2 MaxSim passage scoring).
- **Neural Verification & Self-Learning:** `DeBERTa-v3-NLI` (zero-shot claim
  entailment + heading discourse alignment), `DeBERTa-v3-SQuAD2` (Paragraph-1
  extractive QA snippet span test), `GLiNER-medium` (entity salience),
  `Qwen2.5-1.5B` GGUF (perplexity & burstiness), `BERTopic + HDBSCAN`,
  Contextual Bandits (LinUCB / Thompson Sampling), Residual MLP Online
  Gradient Descent, GPU `XGBoost` (`rank:ndcg` -> **0–100 Content Rank
  Score**), zero-touch `Optuna` (TPE), and `NSGA-II` Pareto optimization.
  Internal retrieval and passage ranking benchmarks MUST hit `NDCG@10 >= 0.95`.
- **DAW / Audio & Disk Safety:**
  - **0% Idle Footprint:** Bind all child processes (`postgres`, `python`,
    subagents) to a Windows Job Object (`KILL_ON_JOB_CLOSE`) and run batch
    workers at `BELOW_NORMAL_PRIORITY_CLASS`.
  - **VRAM Lease Cap:** Sequential GPU stages capped at `<= 3.8 GB` VRAM on
    a 6 GB GPU, unloading sessions immediately after each batch stage; zero
    PyTorch (`torch`) bloat.
  - **Unified Cache Jail:** Redirect all build, lint, test, and mutation
    caches into `./.cache/` with automatic **7-day retention pruning** and a
    hard **< 2 GB** size ceiling.

## 5. Strict Code Geometry & Zero-Suppression Rules

- **File Geometry (All Non-Markdown Files):**
  - Max **400 physical lines** per file (including blanks, comments, tests).
  - Max **80 UTF-8 characters** per line.
  - Max **60 physical lines** per function or method.
  - Encoding: **UTF-8 without BOM**, Unix **`LF` (`\n`)** line endings only.
- **Zero Bypass Law:** Inline suppressions (`//nolint`, `eslint-disable`,
  `@ts-ignore`, `@ts-expect-error`, `# noqa`, `# type: ignore`,
  `# pragma: no cover`) and `git commit/push --no-verify` are forbidden.

## 6. Strict Modular Monolith Boundaries

- **Domain Modules:** `mod_shell`, `mod_corpus`, `mod_graph`, `mod_discover`,
  `mod_gate`, `mod_learn`, and `mod_telemetry`.
- **Encapsulation:** Every module exposes ONLY its `ports` package
  (interfaces + immutable DTOs) and hides implementations in `internal/`.
- **Database Isolation:** Each module owns one exclusive PostgreSQL schema.
  Cross-module SQL joins, shared mutable globals, and circular dependencies
  are forbidden. Only `cmd/leviathan` wires concrete modules together.
- **Stateless ML Worker:** Python workers execute deterministic check/ML
  batches over JSON-RPC and never touch PostgreSQL directly.

## 7. Mandatory Skills Architecture

### Builder Skills (Must Load Before Writing Specs or Code)
- `.opencode/skills/strict-language-rules/SKILL.md`
- `.opencode/skills/strict-modular-monolith/SKILL.md`

### Independent Subagent Jury Skills (Executed Only by Isolated Subagents)
Builder agents MUST NEVER self-grade or forge review receipts. Every commit
in Stage 4 requires 8 independent, zero-shared-history subagent processes:
1. `.opencode/skills/subagent-code-quality/SKILL.md`
2. `.opencode/skills/subagent-performance/SKILL.md`
3. `.opencode/skills/subagent-defects/SKILL.md`
4. `.opencode/skills/subagent-red-team/SKILL.md`
5. `.opencode/skills/subagent-clean-room/SKILL.md`
6. `.opencode/skills/subagent-regression/SKILL.md`
7. `.opencode/skills/subagent-architecture/SKILL.md`
8. `.opencode/skills/subagent-maintainability/SKILL.md`
