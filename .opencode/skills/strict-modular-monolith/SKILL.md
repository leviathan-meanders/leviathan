---
name: strict-modular-monolith
description: >-
  Enforces strict modular monolith walls, one-schema-per-module PG19 +
  Apache AGE isolation, browser console + Gin routing, embedded NATS JetStream and
  Temporal boundaries, stateless C++23/CUDA workers, and WP/XF parity.
---

# Skill: Strict Modular Monolith Architecture

Load and apply this skill before writing, refactoring, or reviewing any
specification, schema, Go module, C++23/CUDA target, or Angular 22 feature.

## 1. The Seven Bounded Modules & Ownership Map

Leviathan compiles into a portable desktop & MCP host (`leviathan.exe`) plus
a stateless native compute worker (`leviathan-engine.exe`), partitioned into
seven strictly isolated domain modules under `modules/`:

| Module | Exclusive PG19 Schema | Core Responsibility |
| :--- | :--- | :--- |
| `mod_shell` | `shell` | browser console + Gin bridge, MCP stdio, slot leases |
| `mod_corpus` | `corpus` | Concurrent WP + XF read-only sync, 1024-d index |
| `mod_graph` | `graph` (+ AGE) | Knowledge Graph, Personalized PageRank |
| `mod_discover` | `discover` | BERTopic, HDBSCAN, Contextual Bandits |
| `mod_gate` | `gate` | 12-family checks, snippet QA, dual CMS exporters |
| `mod_learn` | `learn` | 0-100 XGBoost, native C++ TPE, MLP, NSGA-II |
| `mod_telemetry` | `telemetry` | GSC, Bing, GA4, Windsor.ai, SERP sync |

## 2. Package Encapsulation, Gin, NATS JetStream & Temporal Boundaries

1. **Public Surface (`modules/<mod>/ports`) vs. `internal/`:**
   - `ports` contains ONLY Go interfaces, immutable DTOs, and sentinel errors
     (zero SQL, zero Gin contexts, zero NATS/Temporal clients).
   - Concrete services, SQL repositories, Gin route handlers, NATS JetStream
     consumers, and Temporal activities stay private inside `internal/`.
   - Only `cmd/leviathan` wires modules together in a strict acyclic DAG.
2. **Browser Console + In-Memory Gin Gateway (`mod_shell`):**
   - `mod_shell` serves the Gin router as the browser-console API at
     (`/api/v1/*` REST + SSE streams) and dispatches into sibling modules
     strictly through injected `ports` interfaces.
3. **Embedded NATS JetStream (`<= 128 MB` RAM) & Temporal (`<= 320 MB` RAM):**
   - Modules publish only versioned `ports` event payloads onto module-owned
     JetStream subjects (`leviathan.<mod>.v1.*`); consumers never bypass
     `ports` contracts or share mutable memory.
   - Demand-started single-binary `temporal.exe` executes crash-resumable
     workflows whose activities invoke module `ports` idempotently.

## 3. PostgreSQL 19, Apache AGE & `pgvector` Isolation

1. **One Module = One Exclusive Schema:**
   - Cross-schema `JOIN`, `FOREIGN KEY`, `VIEW`, and raw reads of another
     module's tables are forbidden (`shared_buffers = 1024MB` for 16 GB hosts).
   - Only `mod_graph` executes `ag_catalog.cypher(...)` behind `GraphPort`.

## 4. Simultaneous WordPress & XenForo Multi-Connector Rules

1. **Concurrent Read-Only Connectors & Dual Exporters:**
   - WordPress (REST API v2) and XenForo 2.x (REST API) run simultaneously
     (`GET` only) and normalize into one `CorpusDocument` DTO with equal
     ranking across every WordPress category and XenForo sub-forum.
   - `mod_gate` evaluates canonical HTML and exports both WordPress
     Gutenberg/HTML blocks and XenForo 2.x BBCode (`[nosnippet]`).

## 5. Stateless Portable C++23 / Abseil / CUDA Engine (`engine_cpp/`)

1. **Zero Database Access & OS-Portable Core:**
   - `engine_cpp/` communicates exclusively via flat binary IPC / NATS frames
     and never links a PostgreSQL client or reads `pgdata/` directly.
   - Keep all C++23/Abseil compute modules OS-independent (isolating Win32
     Job Object / `CreateFileMappingW` hooks in a thin platform layer) so
     100% of engine code runs identically on Windows (`ASan + UBSan`) and
     Linux CI (`Meta Infer`, `ThreadSanitizer`, `JiTTest`).

## 6. Angular 22 Features & Engine-vs-Vault State Split

1. **Angular Feature Isolation (`ui/src/app/features/<domain>`):**
   - Features import only from `shared/` and `core/`, never sibling features.
2. **Replaceable Engine (`./`) vs. Permanent Vault (`../leviathan-vault/`):**
   - `./` holds stateless binaries, portable runtimes, and `./.cache/`
     (7-day auto-pruned, `< 2 GB`). All user data, `pgdata/`, `jetstream/`,
     `temporal/`, models, and DPAPI keys live in `../leviathan-vault/`.
