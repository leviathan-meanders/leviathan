---
name: strict-modular-monolith
description: >-
  Enforces strict modular monolith package walls, one-schema-per-module
  PostgreSQL 19 + Apache AGE isolation, acyclic composition-root wiring,
  simultaneous WordPress/XenForo adapter parity, and Engine-vs-Vault state
  separation in Leviathan.
---

# Skill: Strict Modular Monolith Architecture

Load and apply this skill alongside `strict-language-rules` before writing,
refactoring, or reviewing any specification, schema, Go package, Angular 22
feature, or Python worker contract in Leviathan.

## 1. The Seven Bounded Modules & Ownership Map

Leviathan is a single deployable desktop & MCP binary partitioned into seven
strictly isolated domain modules under `modules/`:

| Module | Exclusive PG19 Schema | Core Responsibility |
| :--- | :--- | :--- |
| `mod_shell` | `shell` | Wails UI bridge, MCP stdio server, slot leases |
| `mod_corpus` | `corpus` | Concurrent WP + XF read-only sync, 1024-d index |
| `mod_graph` | `graph` (+ AGE) | Knowledge Graph, Personalized PageRank |
| `mod_discover` | `discover` | BERTopic, HDBSCAN, Contextual Bandits |
| `mod_gate` | `gate` | 12-family checks, snippet QA, dual CMS exporters |
| `mod_learn` | `learn` | 0-100 XGBoost, Optuna TPE, Residual MLP, NSGA-II |
| `mod_telemetry` | `telemetry` | GSC, Bing, GA4, and SERP snapshot sync |

## 2. Package Encapsulation (`ports` vs. `internal`)

1. **Public Surface (`modules/<mod>/ports`):**
   - Contains ONLY consumer-facing Go interfaces, immutable DTO structs,
     value objects, and typed domain sentinel errors.
   - Must contain zero SQL queries, zero HTTP/RPC clients, and zero mutable
     state.
2. **Private Implementation (`modules/<mod>/internal/...`):**
   - Holds all domain services, PostgreSQL repositories, CMS connectors,
     subprocess adapters, and SQL migrations.
   - Go's compiler enforces `internal/` visibility; sibling modules are
     forbidden from importing anything outside `modules/<other>/ports`.
3. **Single Composition Root (`cmd/leviathan`):**
   - Concrete module constructors live in `modules/<mod>/wiring.go`, return
     `ports` interfaces, and may ONLY be called by `cmd/leviathan`.
   - Modules communicate exclusively through injected `ports` interfaces in a
     strict Directed Acyclic Graph (DAG). Circular dependencies are banned.

## 3. PostgreSQL 19, Apache AGE & `pgvector` Isolation

1. **One Module = One Exclusive Schema:**
   - Every module may read and write ONLY its own PostgreSQL schema.
   - Cross-schema `JOIN`, cross-schema `FOREIGN KEY`, cross-schema `VIEW`,
     and direct SQL reads of another module's tables are strictly forbidden.
2. **Cross-Module Data Exchange:**
   - To read data owned by another module, call that module's Go `ports`
     interface and pass immutable DTOs or stable UUID/URI identifiers.
3. **Apache AGE Knowledge Graph Encapsulation:**
   - Only `mod_graph` may execute openCypher (`ag_catalog.cypher(...)`) or
     mutate property-graph vertices and edges behind `GraphPort`.
   - Sibling modules query PageRank authority scores and entity neighborhoods
     strictly via `mod_graph/ports`.

## 4. Simultaneous WordPress & XenForo Multi-Connector Rules

1. **Concurrent Read-Only Connectors (`mod_corpus/internal/connectors`):**
   - WordPress (REST API v2) and XenForo 2.x (REST API) run concurrently in
     the same workspace behind a unified `CMSConnector` interface.
   - Connectors are strictly read-only (`GET` / read queries only); never
     implement remote create, update, merge, redirect, or delete endpoints.
2. **CMS-Agnostic Core Domain:**
   - Connectors normalize WordPress posts/pages and XenForo threads into a
     single canonical `CorpusDocument` DTO with equal ranking eligibility
     across every WordPress category and XenForo sub-forum.
   - Downstream modules (`mod_graph`, `mod_discover`, `mod_learn`) operate on
     canonical documents and URLs without `if cms == "wordpress"` branching.
3. **Dual-Format Output Exporters (`mod_gate/internal/exporters`):**
   - All 12-family gates and snippet checks evaluate canonical rendered HTML.
   - Exporters transform verified drafts into both WordPress Gutenberg/HTML
     blocks and XenForo 2.x BBCode (`[nosnippet]` / `<span data-nosnippet>`).

## 5. Stateless Python Worker & Sequential VRAM Boundary

1. **Zero Database Access from Python:**
   - Python check and ML runners (`worker_ml/`) are pure stateless workers
     invoked over stdin/stdout or local pipe JSON-RPC.
   - Python code MUST NEVER import a PostgreSQL driver (`psycopg`, `asyncpg`)
     or read/write `leviathan-vault/pgdata` directly.
2. **Sequential VRAM Lease Contract:**
   - Go orchestrators acquire a single GPU lease before invoking an ML stage
     (`<= 3.8 GB` VRAM cap) and require deterministic session unload receipts
     before launching the next stage.

## 6. Angular 22 Frontend Feature Boundaries

1. **Domain-Aligned Feature Folders (`ui/src/app/features/<domain>`):**
   - UI features mirror backend domains (`setup`, `dashboard`, `corpus`,
     `graph`, `discover`, `gate`, `learn`, `telemetry`).
   - A feature folder may import from `ui/src/app/shared/` (M3 Expressive UI
     primitives, tooltip catalog, ECharts builders) and `ui/src/app/core/`
     (typed Wails RPC gateways), NEVER from a sibling feature folder.

## 7. Portable Engine vs. External Vault State Split

1. **Replaceable Engine (`./`):**
   - Holds only stateless binaries, bundled portable runtimes
     (`runtime/pgsql`, `runtime/python`), static UI assets, and `./.cache/`
     (ephemeral, 7-day auto-pruned, `< 2 GB`).
2. **Permanent User Vault (`../leviathan-vault/`):**
   - Holds `pgdata/`, quantized 1024-d ONNX/GGUF models, DPAPI signing keys,
     `.env` credentials, `policy/skills.lock`, and `pg_dump` backups.
   - No module may store durable user state inside `./`, guaranteeing
     zero-data-loss binary upgrades.

## 8. Mandatory Modular Boundary Checklist

Before finishing any spec or code change, verify all five rules:
1. Zero imports target another module's `internal/` package or `wiring.go`.
2. Zero SQL statements reference a schema not owned by the calling module.
3. Python worker contracts remain stateless with zero direct DB connections.
4. WordPress and XenForo remain concurrent, read-only, and equally ranked.
5. All durable data writes resolve to the external vault, never `./`.
