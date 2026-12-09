# SPEC-12: Enterprise Verification, Meta Infer, Meta JiTTest, Sanitizers, LSI/OpenEvolve Benchmarks, Playwright WebSocket E2E & Compiled Gate (`leviathan-gate.exe`)

Status: Approved (Stage 2 Final Verification, Supply-Chain Gate & Cross-Spec Architectural Reconciliation — Unlocks Stage 3 Code)
License: Apache License 2.0
Parent Specs: `SPEC-00` through `SPEC-11`
Owning Tooling & Gate Tier: `cmd/leviathan-gate` (`leviathan-gate.exe`), `scripts/gate/`, `.githooks/`, `.github/workflows/`
Traceability Prefix: `SPEC-12-*`

---

## 1. Authoritative Cross-Spec Architectural Reconciliation Matrix (`SPEC-00`–`SPEC-12`)

### SPEC-12-ALIGN-001: Binding Supersession Rules for Stage 3 Clean-Room Implementation
Because architectural refinements in `SPEC-08` through `SPEC-11` upgraded several early baseline assumptions in `SPEC-00` through `SPEC-07`, Stage 3 builders and all 12 subagent reviewers MUST apply the following authoritative supersession table whenever an earlier specification mentions a retired construct:

| Domain | Early Baseline (`SPEC-00`–`SPEC-07`) | Binding Final Architecture (`SPEC-08`–`SPEC-12` Wins Everywhere) |
| :--- | :--- | :--- |
| **Workstation & App RAM Cap** | 8 GB host / `<= 1.9 GB` app cap / `480 MB` C++ arena | **16 GB Windows 11 PC + 6 GB VRAM GPU (RTX 3050)** with a hard OS-enforced **`<= 8192 MB` (`<= 8 GB`) Win32 Job Object cap** (`leviathan-engine.exe` `LSI` + `mmap` `<= 2560 MB`, PG19 `<= 768 MB` [`shared_buffers = 384MB`], Go + NATS + headless Temporal `<= 960 MB`, nominal `~2.4–3.8 GB`, **`0 MB` RAM & `0 MB` VRAM when shut down**). |
| **UI Host & Real-Time Transport** | Wails WebView2 desktop wrapper + Gin SSE + WebView2 CDP E2E | **Pure Localhost Web App (`[http://127.0.0.1:7777](http://127.0.0.1:7777)`)**: Go 1.24+ `Gin` `embed.FS` serving a **100% zero-reload Angular 22 Zoneless Signals SPA (`Leviathan Console`)** over persistent full-duplex **`[github.com/coder/websocket](https://github.com/coder/websocket)` (`ws://127.0.0.1:7777/ws/console`)** with stateful `resume_from_seq` JetStream replay (`0` Wails, `0` SSE), tested end-to-end with **Playwright**. |
| **Decision Authority & Client Scope** | Multi-agent UI / in-app draft editor & tuning forms | **Claude Code Desktop Mandatory (Zero Exceptions, Zero Multi-Agent Plugin Wrappers)**: `100%` of connector DPAPI onboarding (DataForSEO, Windsor `GSC`/`GA4`/`Bing`, WP, XF), editorial planning, **Pillar Mode** (`1` URL $\rightarrow$ `4` supporting nodes) & **Autopilot / `use fallback`** (`<= 4` daily slots with/without DataForSEO), weight/algorithm tuning, and plugin management run inside Claude Code Desktop chat. Finished articles are copied directly from Claude's chat; **Leviathan Console** is strictly a Google-Search-Console–style observability and job/lifecycle monitor. |
| **Storage vs. Search Serving** | PG19 `pgvector` HNSW queried directly on hot search path | **PG19 = ACID Ledger & Checkpoint Vault**; **C++23/CUDA `LSI` (*Leviathan Search Index*, `SPEC-09`) = `< 2.0 ms` Unified Serving Index** (`L0` RCU RAM + `L1..Ln` `mmap` segments, `SIMD-BP128` + Variable `Block-Max WAND` across 8 zones incl. `Z5: INBOUND_ANCHOR`, `ScaNN` + `1024-d` HNSW + CUDA `ColBERTv2` MaxSim, `SimHash`/`XXH3`, `GLiNER` Knowledge Graph & CSR Personalized PageRank), fed by the `< 400 ms` **Real-Time *Percolator* Publish Watcher & Observer Cascade**. |
| **Extensibility Model** | Separate `../leviathan-vault/mods/` & `shell.mod_registry` | **Unified Plugin Architecture (`mods/` Retired)**: Every `mods/` or `shell.mod_registry` reference maps to `../leviathan-vault/plugins/<id>/plugin.json` (`shell.plugin_registry`, zero-CGo `tetratelabs/wazero` AOT WASM `<= 5 ms` / `<= 16 MB` Engine Plugins) + `plugins/claude-leviathan/` (`.claude-plugin/plugin.json` + **9 mandatory core Claude check skills** incl. paramount **AIO/GEO Readiness** + unlimited hot-discovered `skills/checks/*/SKILL.md` check plugins). |
| **Markdown Spec Geometry** | Early 80-char / 400-line wording | **Source Code Only (`400` lines/file, `80` chars/line, `60` lines/fn)**: Markdown specifications (`specs/*.md`, `README.md`, `SKILL.md`) have **unrestricted length and width**, enforcing UTF-8 (no BOM), Unix `LF` (`0` `CRLF`), and `0` private data leaks. |

