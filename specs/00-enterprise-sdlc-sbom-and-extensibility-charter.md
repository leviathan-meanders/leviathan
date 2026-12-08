# SPEC-00: Enterprise SDLC, SBOM/ML-BOM & Modular Extensibility Charter

Status: Approved (Stage 2 Foundation Charter — Pre-Code Baseline)
License: Apache License 2.0
Standard Alignment: NIST SSDF SP 800-218 v1.2, OWASP ASVS v5.0, SLSA Level 3
Traceability Prefix: `SPEC-00-*`

---

## 1. Enterprise SDLC Ordering, DoR/DoD & Targeted OpenEvolve

### SPEC-00-SDLC-001: Strict Four-Stage Gate Sequence
Leviathan enforces a non-bypassable four-stage engineering sequence:
1. **Stage 1 (Completed):** Governance (`AGENTS.md`), 6 builder skills, 12
   isolated subagent skills, `skills.lock`, and DPAPI Git hook enforcement.
2. **Stage 2 (Active):** Complete specifications `specs/00` through `specs/11`
   before creating any `docs/**` file, SQL migration, or source code file.
3. **Stage 3:** Clean-room modular monolith implementation in Go 1.24+,
   C++23/Abseil/MISRA/CUDA, PostgreSQL 19 + Apache AGE, and Angular 22.
4. **Stage 4:** Compiled `leviathan-gate.exe` blocking every commit, push, and
   release across all static, dynamic, chaos, and supply-chain gates.

### SPEC-00-SDLC-002: Authoritative 12-File Stage 2 Specification Map
`check-geometry.ps1` and `leviathan-gate.exe` require all 12 spec files prior
to any code commit:
- `specs/00-enterprise-sdlc-sbom-and-extensibility-charter.md`
- `specs/01-architecture-decision-records.md`
- `specs/02-modular-monolith-and-pg19-age-schemas.md`
- `specs/03-dual-cms-connectors-and-telemetry-sync.md`
- `specs/04-cpp23-cuda-engine-and-model-manager.md`
- `specs/05-twelve-family-gates-and-neural-verifiers.md`
- `specs/06-knowledge-graph-clustering-and-bandits.md`
- `specs/07-autonomous-learning-xgboost-tpe-and-nsga2.md`
- `specs/08-temporal-nats-ha-checkpointing-and-chaos.md`
- `specs/09-browser-console-gin-mcp-and-hook-mod-api.md`
- `specs/10-angular22-glassbox-ui-obs-and-job-center.md`
- `specs/11-enterprise-verification-infer-jittest-and-gates.md`

### SPEC-00-SDLC-003: Definition of Ready (DoR)
No specification or implementation unit is ready unless it defines:
1. Greppable `SPEC-XX-*` requirement IDs with zero ambiguous prose.
2. Explicit 16 GB host RAM (`<= 8192 MB` app Job Object, `~2.2–3.5 GB` nominal) and 6 GB GPU VRAM
   (`<= 3.8 GB` sequential lease, `< 2 ms` kernel slices, `>= 1.5 GB` OBS
   `obs64.exe` and 2-thread DAW `FL64.exe` reserve) resource bounds.
3. Worst-case time and space complexity at `60,000+` concurrent read-only
   WordPress + XenForo corpus documents.
4. Embedded Boundary Edge-Case, Failure-Mode, and STRIDE Threat Matrix.

### SPEC-00-SDLC-004: Definition of Done (DoD)
Every commit, push, and release hard-blocks unless all gates pass:
1. **18-Skill DPAPI Receipt:** 6 builder skills attested + 12/12 in-session
   subagent `PASS` verdicts (`0` headless CLI processes spawned).
2. **Strict Geometry:** Non-Markdown files `<= 400` lines, `<= 80` chars/line,
   `<= 60` lines/function, UTF-8 without BOM, `LF` only, `0` suppressions.
3. **Formal & Sanitizer Proof:** Meta Infer (`Pulse`, `RacerD`, `InferBO`),
   Meta JiTTest differential pre-change (`BASE`) vs. post-change (`CANDIDATE`)
   execution, Clang `ASan`/`UBSan`/`TSan`/`libFuzzer`, and Go `-race`.
