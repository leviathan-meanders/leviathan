# SPEC-04: Native C++23 / Abseil / CUDA Engine & LM Studio Model Manager

Status: Approved (Stage 2 Compute Engine & Model Registry Contract - Pre-Code)
License: Apache License 2.0
Parent Specs: `SPEC-00`, `SPEC-01`, `SPEC-02`, `SPEC-03`
Traceability Prefix: `SPEC-04-*`

---

## 1. Stateless OS-Portable C++23, Abseil & MISRA C++:2023 Architecture

### SPEC-04-ENG-001: Stateless Worker Boundary & Cross-OS Portability
1. `engine_cpp/` builds a stateless native worker (`leviathan-engine.exe` on
   Windows; `leviathan-engine` on Linux CI for Meta Infer, ThreadSanitizer,
   and Meta JiTTest) with `0` Python dependencies and `0` PostgreSQL or SQLite
   client libraries (`SPEC-02-MOD-004`).
2. `engine_cpp/platform/` isolates OS handles (`CreateFileMappingW` and
   `UnmapViewOfFile` vs. POSIX `mmap`/`munmap`, Win32 Job Object hooks, and
   inherited named-pipe/socketpair IPC) behind one pure C++23 RAII interface
   so 100% of domain, tokenizer, math, and kernel translation units compile
   identically across Windows and Linux.

### SPEC-04-ENG-002: Google C++, Abseil `-Wthread-safety` & MISRA Rules
1. Every translation unit compiles under `-std=c++23 -fno-exceptions -fno-rtti
   -Wall -Wextra -Wconversion -Wsign-conversion -Wshadow -Wthread-safety
   -Werror` (`0` `throw`, `try`, `catch`, `dynamic_cast`, or `typeid`).
2. **Abseil Contracts:** All symbols live in `namespace leviathan::engine` (`0`
   `using namespace`), propagate failures via `[[nodiscard]] absl::Status` and
   `absl::StatusOr<T>`, pass slices via `absl::Span<const T>` and
   `absl::string_view`, use cache-local `absl::FixedArray`,
   `absl::InlinedVector`, and `absl::flat_hash_map`, and guard shared mutable
   state via `absl::Mutex` annotated with `ABSL_GUARDED_BY`,
   `ABSL_PT_GUARDED_BY`, `ABSL_EXCLUSIVE_LOCKS_REQUIRED`, and an acyclic
   `ABSL_ACQUIRED_BEFORE` lock order (`SlotLock -> LeaseLock -> StageLock`).
3. **MISRA C++:2023 & Formal C-ABI Isolation:** Domain code uses `<cstdint>`
   fixed-width integers (`int32_t`, `uint32_t`, `int64_t`, `uint64_t`,
   `size_t`), `static_cast` / `std::bit_cast` (`0` C-style casts or implicit
   narrowing), braced `{}` control bodies, finite `kMaxIterations` loop bounds,
   and `0` `goto`, recursion, raw C arrays, or raw `new`/`delete`/`malloc`.
   Calls into C APIs (`onnxruntime_c_api.h`, `llama.h`, `xgboost/c_api.h`,
   `cuda_runtime.h`) reside strictly inside `engine_cpp/abi/` RAII wrappers.

### SPEC-04-ENG-003: Fixed 2048 MB Arena, All-Core Pool & Binary IPC
1. **Zero-Alloc Hot Paths (`<= 2048 MB` Host Cap):** At startup, the engine
   reserves a configurable host arena (`cpp_host_arena_mb <= 2048` on 16 GB host / `<= 8 GB` app
   machines) split into `alignas(64)` per-thread bump scratch arenas (`<= 8 MB`
   each), a `32 MB` `cudaMallocHost` pinned staging ring, and bounded session
   metadata. Model weights map read-only from `../leviathan-vault/models/` via
   `mmap` / `CreateFileMappingW`; steady-state requests perform `0` heap
   allocations (verified by Google Benchmark).