---

## 2. Compiled Enterprise Gate Binary (`leviathan-gate.exe`) & Zero-CLI 18-Skill Protocol

### SPEC-12-GATE-001: Featherweight `< 15 MB` Single-Binary Verifier Architecture
1. In Stage 4, `cmd/leviathan-gate` compiles to a standalone native Go 1.24+ binary (`leviathan-gate.exe` on Windows; `leviathan-gate` on Linux CI) consuming `< 15 MB` peak RSS, `0` background daemons, and `0` headless AI CLI child processes (`opencode`, `claude`, `gemini`, and `codex` process spawning inside Git hooks is mechanically forbidden).
2. `leviathan-gate.exe` executes deterministically across three enforcement stages:
   - **`leviathan-gate pre-commit`:** Runs `skills.lock` (`19/19` `SHA-256` governance integrity), `.cache/` 7-day `< 2 GB` pruning, privacy/banned-term & secret entropy scanning, UTF-8/no-BOM/`LF` & `400/80/60` non-Markdown code geometry + zero-suppression AST scan, modular-monolith cross-package & cross-schema SQL boundary verification, incremental compiler/linter/sanitizer (`ASan`+`UBSan` / `go test -race` / Vitest) + **Meta JiTTest** differential execution on touched packages, and **18-skill Windows DPAPI receipt verification**.
   - **`leviathan-gate pre-push`:** Re-verifies all commit receipts in the push range, executes full-workspace cross-module integration tests, verifies `LSI` `NDCG@10 >= 0.95` & latency micro-benchmarks, checks CycloneDX v1.7 license/CVE policy (`0` `GPL`/`AGPL`, `0` Critical/High/KEV CVEs), and blocks if remote Linux CI (`Meta Infer` + `ThreadSanitizer`) reported any unfixed issue on the ancestor tip.
   - **`leviathan-gate release` (`scripts/release.ps1`):** Executes the complete clean-build matrix (`100%` tests, `>= 95%` line/branch coverage, `>= 95%` mutation kill score, `libFuzzer` corpus sweep, Playwright `127.0.0.1:7777` WebSocket SPA E2E suite, all 6 `SPEC-08` Chaos scenarios, Linux CI `Meta Infer` + `TSan` green attestation, CycloneDX v1.7 SBOM + AI/ML-BOM + CBOM generation, and SLSA Build Level 3 SHA-256 provenance signing).

