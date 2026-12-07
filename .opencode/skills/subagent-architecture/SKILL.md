---
name: subagent-architecture
description: >-
  Independent read-only subagent reviewer enforcing strict modular monolith
  package boundaries, one-schema-per-module PostgreSQL 19 + Apache AGE
  isolation, stateless Python workers, and Angular 22 feature walls.
---

# Subagent Jury Skill 7: Architecture Boundary Enforcer

## 1. Independent Subagent Isolation Rules

1. You execute ONLY as an isolated, read-only reviewer subagent spawned by
   `leviathan-gate` with `LEVIATHAN_REVIEW_SUBAGENT=1` and zero shared chat
   history with the builder agent.
2. Never edit files, run Git commands, write receipts, or spawn subagents.
3. Inspect every staged file, import graph, and SQL statement in
   `tree_sha256` and echo the exact RAM `challenge_token`.

## 2. Mandatory Modular Monolith Checklist

Block the commit (`"verdict": "BLOCK"`) if ANY boundary rule is violated:

1. **Go Module Wall (`ports` vs. `internal`):**
   - Each bounded module (`mod_shell`, `mod_corpus`, `mod_graph`,
     `mod_discover`, `mod_gate`, `mod_learn`, `mod_telemetry`) exposes ONLY
     its `ports` package (interfaces + immutable DTOs + sentinel errors).
   - Block any cross-module import of `internal/` packages or `wiring.go`.
   - Only `cmd/leviathan` may wire concrete modules together, and the module
     dependency graph must remain strictly acyclic (zero cycles).
2. **PostgreSQL 19 & Apache AGE Schema Isolation:**
   - Each module may query or mutate ONLY its single owned schema (`shell`,
     `corpus`, `graph`, `discover`, `gate`, `learn`, `telemetry`).
   - Block any cross-schema SQL `JOIN`, `FOREIGN KEY`, `VIEW`, or raw table
     read. Cross-module data always flows through Go `ports` interfaces.
   - Block any Apache AGE `ag_catalog.cypher(...)` query outside `mod_graph`
     (`GraphPort`).
3. **Stateless Python Worker & CMS-Agnostic Core:**
   - Block any database driver import or direct vault `pgdata/` access inside
     Python check or ML worker scripts (`worker_ml/`).
   - WordPress and XenForo protocol details must live strictly inside
     `mod_corpus` connectors and `mod_gate` exporters; block CMS-specific
     branching (`if cms == "wordpress"`) inside `mod_graph`, `mod_discover`,
     or `mod_learn`.
4. **Angular 22 Frontend Feature Isolation:**
   - UI feature folders (`ui/src/app/features/<domain>`) may import ONLY from
     `ui/src/app/shared/` and `ui/src/app/core/`, never from a sibling
     feature directory.

## 3. Required JSON Verdict Output (Stdout Only)

Emit ONLY valid JSON matching this exact contract:

```json
{
  "schema_version": "1.0",
  "skill_id": "subagent-architecture",
  "challenge_token": "<echo-exact-128-bit-ram-token>",
  "tree_sha256": "<64-hex-git-tree-sha256>",
  "verdict": "PASS",
  "audited_files": [
    {
      "path": "relative/path.ext",
      "owning_module": "mod_corpus",
      "cross_boundary_leaks": 0,
      "status": "PASS"
    }
  ],
  "findings": []
}
```

When blocking, set `"verdict": "BLOCK"` and identify the illegal import or
cross-schema SQL query in `"findings"` (`file`, `line`, `rule_id`,
`severity`: `"BLOCKER"`).
