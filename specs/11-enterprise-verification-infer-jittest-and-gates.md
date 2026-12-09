# SPEC-11: Enterprise Verification, Fast Gate Reuse and Hard Gates

Status: Draft (Stage 2 Gate Speedup - Pre-Code)
License: Apache License 2.0
Parent Specs: `SPEC-00` through `SPEC-10`
Traceability Prefix: `SPEC-11-*`

---

## 1. Fast Gate Problem and Strict Speedup Goals

### SPEC-11-GATE-001: Problem Statement and Non-Goals
1. **Observed cost:**
   - `scripts/gate/check-geometry.ps1` scans every tracked file on each
     gate step, not only changed files.
   - All 12 reviewer skills re-read the same files, so one change is
     checked 12 times from zero.
   - One small edit throws away all 12 prior PASS notes.
2. **Goals:**
   - Keep 18 of 18 skills required with zero findings for PASS.
   - Keep 64-hex tree binding, per-skill challenge tokens and DPAPI HMAC.
   - Make small commits check only changed files plus proof for the rest.
   - Keep peak juror fan-out at 4 to protect live capture work.
3. **Non-goals:**
   - No skill is removed and no threshold is lowered.
   - No bypass flag and no unsigned cache is accepted.

### SPEC-11-GATE-002: Shared Single Prescan Per Tree
1. `scripts/gate/issue-challenge.ps1` runs geometry once per tree and
   writes `.cache/reviews/<tree>/prescan.json`.
2. The prescan lists each required file with its Git blob id, byte size,
   line count and max line length.
3. All 12 jurors receive the same prescan file as input, so only one
   full scan runs per tree.
4. Jurors still attest every required file in `audited_files` and still
   echo the exact `challenge_token` and `tree_sha256`.

### SPEC-11-GATE-003: File-Level Reuse With Proof (Strict)
1. Reuse is per file, never per tree. A file is reusable only when its
   Git blob id is byte identical between the current tree and a prior
   sealed tree.
2. A reused entry uses `"status": "REUSED"` with `reused_from_tree` and
   `blob_sha256` proof fields inside the normal `1.0` verdict contract.
3. `scripts/gate/seal-receipt.ps1` accepts `REUSED` only when all hold:
   - The prior `receipt.json` exists and its DPAPI HMAC verifies.
   - The prior receipt uses the same `skills.lock` hash.
   - The current blob id equals the prior blob id and the claimed id.
   - The same skill passed the same path with `PASS` in the prior tree.
   - The verdict for the new tree has `PASS`, zero findings, the new
     token and the new tree id.
4. Chains are one hop only. A `REUSED` entry may only point at a prior
   `PASS`, never at another `REUSED`. This forces a fresh read at least
   once per file per grounding receipt.
5. Any missing proof fails closed. A pruned cache, a changed file, or a
   bad HMAC forces a fresh `PASS` audit for that file.

### SPEC-11-GATE-004: Mandatory Invalidation Rules
1. A `skills.lock` change forces a full fresh run. No reuse is allowed
   across a lock change.
2. A `specs/*` change forces `subagent-spec-review` and
   `subagent-architecture` to fresh `PASS` all files with zero reuse.
3. A governance change under `.githooks/`, `scripts/gate/`, `AGENTS.md`,
   or `.opencode/skills/` forces all 12 skills to fresh `PASS`.
4. Host resource bounds stay unchanged: 16 GB host, app Job Object
   `<= 8192 MB` (`~2.2-3.5 GB` nominal), sequential CUDA lease
   `<= 3.8 GB` (`< 2 ms` slices), OBS plus DAW reserve `>= 1.5 GB`
   VRAM and 2 threads.

### SPEC-11-GATE-005: Tokens, Receipts and Concurrency
1. Challenge tokens stay 128-bit random per skill per tree and stay
   bound by `challenge|mode|tree|lock|files|tokens` HMAC.
2. Receipts stay `receipt|v1|tree|lock|builder|verdicts` HMAC with all
   12 verdict hashes recorded.
3. Builder attestation still checks all 6 builder skill hashes against
   `policy/skills.lock`.
4. Reviewer fan-out stays at most 4 at once. Fast high catch jurors run
   first and a `BLOCK` stops the wave at once.
5. `scripts/gate/verify-receipt.ps1` is unchanged. It still checks 12
   hashes, file intactness and receipt HMAC on `pre-commit` and
   `pre-push`.

---

## 2. SBOM, CBOM and Privacy Impact

### SPEC-11-SBOM-001: No Supply Chain Change
1. No new runtime dependency is added by this spec. The gate stays on
   inbox PowerShell plus Git plus DPAPI.
2. CycloneDX v1.7 SBOM, AI/ML-BOM and CBOM outputs are unchanged.
3. Privacy scanning stays exact. Banned terms, path leak and key armor
   checks still run on every gate step.

---

## 3. Boundary Edge-Case, Failure-Mode and STRIDE Matrix

### SPEC-11-EDGE-001: Reuse Safety Coverage

| ID | Edge Case / Failure Mode | STRIDE | Deterministic Recovery and Proof |
| :--- | :--- | :--- | :--- |
| `E01` | Attacker edits one file but copies an old PASS note | T, R | Blob id mismatch forces fresh audit. Seal rejects the receipt. |
| `E02` | Attacker replays an old verdict token on a new tree | S, R | Token and tree check fails. Seal throws before HMAC. |
| `E03` | Cache entry was pruned by age or size rules | D | Missing prior receipt fails closed to fresh PASS. |
| `E04` | `skills.lock` changed after prior PASS | T | Lock hash check fails. All reuse is denied for the tree. |
| `E05` | Spec wording changed, changing code meaning | T, D | Spec-review and architecture jurors must fresh PASS all files. |
| `E06` | Prior receipt HMAC does not verify | T, I | Prior receipt is ignored. Affected files need fresh PASS. |
| `E07` | `REUSED` points at another `REUSED` (long chain) | T, R | Seal rejects chains longer than one hop. |
| `E08` | Two writers race on the same tree | D, R | Single writer lock holds. Second seal fails on token or tree. |
| `E09` | Tooling script changed without lock update | T | Maintainer re-seals `policy/tooling.lock` plus HMAC first. |
| `E10` | Empty file set or missing verdict file | D | Seal throws missing file before any HMAC work. |

---

## 4. Definition of Done

### SPEC-11-DOD-001: Verification Criteria for `SPEC-11`
1. **Twelfth spec file present:** `specs/11-*` exists so `specs/00`
   through `specs/11` satisfy the spec-first gate.
2. **Strict reuse gate:** `seal-receipt.ps1` accepts `PASS` or proven
   `REUSED` per file, keeps 12 of 12 PASS verdicts with zero findings,
   and rejects all unproven reuse.
3. **Encoding and privacy:** File is UTF-8 without BOM with Unix `LF`
   line endings, zero banned terms and zero key material.
4. **18-skill gate:** Change verifies `PASS` across all 6 builder
   skills and all 12 reviewer skills on staged and `HEAD` checks.