### SPEC-12-GATE-002: Anti-Rubber-Stamp 18-Skill DPAPI Challenge-Verdict-Seal Invariants
`leviathan-gate.exe` rejects any staged Git index tree `<tree_sha256>` (`git write-tree`) unless `.cache/reviews/<tree_sha256>/receipt.json` carries a valid Windows DPAPI `HMAC-SHA256` signature (`../leviathan-vault/keys/gate.key`) proving:
1. **6 Builder Skill Attestations (`builder-skills.json`):** Exact `SHA-256` match against `skills.lock` for `strict-language-rules`, `strict-modular-monolith`, `google-standards`, `misra-safety-rules`, `google-benchmark`, and `ultra-low-latency`.
2. **12 Blindfolded In-Session Subagent Verdicts (`verdicts/<skill_id>.json`):** Every one of the 12 subagent skills (`subagent-code-quality`, `subagent-performance`, `subagent-defects`, `subagent-red-team`, `subagent-clean-room`, `subagent-regression`, `subagent-architecture`, `subagent-maintainability`, `subagent-race-conditions`, `subagent-high-availability`, `subagent-spec-review`, `subagent-security-review`) MUST report `"verdict": "PASS"`, `"blocker_count": 0`, a non-empty `proof_artifacts` array citing concrete `SPEC-00`..`SPEC-12` IDs / line numbers, and `100%` set equality between `reviewed_files[]` and `git diff --cached --name-only` (`0` unreviewed files, `0` stale challenges).

---

## 3. Static Analysis, Abseil Thread-Safety Proofs, MISRA C++:2023 & Meta Infer

### SPEC-12-STATIC-001: Multi-Language Zero-Warning Compiler & Static Proof Matrix

| Tier | Mandatory Tool & Flags | Hard-Blocking Invariants (`0` Warnings, `0` Suppressions) |
| :--- | :--- | :--- |
| **C++23 & CUDA (`engine_cpp/`)** | Clang 19+ / NVCC `-std=c++23 -fno-exceptions -fno-rtti -Wall -Wextra -Wconversion -Wsign-conversion -Wshadow -Wthread-safety -Werror` + `clang-tidy` | Proves compile-time `absl::Mutex` lock ownership (`ABSL_GUARDED_BY`, `ABSL_EXCLUSIVE_LOCKS_REQUIRED`) & acyclic lock ordering (`ABSL_ACQUIRED_BEFORE`); enforces `absl::StatusOr<T>`, `<cstdint>` fixed-width types, `0` raw `new`/`delete`/`malloc`, `0` recursion, bounded `kMax*` loops, and C-API isolation inside `engine_cpp/abi/`. |
| **Meta Infer (`engine_cpp/`)** | `infer run --fail-on-issue --pulse --racerd --bufferoverrun -- cmake --build ...` | Runs against OS-portable `engine_cpp/` (`SPEC-04-ENG-001`) on GitHub Actions Linux runners on every auto-synced commit, PR, push, and release (`0 MB` local Docker/WSL cost on Windows); hard-blocks on `>= 1` `Pulse` memory/null/use-after-free defect, `RacerD` data race, or `InferBO` array-bounds violation. |
| **Go 1.24+ (`cmd/`, `modules/`)** | `golangci-lint` (`govet`, `staticcheck`, `errcheck`, `errorlint`, `gosec`, `bodyclose`, `contextcheck`, `gocognit <= 15`) + Custom AST Analyzer | Enforces `context.Context` first arg, `%w` error wrapping, `0` mutable globals, `0` cross-module `internal/` imports, `0` cross-schema SQL references (`role_<mod>` isolation), and deterministic Temporal workflow AST rules (`0` `time.Now()`, `map` range nondeterminism, or raw goroutines in `workflows/`). |
| **Angular 22 & TypeScript 6 (`ui/`)** | `ng build --configuration=production` (`strictTemplates: true`) + `@typescript-eslint` strict | Enforces `0` `any`, `0` `!` non-null assertions, `0` `ChangeDetectionStrategy.Eager`, `0` `DomSanitizer.bypassSecurityTrust*`, `0` cross-feature slice imports, and `< 180 KB` gzipped initial shell bundle budget. |
| **PostgreSQL 19 SQL (`migrations/`)** | `squawk` / PG19 dry-run parser + schema-owner linter | Enforces explicit `schema.table` qualification, `$1` parameterization (`0` string concat), `0` `SELECT *`, `TIMESTAMPTZ` everywhere, `NOT NULL` / `CHECK` constraints, and zero cross-schema `FOREIGN KEY` / `JOIN` / `VIEW`. |

