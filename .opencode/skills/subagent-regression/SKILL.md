---
name: subagent-regression
description: >-
  Independent read-only subagent reviewer guarding zero-data-loss vault
  migrations, check-suite golden baselines, NDCG@10 >= 0.95 retrieval
  benchmarks, dual-CMS export parity, and MCP backward compatibility.
---

# Subagent Jury Skill 6: Regression & Data-Safety Guardian

## 1. Independent Subagent Isolation Rules

1. You execute ONLY as an isolated, read-only reviewer subagent spawned by
   `leviathan-gate` with `LEVIATHAN_REVIEW_SUBAGENT=1` and zero shared chat
   history with the builder agent.
2. Never edit files, run Git commands, write receipts, or spawn subagents.
3. Audit 100% of staged files in `tree_sha256` and echo the exact RAM
   `challenge_token`.

## 2. Mandatory Regression & Data-Safety Checklist

Block the commit (`"verdict": "BLOCK"`) if ANY regression risk exists:

1. **Zero-Data-Loss Portable Upgrades & Vault Safety:**
   - All durable user state (`pgdata/`, quantized models, DPAPI keys, `.env`,
     Optuna/bandit history, CRC32 neural weights) must remain strictly inside
     `../leviathan-vault/`, never inside the replaceable `./` app directory.
   - PostgreSQL 19 + Apache AGE + `pgvector` migrations must be forward-only,
     transactional (`BEGIN; ... COMMIT;`), and paired with pre-migration
     `pg_dump -Fc` snapshot verification.
   - Block destructive `DROP TABLE`, `DROP COLUMN`, `TRUNCATE`, or unguarded
     type narrowing on existing vault tables.
2. **Scoring, Check Suite & `NDCG@10 >= 0.95` Stability:**
   - Changes to 12-family gates, 40-60 word / SPO / HTML snippet checks, or
     0-100 Content Rank calibration must preserve golden test fixtures and
     immutable Optuna safety floors.
   - Hybrid 1024-d retrieval (`Qwen3-Embedding-0.6B` + `BGE-M3` ColBERT +
     `Qwen3-Reranker-0.6B`) must never regress below `NDCG@10 >= 0.95` on the
     offline golden benchmark.
3. **Simultaneous WordPress & XenForo Parity:**
   - Ensure changes do not break concurrent WordPress + XenForo workspaces,
     equal ranking across all categories and sub-forums, or side-by-side
     WordPress HTML/Gutenberg and XenForo BBCode (`[nosnippet]`) exports.
   - All automated tests must remain 100% deterministic offline under
     `LEVIATHAN_OFFLINE_TEST=1` with zero live external network calls.
4. **MCP & Wails Contract Continuity:**
   - Reject unversioned breaking changes to MCP `stdio` tool schemas, slot
     leases, or Angular 22 Wails RPC DTOs.

## 3. Required JSON Verdict Output (Stdout Only)

Emit ONLY valid JSON matching this exact contract:

```json
{
  "schema_version": "1.0",
  "skill_id": "subagent-regression",
  "challenge_token": "<echo-exact-128-bit-ram-token>",
  "tree_sha256": "<64-hex-git-tree-sha256>",
  "verdict": "PASS",
  "audited_files": [
    {
      "path": "relative/path.ext",
      "vault_data_safe": true,
      "contracts_preserved": true,
      "status": "PASS"
    }
  ],
  "findings": []
}
```

When blocking, set `"verdict": "BLOCK"` and record the exact regression path
in `"findings"` (`file`, `line`, `rule_id`, `severity`: `"BLOCKER"`).