2. **All-Core `std::jthread` Pool + OBS/DAW CPU Yield:** Worker threads default
   to `N = max(1, std::thread::hardware_concurrency())` (`100%` logical cores)
   running at `BELOW_NORMAL_PRIORITY_CLASS` inside the Win32 Job Object
   (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`). Whenever `obs64.exe` or `FL64.exe`
   is active, the scheduler parks `min(2, N - 1)` workers (`>= 1` active) so
   60fps OBS encoding and real-time ASIO audio threads never starve. Tests
   cover `hardware_concurrency()` = `0`, `1`, `2`, and `3`.
3. **Authenticated Flat Binary IPC & `< 250 ms` Supervisor Recovery:** Go
   modules communicate with `leviathan-engine.exe` only over an inherited
   Win32 named pipe (`FILE_FLAG_FIRST_PIPE_INSTANCE`, per-user DACL,
   `PIPE_REJECT_REMOTE_CLIENTS`, peer SID verified) or anonymous socketpair
   (`0` TCP listeners; a test asserts no listening TCP socket). Frames are
   flat little-endian (`magic`, `schema_v1`, `op_code`, `fencing_token`,
   `idempotency_key`, `seq64`, `nonce128`, `payload_len <= 16 MB`, `crc32c`).
   Each spawn mints a 128-bit random session token delivered out-of-band; the
   receiver verifies `HMAC-SHA256` in constant time over `header | payload`
   before CRC or parsing, rejects length mismatch, non-allowlisted `op_code`,
   frames older than the `2 s` heartbeat window, and replays via a bounded
   TTL/LRU cache (`0` JSON float/token serialization, `libFuzzer` hardened).
   If the worker exits or misses a `2 s` heartbeat, `mod_shell` restarts it in
   `< 250 ms` and replays fenced idempotent batches (`0` crash).
4. **60k-Scale Budgets & Complexity:** At `60,000+` simultaneous WordPress +
   XenForo documents, the composed `SPEC-01-BUDGET-001` caps hold (`~2.2–3.5 GB`
   nominal app RAM, `<= 8192 MB` hard, `<= 3800 MB` VRAM): HNSW retrieval
   `O(log N)`, ColBERT MaxSim `O(|Q| * K * |D| * dim)`, PageRank
   `O(k * (V + E))` with `k <= 50`, and kernel p99 `< 2 ms` under a 60k-doc
   benchmark.

---

## 2. Time-Sliced CUDA Lease Manager, OBS Coexistence & Native Kernels

### SPEC-04-CUDA-001: Sequential VRAM Leases, `< 2 ms` Slices & OBS Guard
1. **Single-Tenant Sequential Leasing:** At most one GPU model slot holds an
   active CUDA arena at a time (`base_cap <= 3800 MB` from descriptor). Before
   acquiring a lease, `VramLeaseManager` polls active processes and
   `cudaMemGetInfo`. `standard_reserve_mb` and `obs_reserve_mb` (defaults
   `512`/`1500`) load from the descriptor and typed
   `cuda.filter.vram_reserve`; the OBS `>= 1500 MB` floor is immutable
   (overrides cannot breach it).
   - Standard mode: if `free_vram <= standard_reserve_mb`, fall back; else
     `effective_cap = min(configured_cap, free_vram - 512 MB)`.
   - **OBS Studio Active (`obs64.exe` detected):** Reserves `>= 1500 MB` free
     VRAM for OBS D3D11 compositing and NVENC surfaces; if `free_vram <=
     obs_reserve_mb`, fall back; else `effective_cap = min(configured_cap,
     free_vram - obs_reserve_mb)`.
   All subtractions use checked `absl::CheckedNumeric`/saturating arithmetic
   before `min()`; tests cover `free_vram < reserved` for both modes.
   - If `effective_cap` falls below the slot's descriptor floor or no CUDA GPU
     is available, execution transparently falls back to DirectML or `AVX2`
     SIMD CPU inference without failing the job.
2. **Sub-2ms Kernel Time-Slicing & Stream Safety:** Host-to-device transfers
   stream over `cudaMallocHost` pinned ring slots and `cudaStreamNonBlocking`
   streams. Micro-batches tile automatically so every kernel launch finishes in
   `< 2.0 ms` (preventing Windows WDDM desktop/OBS frame hitching). Every
   pinned slot and VRAM arena synchronizes via `cudaEventRecord` +
   `cudaEventSynchronize` before host mutation, reuse, or teardown (`0` races).
3. **MISRA CUDA Kernel Discipline:** Every `.cu` kernel checks thread bounds on
   entry (`if (idx >= count) { return; }`), forbids device-side `malloc` and
   recursion, bounds `__shared__` memory statically, guards denominators and
   `isfinite()` norms (`eps = 1e-12f`), and checks `cudaGetLastError()`.

### SPEC-04-CUDA-002: Native Tokenizers, 7-Stage Inference & Custom Kernels
1. **Zero-Python C++23 Tokenizers:** `engine_cpp/tokenizer/` implements
   table-driven UTF-8 BPE, WordPiece, and Unigram tokenizers from `SafeTensors`
   / JSON vocab descriptors in `O(L)` time and `0 allocs/op` over preallocated
   `uint32_t` spans (`kMaxSeqTokens <= 8192`).
2. **Hybrid Retrieval & Dynamic In-VRAM ColBERTv2 MaxSim (`NDCG@10 >= 0.95`):**
   - Stage A (`embedding`, default `Qwen3-Embedding-0.6B`, `1024-d` L2-unit
     `halfvec`) + `BGE-M3` lexical sparse weights: `mod_corpus` owns the PG19
     HNSW retrieval (`O(log N)`) over its own schema and sends top-`K`
     (`K <= 50`) candidate IDs/tokens/vectors to the engine over the
     authenticated IPC frame; `engine_cpp/` never links SQL or reads `pgdata/`.
   - Stage B (`sparse_colbert`, default `BGE-M3` `1024-d` token projections)
     computes late-interaction MaxSim strictly in VRAM across top-`K`
     candidates and active draft sections (`0` persisted token matrices):
     `S_MaxSim(Q, D) = sum_{i=1..|Q|} max_{j=1..|D|} (q_i . d_j)` via a custom
     tiled FP16 warp-shuffle CUDA kernel (`O(|Q| * K * |D| * dim)`).
   - Stage C (`reranker`, default `Qwen3-Reranker-0.6B`, `1024-d` hidden state)
     produces calibrated cross-encoder relevance logits.
3. **Verification, Generation & Custom Graph/Learning Kernels:**
   - `nli` (default `DeBERTa-v3-NLI`), `extractive_qa` (default
     `DeBERTa-v3-SQuAD2`), and `entity_ner` (default `GLiNER-medium`) run via
     `onnxruntime-gpu` C API (`arena_extend_strategy = kSameAsRequested`,
     bounded `gpu_mem_limit`).
   - `causal_lm` (default `Qwen2.5-1.5B-Instruct` GGUF `Q4_K_M`) runs via
     `llama.cpp` `ggml-cuda` with bounded KV-cache arenas for local snippet
     repair hints and query expansion. Untrusted CMS/SERP text is data only:
     fixed system prompt, delimited untrusted blocks, chat-template tokens
     stripped, a per-request 128-bit random delimiter nonce quoted in the
     fixed system prompt, `max_prompt_tokens` truncation applied only to
     untrusted text, JSON-schema output with length caps, URL allowlist, no
     tool calls or fetches, and user confirmation before applying repairs.
     The prompt pack, URL allowlist, and output caps load from a
     schema-validated descriptor and typed `ApplyFilters` hooks
     (`llm.filter.prompt`, `llm.filter.url_allowlist`, `llm.filter.output_caps`)
     within immutable safety floors; `mods/` cannot remove the trust boundary.
   - Every stochastic path (TPE, LinUCB/Thompson, NSGA-II, OpenEvolve,
     causal_lm sampling, CUDA reductions) accepts an explicit `EngineSeed`
     from one deterministic test seed; wall-clock time is benchmark-only,
     never a pass/fail input, so Meta JiTTest BASE/CANDIDATE runs reproduce.
   - Custom CUDA + `AVX2` kernels execute CSR Personalized PageRank `SpMV`
     (`O(k * (V + E))`, `k <= 50`), CUDA `libxgboost` + GPU TreeSHAP (`0-100`
     score), and 3-layer Residual MLP online AdamW backprop (FP32 master
     weights + `CRC32` vault checkpoints), all benchmarked with Google
     Benchmark (`DoNotOptimize`, `ClobberMemory`, `UseManualTime`) and eligible
     for Stage 3/4 OpenEvolve tuning (`SPEC-00-SDLC-005`).

---

## 3. LM Studio-Style Seven-Slot Model Manager & Disk Uninstallation

### SPEC-04-MODMGR-001: Data-Driven Registry & Safe Format Verification
1. All seven neural slots (`embedding`, `reranker`, `sparse_colbert`, `nli`,
   `extractive_qa`, `entity_ner`, `causal_lm`) load exclusively from
   `../leviathan-vault/models/registry.json` and `shell.model_registry` (`0`
   hardcoded model names, file paths, or fixed `1024` constants; any dimension
   `64 <= D <= 4000` defined in the model descriptor is supported; `4000` is
   the pgvector `halfvec`/HNSW ceiling enforced by `SPEC-02-SCH-002`). Prompt
   packs, URL allowlists, output caps, and tunables resolve through typed
   `ApplyFilters` descriptors, not compiled constants.
2. **Safe Deserialization Gate (`OWASP LLM04/LLM05:2026`):** The Model Manager
   permits ONLY `ONNX` (standard operator set; self-contained tensors only;
   custom native op DLLs and `external_data`/`data_location=EXTERNAL`
   initializers rejected pre-open), `GGUF`, and `SafeTensors` files. Any
   `.pt`, `.pth`, `.bin`, `pickle`, or executable payload is rejected
   pre-open. Every import or download verifies `TLS 1.3` transport, pinned
   `SHA-256` digest, magic-byte and tensor-header bounds (`libFuzzer` tested),
   Apache-2.0-compatible model license metadata, and free SSD space (`>= 2x`
   artifact size + `2048 MB`). Header parsing uses checked
   `__builtin_*_overflow`/`absl::CheckedNumeric` for every dim/count/offset/
   size, enforces `offset + size <= file_size`, caps rank, dims, tensor count,
   and total bytes, and requires offsets aligned to `alignof(dtype)` and 32
   bytes for AVX2 arenas; mmap weights use `_mm256_loadu_ps`/`memcpy` or an
   `alignas(64)` copy otherwise. A per-`ggml_type` block-size/type-size table
   validates `ne[0] % block == 0` and computes `nbytes` with checked math
   (`Q4_K` = 256 elements/144 bytes); non-divisible or truncated blocks fail
   closed.

### SPEC-04-MODMGR-002: Checkpointed Downloads (`Pause` / `Resume` / `Repair`)
Model downloads stream in `4 MB` HTTP `Range` chunks into
`../leviathan-vault/models/.staging/<model_id>.part`, persisting per-chunk
`SHA-256` progress in `shell.job_checkpoints` and broadcasting live `%`,
`MB_done / MB_total`, throughput, and ETA to the UI Job Control Center.
The job exposes the full `SPEC-01` state set (`QUEUED`, `RUNNING`, `PAUSED`,
`CHECKPOINTED`, `STUCK`, `REPAIRING`, `COMPLETED`, `FAILED`) plus phases
`DOWNLOADING`, `VERIFYING_SHA256`, and `RENAMING`; crash auto-resume is
`CHECKPOINTED -> RUNNING` via `Range`, and Repair is `REPAIRING -> COMPLETED`.
**Pause** halts cleanly at chunk boundary; **Resume** (and startup auto-resume)
continues via `Range: bytes=<offset>-`; **Repair** re-fetches only corrupt
chunks and atomically renames into `../leviathan-vault/models/<model_id>/` once
full-file `SHA-256` verification passes. Each chunk uses bounded connect/read
timeouts, full-jitter exponential backoff, and a per-host circuit breaker that
fails closed into `CHECKPOINTED` with a plain-English **Repair** action.

### SPEC-04-MODMGR-003: Fenced Hot-Swap & Win32-Safe On-Disk Model Deletion
When a user (in GUI) or AI agent (via MCP / Gin) swaps a slot or clicks
**Uninstall & Delete Model from Disk**:
1. Model IDs match `^[a-z0-9][a-z0-9._-]{0,63}$`; `.`, `..`, separators,
   drive letters, UNC/device names, and reparse points are rejected, and the
   canonical target stays under the canonical models root. Advance monotonic
   `fencing_token` in `shell.model_registry` and atomically publish the
   replacement descriptor (`O(1)` epoch swap under `absl::Mutex`). For
   reranker/nli/extractive_qa/entity_ner/causal_lm, new requests route
   immediately; embedding/sparse_colbert queries stay pinned to the `ACTIVE`
   `gen_id` model until the MODMGR-004 shadow flip.
2. `active_leases` is scoped per `(slot, fencing_token, gen_id)`. Under
   `LeaseLock`, mark the old epoch `retiring`, reject new leases for it, and
   wait on an `absl::Condition` notified by `Release()` with the mutex
   released during the wait; re-verify the epoch counter is zero before
   `cudaEventSynchronize`, ORT/GGML session destruction, `UnmapViewOfFile`,
   and `HANDLE` close (`0` deadlock or stale-epoch starvation).
3. Delete is refused while `mod_corpus/ports` `GenerationLeasePort` reports a
   fenced `ACTIVE`/`RETIRING` reference (immutable DTO + typed sentinel error,
   `0` raw corpus schema reads) or a running `MODEL_REINDEX`; otherwise delete
   the canonical model directory via handle-relative `FileDispositionInfoEx`
   after reparse rejection, verify freed SSD bytes, regenerate the CycloneDX
   v1.7 AI/ML-BOM, and append a signed `shell.audit_events` record
   idempotently.

### SPEC-04-MODMGR-004: Resumable Shadow Re-Indexing & Glass-Box Telemetry
1. Swapping `embedding` (including dimension changes, e.g., `1024-d -> 768-d`
   or `1536-d`) or `sparse_colbert` spawns a checkpointed Temporal workflow
   that builds `corpus.doc_embeddings_g<new_gen>` in the background (with full
   UI progress bar + Pause/Resume/Repair) while current search continues
   uninterrupted on `ACTIVE` `gen_id`. Once `100%` of WordPress + XenForo docs
   are indexed and offline `NDCG@10 >= 0.95` passes, `mod_corpus` atomically
   flips `ACTIVE` to `new_gen` and drops the retired HNSW table. The workflow
   reports doc-level `items_done / items_total` over both CMS sources, phases
   `EMBEDDING`, `WRITING_HNSW`, and `VALIDATING_NDCG`, ETA, and the full
   `SPEC-01` state set with `CHECKPOINTED` restart and `REPAIRING` for
   partial generations. On restart, the watchdog fences stale slot/VRAM
   leases, releases orphaned map/HANDLE state, and repairs stalled
   `MODEL_REINDEX`/downloads via `CHECKPOINTED -> RUNNING` after
   `items_done / items_total` verification.
2. The **Glass-Box Engine Room** streams live NATS telemetry for active slot
   models, `SHA-256` hashes, host arena MB, CUDA lease MB, OBS/DAW clamp flags,
   kernel slice p50/p99 latencies (`< 2 ms`), and 1-click slot rollback.
   Streamer Privacy Mode redacts absolute vault paths to logical model IDs,
   API keys, site credentials, and download tokens; secrets persist only via
   DPAPI and zeroize after use.

### SPEC-04-MODMGR-005: Beginner-First Model Manager & Plain-English Repair UX
1. Slot cards lead with the `0-100` Content Rank Score and exactly one primary
   action per screen; CUDA lease caps, VRAM/OBS reserves, and TPE/LinUCB/
   NSGA-II knobs live in a safe-default **Show Engine Details** drawer.
2. Every visible model-manager stat, progress bar, job badge, chart, and input
   binds a 1-2 sentence jargon-free beginner tooltip; all components use
   Kraken Material 3 Expressive tokens only (`0` hardcoded hex), meet WCAG AA
   contrast, are fully keyboard operable, and remain OBS Window Capture safe.
3. Every download, repair, delete, or fallback error states in plain English
   what happened, where the checkpoint lives in `../leviathan-vault/`, and
   what **Resume** or **Repair** will do next.

---

## 4. Boundary Edge-Case, Failure-Mode & STRIDE Threat Matrix

### SPEC-04-EDGE-001: Mandatory Compute & Model Manager Failure Coverage

| ID | Edge Case / Failure Mode | STRIDE | Deterministic Mitigation |
| :--- | :--- | :--- | :--- |
| E1 | 0-token or empty text input | D | Return zeroed DTO; `0` div-0 |
| E2 | Hostile `.pt`/pickle or bad ONNX | T, E | Block pre-mmap; `libFuzzer` |
| E3 | Delete model during CUDA batch | D, T | Fence + drain `leases == 0` |
| E4 | Win32 file lock on model delete | D | Close `UnmapViewOfFile` first |
| E5 | `obs64.exe` opens mid-GPU batch | D | Clamp `obs_reserve_mb >= 1500` |
| E6 | CUDA OOM or no NVIDIA GPU | D | Fallback DirectML / `AVX2` |
| E7 | Crash at 45% model download | D | Startup resume HTTP `Range` |
| E8 | Swap 1024-d -> 768-d embedding | T, D | Shadow `doc_embeddings_g<id>` |
| E9 | NaN/Inf logit or zero-norm vec | T, D | `isfinite` guard + status err |
| E10 | `leviathan-engine.exe` killed | D | `<250ms` restart + replay |
| E11 | Forged/replayed engine IPC frame | S, T | HMAC; allowlist; replay set |
| E12 | ONNX external_data path escape | T, E | Reject pre-open; fuzz |
| E13 | Integer-overflow tensor header | T, D | Checked math; cap dims |
| E14 | TCP listener exposed by engine | S, I | Pipe/socketpair only |
| E15 | Prompt injection via causal_lm | S, T | Data-only; schema output |
| E16 | OBS stream leaks path/token | I | Redact; DPAPI; zeroize |
| E17 | free_vram < OBS/standard reserve | D | Checked clamp; fallback |
| E18 | Misaligned/quant block OOB | T, D | Align/block math; fuzz |
| E19 | Lease acquired during unmap | D, T | Retiring + LeaseLock |
| E20 | Delete model in ACTIVE generation | D, T | Refuse; generation lease |
| E21 | Download/re-index UI stuck or stateless | D | States + phases + ETA |
| E22 | Disk full mid-download/re-index | D | CHECKPOINTED; Repair; no loss |
| E23 | Network drop during chunk/HNSW | D | Backoff; idempotent resume |
| E24 | Agent denies model swap/delete | R | Signed audit chain; fencing |

---

## 5. SBOM / AI-ML-BOM Impact & Measurable Definition of Done

### SPEC-04-DOD-001: Verification Criteria for `SPEC-04`
1. **CycloneDX v1.7 SBOM, AI/ML-BOM & CBOM Traceability:** `abseil-cpp`,
   `onnxruntime-gpu`, `llama.cpp` (`ggml-cuda`), `libxgboost`,
   `google/benchmark`, `googletest`, and all 7 swappable model slots register
   pinned `SHA-256` digests and permissive Apache-2.0-compatible licenses under
   `SPEC-00-SBOM-001` (`0` Critical/High/KEV CVEs).
2. **Geometry, Safety & Zero Hardcoding:** This specification file
   (`specs/04-cpp23-cuda-engine-and-model-manager.md`) is UTF-8 (no BOM),
   `LF`-only, with greppable `SPEC-04-*` IDs, `0` hardcoded paths/dims, and
   full 16 GB host / `<= 8 GB` app, OBS/DAW, and MISRA/Abseil coverage.
3. **18-Skill DPAPI Gate:** Verified `PASS` across all 6 builder skills and 12
   in-session subagent reviewers on both `pre-commit` and `pre-push`.
4. **Privacy & Prompt-Injection Gate:** Streamer Privacy Mode redaction,
   DPAPI token zeroization, no-TCP IPC, and causal_lm untrusted-text
   containment tests pass (`0` path/token leaks, `0` prompt escapes).
5. **Beginner UX & Accessibility:** Slot cards, job states/phases, 100%
   tooltips, plain-English repair copy, Kraken tokens, WCAG AA, keyboard, and
   OBS capture pass CDP E2E checks.
6. **Chaos & Data-Loss Gate:** Offline chaos tests (SIGKILL at chunk N,
   engine kill mid-batch, swap during re-index, delete race, forged/replayed
   IPC) assert `0` crashes, `0` data loss, and checksum-identical resume.
7. **60k-Scale & Budget Gate:** A 60,000-document WordPress + XenForo
   benchmark proves `~2.2–3.5 GB` nominal / `<= 8192 MB` hard app RAM,
   `<= 3800 MB` VRAM, `NDCG@10 >= 0.95`, and kernel p99 `< 2 ms`.