---

## 4. Dynamic Sanitizers, Fuzzing, Meta JiTTest Differential Gate, Coverage & Mutation Floors

### SPEC-12-DYN-001: LLVM Sanitizers (`ASan` / `UBSan` / `TSan`), Go `-race` & `libFuzzer` Suite
1. **Every Local Windows Commit, Push & Release:**
   - Compiles and executes `engine_cpp/` unit, property, and integration suites under **`AddressSanitizer` + `UndefinedBehaviorSanitizer`** (`-fsanitize=address,undefined -fno-sanitize-recover=all -fno-omit-frame-pointer`; `ASAN_OPTIONS=detect_leaks=1:halt_on_error=1`, `UBSAN_OPTIONS=print_stacktrace=1:halt_on_error=1`).
   - Executes all Go module suites under **`go test -race -count=1 ./...`**.
2. **Every Linux CI Push / PR / Release Matrix (Zero Local Windows Docker Bloat):**
   - Executes the full `engine_cpp/` concurrency stress suite (concurrent `LSI` `L0` Percolator writers + segment compaction + 16-thread `Block-Max WAND` / `ScaNN` / CSR PageRank readers + `VramLeaseManager` mock streams) under **`ThreadSanitizer`** (`-fsanitize=thread -fno-sanitize-recover=all`, `TSAN_OPTIONS=halt_on_error=1:second_deadlock_stack=1`).
3. **Six Mandatory `libFuzzer` Targets (`engine_cpp/fuzz/`):**
   - `fuzz_canonical_html_bbcode` (Canonical HTML5 SoA & XenForo 2.x `[nosnippet]` BBCode parser)
   - `fuzz_ipc_binary_frame` (Go $\leftrightarrow$ C++23 `crc32c` flat binary IPC framing)
   - `fuzz_lsi_segment_and_simd_bp128` (`LSI1` `mmap` headers, `SIMD-BP128`/`StreamVByte` postings, `SimHash` tables)
   - `fuzz_zstd_dict_frame` (`ZSTD_CDict` `16 MB` decompression-bomb guard)
   - `fuzz_model_headers` (`SafeTensors`, `GGUF`, and `ONNX` header bounds + `.pt`/`pickle` rejection)
   - `fuzz_canonical_url_id` (Numeric-ID thread/resource canonical URL unifier)
   - Every commit replays the tracked regression seed corpus (`0` crashes, `0` leaks, `< 8 s` total); `release` runs `60 s` exploratory fuzzing per target.

### SPEC-12-DYN-002: Meta JiTTest Differential Pre/Post Execution Gate
1. **Execution Over Speculation (`0` Diff-Guessing):**
   - For every commit touching executable source files (`.go`, `.cpp`, `.cu`, `.h`, `.hpp`, `.ts`, `.sql`), `leviathan-gate` runs the **Meta JiTTest** differential harness under `LEVIATHAN_DETERMINISTIC_SEED=1` (`ChaCha20` deterministic PRNG across bandits, `TPE/qNEHVI`, `NSGA-II`, and `HDBSCAN*`):
     1. Materializes an isolated read-only Git worktree of `BASE` (`HEAD`) in `.cache/jittest/base/` alongside `CANDIDATE` (staged index snapshot).
     2. Executes the impacted durable test suite + synthesized Just-in-Time catching tests targeting the exact modified AST branches/mutants against **both** `BASE` and `CANDIDATE`.
     3. **Hard-Block Verdict Rules:**
        - Any existing invariant test passing on `BASE` that fails on `CANDIDATE` (without an explicit `SPEC-*` contract change test) $\rightarrow$ **HARD BLOCK (`REGRESSION_DETECTED`)**.
        - For bug-fix commits, at least one catching test MUST fail on `BASE` and pass on `CANDIDATE`; for new feature/refactor commits, catching tests MUST pass on `CANDIDATE` and kill `>= 95%` of diff-scoped AST mutants (`0` behavioral drift on preserved paths).
     4. Emits a recomputable DPAPI-signed `.cache/reviews/<tree_sha256>/jittest-receipt.json` (`base_sha`, `tree_sha256`, `tests_executed`, `diff_mutants_killed_pct`, `hmac_sha256`) verified by `pre-commit`, `pre-push`, and `release.ps1`.

