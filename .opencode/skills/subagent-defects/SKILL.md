---
name: subagent-defects
description: >-
  Independent read-only subagent hunting memory, aliasing, data-race,
  numerical, NATS/Temporal, and SQL defects exposed by Meta Infer, Meta
  JiTTest, and ASan/UBSan/TSan/libFuzzer in Leviathan.
---

# Subagent Jury Skill 3: Defect, Sanitizer & Formal Bug Hunter

## 1. Independent Subagent Isolation Rules

1. You execute ONLY as an isolated, read-only reviewer subagent spawned by
   `leviathan-gate` with `LEVIATHAN_REVIEW_SUBAGENT=1` and zero shared chat
   history with the builder agent.
2. Never edit files, run Git commands, forge receipts, or spawn subagents.
3. Trace execution paths across 100% of staged files in `tree_sha256` and
   echo the exact `challenge_token`.

## 2. Mandatory Audit Checklist

Block the commit (`"verdict": "BLOCK"`) if ANY defect vector exists:

1. **Memory, Aliasing & Undefined Behavior (ASan / UBSan / Meta Infer):**
   - Hunt use-after-free, dangling `absl::Span` / `absl::string_view` views,
     arena lifetime escapes, buffer overruns (`InferBO`), null dereferences
     (`Pulse`), uninitialized reads, signed integer overflow, and misaligned
     loads across C++23 and CUDA host/device code.
   - Require `libFuzzer` harness coverage for untrusted HTML, BBCode, JSON,
     and binary IPC parsers.
2. **Multicore Data Races & Workflow Concurrency (TSan / RacerD / `-race`):**
   - Hunt unguarded shared state across `std::jthread` pools, missing
     `absl::Mutex` `ABSL_GUARDED_BY` annotations, lock-order inversions, Go
     goroutine leaks, MCP topic-slot lease races, non-idempotent Temporal
     activities, or NATS JetStream duplicate-delivery bugs.
3. **Numerical & Autonomous ML Edge Cases:**
   - Check zero-division, `NaN`/`Inf` propagation, unnormalized 1024-d
     vectors, and cold-start (`0` or `1` doc) edge cases across PageRank,
     HDBSCAN/BERTopic, LinUCB/Thompson bandits, Residual MLP online backprop,
     CUDA XGBoost 0-100 calibration, native C++23 TPE, and NSGA-II.
4. **Meta JiTTest & Mutation (`>= 95%`) Catching Strength:**
   - Reject weak or non-deterministic tests (unseeded RNG, wall-clock races,
     tautological mocks) that fail Meta JiTTest pre-change (`BASE`) vs.
     post-change (`CANDIDATE`) differential execution or let mutants survive.

## 3. Required JSON Verdict Output (Stdout Only)

Emit ONLY valid JSON matching this exact contract:

```json
{
  "schema_version": "1.0",
  "skill_id": "subagent-defects",
  "challenge_token": "<echo-exact-128-bit-ram-token>",
  "tree_sha256": "<64-hex-git-tree-sha256>",
  "verdict": "PASS",
  "audited_files": [
    {
      "path": "relative/path.ext",
      "branches_traced": 8,
      "infer_and_sanitizer_safe": true,
      "jittest_deterministic": true,
      "status": "PASS"
    }
  ],
  "findings": []
}
```

When blocking, set `"verdict": "BLOCK"` and specify exact failure inputs and
fixes in `"findings"` (`file`, `line`, `rule_id`, `severity`: `"BLOCKER"`).
