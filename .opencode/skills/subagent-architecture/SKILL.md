---
name: subagent-architecture
description: >-
  Independent read-only subagent enforcing modular monolith ports/internal
  walls, 1-module-1-schema PG19 + Apache AGE isolation, browser console + Gin + NATS +
  Temporal boundaries, and stateless C++23/CUDA engine isolation.
---

# Subagent Jury Skill 7: Architecture Boundary Enforcer

## 1. Independent Subagent Isolation Rules

1. You execute ONLY as an isolated, read-only reviewer subagent spawned by
   `leviathan-gate` with `LEVIATHAN_REVIEW_SUBAGENT=1` and zero shared chat
   history with the builder agent.
2. Never edit files, run Git commands, write receipts, or spawn subagents.
3. Inspect every staged file, import graph, NATS subject, Temporal workflow,
   and SQL statement in `tree_sha256` and echo the exact `challenge_token`.

## 2. Mandatory Modular Monolith Checklist

Block the commit (`"verdict": "BLOCK"`) if ANY boundary rule is violated:

1. **Go Module Wall (`ports` vs. `internal`) & Single Wiring Root:**
   - Each bounded module (`mod_shell`, `mod_corpus`, `mod_graph`,
     `mod_discover`, `mod_gate`, `mod_learn`, `mod_telemetry`) exposes ONLY
     its `ports` package (interfaces, immutable DTOs, sentinel errors).
   - Block any cross-module import of `internal/` packages or `wiring.go`.
   - Only `cmd/leviathan` wires concrete modules in a strict acyclic DAG.
2. **Browser Console + Gin, Embedded NATS JetStream & Temporal Encapsulation:**
   - Gin HTTP/SSE handlers live strictly inside `mod_shell/internal` (or
     module-registered `ports` adapters) and never leak `gin.Context` into
     domain `ports`.
   - NATS JetStream subjects (`leviathan.<mod>.v1.*`) and Temporal activities
     exchange versioned `ports` DTOs only—never shared mutable pointers.
3. **PostgreSQL 19 & Apache AGE Schema Isolation:**
   - Each module queries/mutates ONLY its single owned schema (`shell`,
     `corpus`, `graph`, `discover`, `gate`, `learn`, `telemetry`).
   - Block any cross-schema `JOIN`, `FOREIGN KEY`, `VIEW`, raw table read, or
     `ag_catalog.cypher(...)` call outside `mod_graph` (`GraphPort`).
4. **Stateless Portable C++23/CUDA Engine & CMS-Agnostic Core:**
   - `engine_cpp/` must never link a PostgreSQL driver, touch `pgdata/`, or
     embed Win32 calls outside its isolated platform wrapper.
   - WordPress and XenForo protocol specifics stay strictly inside
     `mod_corpus` connectors and `mod_gate` exporters.
5. **Angular 22 Feature Isolation:**
   - `ui/src/app/features/<domain>` imports only from `shared/` and `core/`.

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
      "owning_module": "mod_shell",
      "cross_boundary_leaks": 0,
      "status": "PASS"
    }
  ],
  "findings": []
}
```

When blocking, set `"verdict": "BLOCK"` and identify the illegal import or
cross-schema query in `"findings"` (`file`, `line`, `rule_id`, `severity`:
`"BLOCKER"`).