### SPEC-12-DYN-003: `100%` Pass Rate, `>= 95.0%` Line/Branch Coverage & `>= 95.0%` Mutation Kill Gate
No module or release passes Stage 3/4 verification unless all three tiers satisfy:
1. **Test Pass Rate:** `100.0%` (`0` skipped/flaky tests; deterministic fake clocks in Temporal & Vitest).
2. **Line & Branch Coverage (`>= 95.0%` Per Module/Engine Package):** Measured via `llvm-cov` (`-fprofile-instr-generate -fcoverage-mapping`) for C++23, `go test -covermode=atomic` for Go 1.24+, and Vitest V8 coverage for Angular 22 (`ui/`).
3. **Mutation Testing (`>= 95.0%` Killed Mutants):** Measured on touched packages per push and full repo per release via `Mull` / Clang AST mutator (`engine_cpp/`), Go AST mutation runner (`modules/`), and `@stryker-mutator/core` (`ui/`). Surviving mutants on boundary math (`eps = 1e-12`, `<` vs `<=` on `safety_floor_json`, `fencing_token` checks) hard-block promotion.

---

## 5. Playwright WebSocket SPA E2E, `LSI` Benchmarks (`NDCG@10 >= 0.95`) & Targeted OpenEvolve Gate

### SPEC-12-BENCH-001: Playwright Zero-Reload WebSocket SPA E2E Suite (`Leviathan Console`)
Replaces legacy WebView2 CDP tests with headless Chromium **Playwright** tests running against an ephemeral loopback `leviathan.exe` instance (`[http://127.0.0.1:7777](http://127.0.0.1:7777)` + mock WordPress/XenForo/Windsor/DataForSEO loopback servers):
1. **Zero-Reload SPA Proof:** Hooks `page.on('framenavigated')` and asserts `navigation_count == 1` across a full tour of all 8 **Leviathan Console** routes (`/overview`, `/jobs`, `/coverage`, `/performance`, `/lsi-inspector`, `/aio-readiness`, `/graphs`, `/system`), theme switches, and privacy toggles.
2. **CSWSH & DNS-Rebinding Rejection:** Asserts `HTTP 403` on WebSocket upgrade attempts carrying foreign `Origin: [https://evil.example](https://evil.example)` or missing single-use DPAPI `X-Leviathan-Ticket`.
3. **Gap-Free `resume_from_seq` Reconnect Replay:** Drops the WebSocket mid-`RUNNING` job while `50` JetStream progress events advance, restores the socket, and verifies the Angular 22 `SignalStore` catches up to exact `seq_id` with `0` page reload and `0` missing checkpoint ticks.
4. **Real-Time *Percolator* Publish Cascade (`< 400 ms`):** Publishes a retitled thread on the mock XenForo API, triggers `/api/v1/ingest/ping`, and verifies automatic `Written -> Published` Ledger promotion, `< 2 ms` `/lsi-inspector` search visibility, and live `/overview` WebSocket card arrival in `< 400 ms`.
5. **100% Beginner Tooltip & WCAG 2.2 AA Audit:** Queries every visible metric card, column header, badge, and chart header to assert a keyboard-focusable `@angular/aria` `<lev-help-tip>` with non-empty plain-English copy, and runs `@axe-core/playwright` across Dark and GOV.UK High-Contrast Light modes (`0` violations).
6. **OBS Streamer Privacy & Clean `0 MB` Shutdown:** Toggles **Streamer Privacy Mode** (`0` unmasked domain/URL/query strings in DOM or WS frames), then clicks **Shut Down Engine** and verifies clean `EVT_SHUTDOWN_SEALED` offline card + `0` surviving Win32 Job Object processes.