4. **Quality & HA Floors:** `100%` passing tests, `>= 95%` line/branch
   coverage, `>= 95%` mutation kill rate, Google Benchmark (`0 allocs/op` hot
   paths), `NDCG@10 >= 0.95`, browser console CDP E2E, and Chaos Suite (`>= 99.9%`
   zero-crash availability).

### SPEC-00-SDLC-005: Targeted OpenEvolve Hot-Path Kernel Policy
To maximize velocity while evolving peak native speed, OpenEvolve
(`~/.openevolve_auto/`, outside this zero-Python repository) is reserved
strictly for Stage 3/4 self-contained C++23, CUDA, and Go hot-path compute
kernels (`AVX2` scanners, `ColBERTv2` 1024-d MaxSim, CSR PageRank `SpMV`,
TPE/HDBSCAN/NSGA-II solvers, lock-free queues) scored by Google Benchmark or
`NDCG@10` (`diff_based_evolution: true`, `temperature: 0.3`, `<= 6` iterations,
`127.0.0.1:0` in-chat subagent bridge, instant `finally:` + 120s idle exit).

---

## 2. Supply-Chain Security, CycloneDX v1.7 SBOM/ML-BOM & AppSec

### SPEC-00-SBOM-001: CycloneDX v1.7 SBOM + AI/ML-BOM + CBOM & SPDX 3.0
Every Stage 3/4 build and tagged release must generate signed **CycloneDX
v1.7** (and **SPDX 3.0** export) manifests inventorying:
1. **Software BOM:** All Go modules, npm packages, and C++23/CUDA libraries
   (`abseil-cpp`, `onnxruntime-gpu`, `libxgboost`, `llama.cpp`) with pinned
   `SHA-256` digests and exact versions.
2. **AI/ML-BOM:** Every active and installed model in `../leviathan-vault/`
   with `SHA-256` hash, format (`ONNX`, `GGUF`, `SafeTensors`), quantization,
   tensor dimensions, source provenance URI, and permissive license.
3. **Cryptographic BOM (CBOM):** All active cryptographic algorithms, key
   lengths, and Windows DPAPI key-protection scopes.

### SPEC-00-SBOM-002: Zero-CVE, CISA KEV & Apache-2.0 License Enforcement
Builds, pushes, and releases hard-block via OSV-Scanner / Grype and license
auditors if ANY dependency or model exhibits:
- `>= 1` Critical or High CVE, or any CISA Known Exploited Vulnerability (KEV).
- Any copyleft or non-commercial license incompatible with Apache License 2.0
  (`GPL`, `AGPL`, `SSPL`, `CC-BY-NC` blocked; `Apache-2.0`, `MIT`,
  `BSD-2/3-Clause`, and `ISC` permitted).

### SPEC-00-SBOM-003: OWASP ASVS v5.0, DPAPI Crypto & Loopback Isolation
1. Encrypt all vault credentials, CMS API tokens, and `gate.key` using Windows
   DPAPI (`CryptProtectData`, CurrentUser scope) and zeroize raw buffers after
   each operation. Plaintext secrets never touch SQL, NATS, Temporal, or logs,
   and Gitleaks scans every commit and push.
2. Permit only `TLS 1.3`, `AES-256-GCM`, `ChaCha20-Poly1305`, `HMAC-SHA256`,
   `SHA-256`, and `Ed25519`. Forbid `MD5`, `SHA-1`, `RC4`, and `ECB` modes.
3. Bind portable PG19, headless Temporal, Embedded NATS JetStream, and Gin
   strictly to `127.0.0.1` loopback (`0` `0.0.0.0`).

### SPEC-00-SBOM-004: OWASP LLM/MCP Top 10 (2026) & SLSA Level 3 Provenance
1. Enforce capability-scoped least privilege (`LLM03:2026`) on every MCP tool,
   Gin endpoint, and mod; treat scraped SERP, WordPress, and XenForo content as
   untrusted data isolated from system/tool instructions (`GET`-only CMS).
