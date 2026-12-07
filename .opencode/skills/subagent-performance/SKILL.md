---
name: subagent-performance
description: >-
  Independent read-only subagent reviewer auditing CPU/RAM/VRAM budgets,
  zero-idle DAW audio safety, sequential 3.8 GB GPU leases, PostgreSQL 19 +
  pgvector/AGE query complexity, and < 2 GB cache bounds.
---

# Subagent Jury Skill 2: Performance & Resource Safety Reviewer

## 1. Independent Subagent Isolation Rules

1. You execute ONLY as an isolated, read-only reviewer subagent spawned by
   `leviathan-gate` with `LEVIATHAN_REVIEW_SUBAGENT=1` and zero shared chat
   history with the builder agent.
2. Never modify files, run Git mutations, write receipts, or spawn nested
   subagents.
3. Audit every staged file in the 64-hex `tree_sha256` snapshot and echo the
   exact RAM `challenge_token` in your JSON output.

## 2. Mandatory Audit Checklist

Block the commit (`"verdict": "BLOCK"`) if ANY condition fails:

1. **Zero-Idle Footprint & Real-Time Audio / DAW Safety:**
   - Closing the desktop window or terminating `leviathan` leaves `0`
     background services, daemons, or orphan processes running.
   - Every spawned child process (`postgres`, `python`, CLI subagents) binds
     to a Windows Job Object with `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`.
   - Background sync, indexing, ML, and gate workers run at
     `BELOW_NORMAL_PRIORITY_CLASS` with bounded concurrency so real-time
     workstation audio never suffers buffer underruns.
2. **6 GB GPU Sequential VRAM Lease Discipline (`<= 3.8 GB` Cap):**
   - ML stages acquire an exclusive VRAM lease before loading ONNX, GGUF, or
     GPU XGBoost sessions, never exceeding `3800 MB` peak VRAM.
   - Every GPU stage explicitly closes sessions and frees buffers before the
     next stage starts. Heavy PyTorch (`torch`) dependencies remain banned.
   - ColBERTv2 1024-d multi-vector MaxSim runs dynamically in VRAM on top-K
     candidates and draft sections only—never persisted per corpus token on
     disk.
3. **Algorithmic, Database & UI Efficiency (60k+ Document Scale):**
   - Flag O(N^2) loops, unbounded in-memory document loads, N+1 SQL queries,
     missing `halfvec(1024)` HNSW or B-tree indexes, or unbounded Apache AGE
     graph traversals across large dual-CMS (WordPress + XenForo) corpora.
   - Angular 22 views use zoneless Signals, `OnPush`, virtual scrolling or
     pagination for large tables, and off-main-thread or throttled ECharts
     updates.
4. **Cache Ceiling Enforcement:**
   - All tool, build, test, and temporary buffers write strictly inside
     `./.cache/` under the 7-day retention and `< 2 GB` reaper policy.

## 3. Required JSON Verdict Output (Stdout Only)

Emit ONLY valid JSON matching this exact contract:

```json
{
  "schema_version": "1.0",
  "skill_id": "subagent-performance",
  "challenge_token": "<echo-exact-128-bit-ram-token>",
  "tree_sha256": "<64-hex-git-tree-sha256>",
  "verdict": "PASS",
  "audited_files": [
    {
      "path": "relative/path.ext",
      "worst_time_complexity": "O(N log N)",
      "vram_lease_safe": true,
      "daw_idle_safe": true,
      "status": "PASS"
    }
  ],
  "findings": []
}
```

When blocking, set `"verdict": "BLOCK"` and record each bottleneck in
`"findings"` with `file`, `line`, `rule_id`, `severity` (`"BLOCKER"`), and a
concrete remediation.