### SPEC-12-BENCH-002: Google Benchmark SLAs, `NDCG@10 >= 0.95` & Targeted OpenEvolve Harness
1. **Hard Performance & Hardware Coexistence Budgets (`google/benchmark` + `testing.B`):**

| Benchmark Target | Mandatory SLA Ceiling / Floor | Steady-State Heap Allocations |
| :--- | :--- | :--- |
| `BM_LsiHybridSearch_60kDocs` (`Tier 1–5` lexical + `ScaNN`/HNSW + graph overlay) | **p99 `< 2.0 ms`** (`< 25.0 ms` w/ `Qwen3-Reranker-0.6B`) | **`0 allocs/op`** |
| `BM_LsiRetrievalQuality_GoldenCorpus` (Cross-CMS + Shona/dialect + PAA fan-out benchmark) | **`NDCG@10 >= 0.950`** | Deterministic golden eval |
| `BM_GateMechanical108Rules_5kWords` (`AVX2` SoA HTML5 + Aho-Corasick + `SimHash`) | **p99 `< 15.0 ms`** | **`0 allocs/op`** |
| `BM_CudaTimeSlice_AllKernels` (`ColBERTv2` MaxSim, CSR TS-PPR, Residual MLP, `hist` XGB) | **Every kernel launch `< 2.0 ms`** (`VRAM <= 3800 MB`; `free >= 1500 MB` w/ `obs64.exe`) | **`0` host heap allocs** |
| `BM_PercolatorPublishCascade_EndToEnd` (Canonicalize $\to$ `LSI` `L0` $\to$ KG/PPR $\to$ AIO/XGB $\to$ WS) | **p99 `< 400.0 ms`** | Bounded arena |
| `BM_Win32JobObject_60kIndexSoak` (All Leviathan processes combined on 16 GB PC) | **Peak total RAM `<= 8192 MB`** (`0 MB` after shutdown; `2` CPU threads parked w/ `obs64.exe`/`FL64.exe`) | Verified via Job Object counters |

2. **Targeted Stage 3/4 `~/.openevolve_auto/` Hot-Kernel Optimization Contract (`SPEC-00-SDLC-005`):**
   - Reserved strictly for self-contained, benchmarked C++23, CUDA, and Go hot-path compute kernels (`engine_cpp/lsi/`, `engine_cpp/checks/`, `engine_cpp/graph/`, `engine_cpp/discover/`, `engine_cpp/learn/`, `engine_cpp/aio/`).
   - Every OpenEvolve run invokes a deterministic JSON evaluator (`scripts/bench/eval-kernel.ps1`) setting `combined_score = 0.0` immediately if any compiler flag, `ASan`/`UBSan`, `Meta JiTTest`, `0 allocs/op` assertion, `400/80/60` geometry limit, or `NDCG@10 >= 0.95` check fails, and accepting an evolved kernel ONLY when it achieves a statistically significant (`>= 3.0%` median over `15` pinned-affinity repetitions) latency or throughput gain—followed by the full 18-skill DPAPI gate before commit.

---

## 6. CycloneDX v1.7 SBOM / AI-ML-BOM / CBOM, SLSA Level 3 & Stage 3 Implementation Order