2. Enforce OBS **Streamer Privacy Mode** redaction across UI and Gin SSE
   streams, and emit SLSA Build Level 3 provenance attestations on releases.

---

## 3. WordPress-Style Extensibility ("Zero Hardcoding") & Glass-Box UI

### SPEC-00-EXT-001: Universal Zero-Hardcoding Law
Hardcoding check thresholds, scoring weights, prompt templates, pipeline stage
lists, CMS taxonomy rules, model filenames, or autotuner bounds in compiled
Go, C++23/CUDA, or TypeScript is forbidden. Every rule and default loads from
schema-validated descriptors in `../leviathan-vault/` bounded by immutable
safety-floor schemas (`NDCG@10 >= 0.95`, read-only CMS, memory ceilings).

### SPEC-00-EXT-002: Typed Actions & Filters Hook Bus (`ports`-Clean)
Leviathan exposes a WordPress-inspired, strictly typed Hook Bus in `mod_shell`
and module `ports` without violating modular monolith walls:
- **Actions (`DoAction`):** Priority-ordered (`1`–`999`), non-mutating event
  observers backed by Embedded NATS JetStream (`leviathan.<mod>.v1.*`).
- **Filters (`ApplyFilters`):** Priority-ordered, pure deterministic DTO
  transformers (`<= 5 ms` hot-path budget, `0` cross-schema SQL, `0` access to
  another module's `internal/` packages). Dispatch runs in `O(H)` over an
  atomic read-copy-update (`RCU`) slice snapshot (`< 50 us`, `0 allocs/op`).

### SPEC-00-EXT-003: Capability-Sandboxed `mods/` Registry & Circuit Breaker
1. Mods reside in `../leviathan-vault/mods/<mod_id>/manifest.json` (declarative
   rule/weight/prompt/UI-panel overrides or signed WASM/hook descriptors) with
   explicit capability grants, `SHA-256` digests, and `<= 16 MB` memory caps.
2. Mods cannot spawn OS processes, open external sockets, read DPAPI keys,
   escape `../leviathan-vault/mods/`, or issue remote WordPress/XenForo writes.
3. Any mod exceeding its timeout or returning an error trips a per-mod circuit
   breaker after 3 faults and auto-reverts to the prior snapshot (`0` crashes).

### SPEC-00-EXT-004: Human & Agent Mod/Autotuner Studio + 1-Click Rollback
Both human users (via the GUI **Mod & Autotuner Studio**) and AI agents (via
MCP `stdio` and Gin `/api/v1/mods/*` + `/api/v1/autotuner/*`) can inspect live
TreeSHAP/TPE diagnostics, register mods, and steer TPE/Bandit/NSGA-II priors
within immutable safety floors. Every mutation requires an `idempotency_key` +
monotonic `fencing_token`, writes a tamper-evident audit record (`actor`,
`before_sha256`, `after_sha256`, `reason`), and supports 1-click rollback.

### SPEC-00-EXT-005: Total Glass-Box Dashboard & Universal Job Control
1. **Beginner Top Layer:** Kraken x BBC GEL x GOV.UK Material 3 Expressive UI
   led by the **0–100 Content Rank Score** and 100% plain-English 1–2 sentence
   beginner tooltips on every metric, chart, mod setting, and model control.
2. **Universal Job Control Center:** Every sync, check, ML, re-index, mod-test,
   download, backup, or cache job streams live progress bars (`%`,
   `items_done / items_total`, phase, ETA, state) with idempotent **Pause**,
   **Resume**, and **Repair** buttons plus startup auto-resume.
3. **Glass-Box Engine Room:** Exposes 100% of live NATS events, Temporal
   steps, active hooks/mods, check math, PageRank, TPE trials, and RAM/VRAM.

---

## 4. LM Studio-Style Model Manager & Safe On-Disk Uninstallation

### SPEC-00-MODMGR-001: Pluggable Seven-Slot Model Registry
All neural stages resolve dynamically through `../leviathan-vault/models/`
(`registry.json`) across seven pluggable slots (`embedding`, `reranker`,
`sparse_colbert`, `nli`, `extractive_qa`, `entity_ner`, `causal_lm`)—never
hardcoded model paths—within the `<= 2048 MB` C++23 `mmap` arena and `<= 3.8 GB`
sequential CUDA VRAM lease budget.

### SPEC-00-MODMGR-002: Safe Formats, SHA-256 Check & Checkpointed Downloads
The Model Manager (GUI & MCP) accepts ONLY verified `ONNX`, `GGUF`, and
`SafeTensors` files (`pickle` / `.pt` / arbitrary code weights are hard-blocked
per `LLM04`/`LLM05:2026`), validates `SHA-256`, tensor dimensions, tokenizer
compatibility, and disk headroom before activation, and downloads models via
chunk-checkpointed jobs supporting **Pause**, **Resume**, and **Repair**.

### SPEC-00-MODMGR-003: Fenced Hot-Swap & Safe On-Disk Deletion (Space Saver)
When a user or MCP agent switches a slot and clicks **Remove Model from Disk**:
1. Acquire a monotonic `fencing_token` and atomically point new requests to the
   replacement model slot (`O(1)` epoch swap).
2. Drain in-flight batches on the outgoing model under `absl::Mutex`
   `ABSL_GUARDED_BY` + `cudaEventSynchronize` until `active_leases == 0`.
3. Release Win32 `CreateFileMappingW` / `mmap` handles and CUDA buffers, delete
   the model directory from `../leviathan-vault/models/`, verify reclaimed SSD
   bytes, and update the CycloneDX AI/ML-BOM and audit log idempotently.

### SPEC-00-MODMGR-004: Zero-Downtime Shadow Re-Indexing on Embedding Swap
Swapping `embedding` or `sparse_colbert` launches a checkpointed Temporal
re-indexing workflow across all WordPress + XenForo `CorpusDocument` rows into
a shadow `model_generation_id` index (`O(N log N)` HNSW build), flipping live
search only after offline benchmark verification (`NDCG@10 >= 0.95`).

---

## 5. Boundary Edge-Case, Failure-Mode & STRIDE Threat Matrix

### SPEC-00-EDGE-001: Mandatory Failure, Race & Security Coverage

| ID | Edge Case / Failure Mode | STRIDE | Deterministic Recovery & Proof |
| :--- | :--- | :--- | :--- |
| E1 | 0-doc cold start on WP+XF boot | D | Safe defaults; 0 div-by-zero |
| E2 | Unsafe model format or bad SHA | T, E | Block pre-mmap; audit event |
| E3 | Delete model during CUDA batch | D, T | Fence token; wait leases == 0 |
| E4 | Crash mid-swap or mid-reindex | D | Resume shadow index via cursor |
| E5 | Faulty or slow (>5ms) user mod | D, E | Trip breaker; 1-click rollback |
| E6 | GUI + MCP concurrent mod edit | T, R | Optimistic version + fencing |
| E7 | Scraped WP/XF prompt injection | S, E | Escape untrusted text; GET-only |
| E8 | Critical/High CVE or full disk | T, D | Hard-block build; abort cleanly |

---

## 6. Measurable Definition of Done for `SPEC-00`

### SPEC-00-DOD-001: Charter Verification Criteria
1. `specs/00-enterprise-sdlc-sbom-and-extensibility-charter.md` passes UTF-8
   no-BOM and `LF`-only verification; Markdown is exempt from the non-Markdown
   line/width caps per `AGENTS.md` Section 5.
2. Every section defines traceable `SPEC-00-*` IDs covering SDLC, CycloneDX
   v1.7 SBOM/ML-BOM/CBOM, zero-hardcoding WP-style hooks/mods, Glass-Box UI +
   Pause/Resume/Repair jobs, LM Studio-style model swap + disk delete, 16 GB host / `<= 8 GB` app
   RAM / OBS / DAW budgets, and the STRIDE edge-case matrix.
3. All 6 builder skills and 12 in-session subagent reviewers (including
   `subagent-spec-review` and `subagent-security-review`) seal a valid Windows
   DPAPI `receipt.json` verified by `.githooks/pre-commit` and `pre-push`.