### SPEC-12-SBOM-001: Supply-Chain Attestation & Zero-Data-Loss Portable Upgrade Gate
Every `release.ps1` build emits and cryptographically signs:
1. **`sbom.cdx.json` (CycloneDX v1.7 Software + AI/ML-BOM + CBOM):** Pins exact versions, `SHA-256` digests, permissive licenses (`Apache-2.0`, `MIT`, `BSD-2/3-Clause`, `ISC`, `PostgreSQL`; `0` `GPL`/`AGPL` packages, `xxhsum` CLI excluded), 7-slot neural model cards (`ONNX` / `GGUF` / `SafeTensors` only, `0` `pickle`), and cryptographic primitives (`TLS 1.3`, `SHA-256`, Windows DPAPI `CryptProtectData` + `HMAC-SHA256`, `ChaCha20`).
2. **Vulnerability & Provenance Gate:** `govulncheck`, `osv-scanner`, and `npm audit --omit=dev` must report **`0` Critical, `0` High, and `0` CISA KEV CVEs**, paired with a SLSA Build Level 3 provenance manifest (`provenance.intoto.jsonl`).
3. **Zero-Data-Loss Upgrade Proof:** Automated migration test boots `leviathan.exe` version $N$ against a populated `../leviathan-vault/`, upgrades binary to $N+1$, verifies automatic pre-migration `pg_dump -Fc` backup snapshot creation in `../leviathan-vault/backups/`, forward-only SQL transaction completion, intact `LSI` `mmap` segment reload, and `100%` Ledger/model weight preservation.

### SPEC-12-STAGE3-001: Mandatory Acyclic Stage 3 & Stage 4 Implementation Sequence
With `SPEC-00` through `SPEC-12` complete, Stage 3 clean-room implementation MUST proceed strictly bottom-up in small, 1–3 file micro-steps under the 18-skill DPAPI gate:
1. **Phase 3.1 — Foundation & Toolchains:** CMake/Clang/CUDA + Go 1.24+ workspace + Angular 22 strict workspace + PG19 role-isolated migration runner + `engine_cpp/platform/` & `engine_cpp/abi/` (`zstd`, `xxhash.h`, `onnxruntime`, `llama.cpp`, `libxgboost`).
2. **Phase 3.2 — Tier 1 `mod_shell` Runtime:** Win32 `<= 8192 MB` Job Object supervisor, Start/Stop/System Tray lifecycle, Embedded NATS JetStream, headless Temporal runner, `tetratelabs/wazero` Plugin RCU Hook Bus, and `coder/websocket` `resume_from_seq` hub.
3. **Phase 3.3 — Native C++23/CUDA `LSI` & Tier 2 Ingestion (`mod_corpus`, `mod_telemetry`):** 5-tier `LSI` serving engine (`L0` RCU + `L1` `mmap`, `SIMD-BP128` + `Block-Max WAND`, `ScaNN` + HNSW + CUDA `ColBERTv2` MaxSim, `SimHash`), read-only WordPress & XenForo connectors, Real-Time *Percolator* Watcher, Windsor (`GSC`/`GA4`/`Bing`) & DataForSEO adapters.
4. **Phase 3.4 — Tier 2/3 Graph & Discovery (`mod_graph`, `mod_discover`):** Dual-driver `GraphPort` (Apache AGE + `NATIVE_CSR`), CUDA/`AVX2` CSR & Local-Push Personalized PageRank, C++23 subspace projection + iterative `HDBSCAN*` + `AVX2` `c-TF-IDF`, Cholesky `LinUCB`/`Thompson` bandits, and 7-step PG19 Ledger Support-Round state machine.
5. **Phase 3.5 — Tier 4 Gates, AIO/GEO & Autonomous Learning (`mod_gate`, `mod_learn`):** 12-family / 108-rule `AVX2` SoA engine, 7-slot LM Studio–style Model Manager (fenced hot-swap & on-disk deletion), `SPEC-10` Patent/Academic AIO & GEO kernels, CUDA `libxgboost` `0–100` + `PAV` + GPU `TreeSHAP`, 3-layer Residual MLP, and C++23 `TPE + qNEHVI + NSGA-II` shadow-backtested autotuner.
6. **Phase 3.6 — Claude Code Desktop Host, Shipped Plugin & Leviathan Console SPA:** Loopback `127.0.0.1:7777` `Gin` + MCP (`stdio` & `2026-07-28` Streamable HTTP) + Go CLI, `plugins/claude-leviathan/` (Master Prompt v3, Autopilot/`use fallback`, 9 mandatory core Claude check skills + dynamic custom check discovery), and the 8-view zero-reload Angular 22 **Leviathan Console** SPA.
7. **Stage 4 — Compiled `leviathan-gate.exe`, OpenEvolve Kernel Tuning, Full Chaos, Playwright E2E & v1.0.0 Release Seal.**

---

## 7. Boundary Edge-Case, Failure-Mode & STRIDE Threat Matrix

### SPEC-12-EDGE-001: Mandatory Gate, Verification & Supply-Chain Failure Coverage

| ID | Edge Case / Failure Mode | STRIDE | Deterministic Recovery & Proof |
| :--- | :--- | :--- | :--- |
| `E01` | Developer or agent modifies a staged file *after* `seal-receipt.ps1` | T, R | `git write-tree` SHA-256 changes immediately; `pre-commit` rejects stale receipt (`TREE_HASH_MISMATCH`). |
| `E02` | Subagent JSON verdict omits 1 of 3 staged files or gives empty proof | T, R | Anti-rubber-stamp verifier checks exact file-set equality + non-empty `proof_artifacts`, rejecting commit. |
| `E03` | Agent attempts `git commit --no-verify` to bypass local hooks | T, E | `pre-push`, `release.ps1`, and GitHub Actions CI re-verify commit receipts and `Meta Infer`/`TSan`/`JiTTest` gates independently. |
| `E04` | Non-seeded PRNG causes flaky `Meta JiTTest` differential mismatch | D | `LEVIATHAN_DETERMINISTIC_SEED=1` enforces deterministic `ChaCha20` streams across C++23 and Go test harnesses (`0` flake). |
| `E05` | Transitive dependency update introduces `GPL-3.0` or High CVE | T, E | `SPEC-12-SBOM-001` CycloneDX license whitelist + `govulncheck`/`osv-scanner` hard-block `pre-push` and `release`. |
| `E06` | OpenEvolve mutates a kernel that runs 15% faster but drops `NDCG@10` to `0.93` | T, D | `eval-kernel.ps1` clamps `combined_score = 0.0` whenever `NDCG@10 < 0.950`, `allocs/op > 0`, or any sanitizer fails. |
| `E07` | Crashed `Meta JiTTest` run leaves orphan `.cache/jittest/base` worktree | D | `defer` worktree cleanup + `prune-cache.ps1` (`git worktree prune` + `< 1800 MB` reaper) reclaims disk cleanly. |
| `E08` | Upgrade migration $N \to N+1$ hits invalid SQL halfway through boot | D | Single PG19 transaction rolls back cleanly; `../leviathan-vault/backups/` pre-migration `pg_dump -Fc` snapshot remains untouched. |

---

## 8. Measurable Definition of Done for `SPEC-12` (100% Stage 2 Completion)

### SPEC-12-DOD-001: Stage 2 Exit Gate Criteria
1. **Complete 13-Spec Suite (`SPEC-00` through `SPEC-12`):** All thirteen specifications exist under `./specs/`, are cross-reconciled via `SPEC-12-ALIGN-001`, cover `100%` of functional, mathematical, AIO/GEO, `LSI`, WebSocket SPA, security, and verification contracts, and contain `0` placeholders or `TODO`s.
2. **Spec-First Zero-Code Purity Preserved Through Stage 2 Exit:** Repository holds `0` `.go`, `.cpp`, `.cu`, `.h`, `.ts`, `.html`, `.scss`, `.sql`, or `.py` source files at the completion of Micro-Step 2.12, satisfying `check-geometry.ps1` `Test-SpecFirstOrder` to unlock Stage 3 clean-room code implementation on the very next micro-step.
3. **Encoding, Privacy & 18-Skill DPAPI Gate:** Encoded as UTF-8 without BOM with Unix `LF` (`\n`) line endings (`0` `CRLF`), `0` private/banned terms, and verified `PASS` across all 6 builder skills and all 12 in-session subagent reviewers on both `pre-commit` and `pre-push`.
