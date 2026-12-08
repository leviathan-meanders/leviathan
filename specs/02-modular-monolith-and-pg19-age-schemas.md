# SPEC-02: Modular Monolith Boundaries & PG19 + Apache AGE Schemas

Status: Approved (Stage 2 Schema & Module Contract - Pre-Code)
License: Apache License 2.0
Parent Specs: `SPEC-00`, `SPEC-01`
Traceability Prefix: `SPEC-02-*`

---

## 1. Seven-Module Acyclic DAG & Strict Ports Encapsulation

### SPEC-02-MOD-001: Bounded Modules, Exclusive Schemas & Roles
Leviathan partitions backend domain logic into seven bounded Go modules under
`modules/`, each owning one exclusive PostgreSQL 19 schema and DB role:

| Module | Public Ports Path | Schema | DB Role |
| :--- | :--- | :--- | :--- |
| `mod_shell` | `mod_shell/ports` | `shell` | `role_shell` |
| `mod_corpus` | `mod_corpus/ports` | `corpus` | `role_corpus` |
| `mod_graph` | `mod_graph/ports` | `graph` (+AGE) | `role_graph` |
| `mod_discover` | `mod_discover/ports` | `discover` | `role_discover` |
| `mod_gate` | `mod_gate/ports` | `gate` | `role_gate` |
| `mod_learn` | `mod_learn/ports` | `learn` | `role_learn` |
| `mod_telemetry` | `mod_telemetry/ports` | `telemetry` | `role_telemetry` |

### SPEC-02-MOD-002: Acyclic Composition-Root Wiring DAG
1. Only `cmd/leviathan` may import concrete module constructors and wire them
   in a strict Directed Acyclic Graph (DAG):
   - Tier 0 (Foundation): `mod_shell` (leases, jobs, hooks, models, mods).
   - Tier 1 (Ingestion): `mod_corpus`, `mod_telemetry` -> depend only on
     `mod_shell/ports`.
   - Tier 2 (Topology): `mod_graph` -> depends on `mod_shell/ports` and
     `mod_corpus/ports`.
   - Tier 3 (Intelligence): `mod_discover`, `mod_gate` -> depend on
     `mod_shell/ports`, `mod_corpus/ports`, `mod_graph/ports`, and
     `mod_telemetry/ports`.
   - Tier 4 (Optimization): `mod_learn` -> depends on Tier 0-3 `ports`.
2. Reverse or cyclic imports across tiers are mechanically blocked at lint
   and commit gates. Angular 22 UI slices (`ui/src/app/features/<domain>`)
   mirror this rule and import only from `shared/` and `core/`.

### SPEC-02-MOD-003: Public `ports` Firewall, Hook Bus & NATS Subjects
1. `modules/<mod>/ports` exports ONLY Go interfaces, immutable value DTOs,
   and typed sentinel errors (`0` `pgx`, `database/sql`, `gin.Context`, NATS,
   or Temporal types). Concrete repositories, SQL queries, Gin handlers, NATS
   consumers, and Temporal activities live in `modules/<mod>/internal/`.
2. Cross-module references store logical `UUID` values only (`0` cross-schema
   SQL `JOIN`, `FOREIGN KEY`, `VIEW`, or `TRIGGER`) and resolve via injected
   `ports` interfaces, typed RCU Hook Bus calls (`DoAction`/`ApplyFilters`,
   `O(H)`, `< 50 us`, `0 allocs/op`), or versioned Embedded NATS JetStream
   subjects (`leviathan.<mod>.v1.<event>`).

### SPEC-02-MOD-004: Stateless C++23 / Abseil / CUDA Engine Isolation
`engine_cpp/` (`leviathan-engine.exe`) is a 100% stateless native compute
worker. It MUST NEVER link `libpq` or any SQL driver, open `pgdata/` files,
or hold unpersisted domain state; all persistence flows through Go module
repositories over flat binary IPC / NATS frames (`<= 2048 MB` host arena).

---

## 2. Portable PG19 Runtime, 16 GB Host / `<= 8 GB` App Tuning & Migration Safety

### SPEC-02-PG19-001: Loopback Isolation, SCRAM Auth & `<= 1536 MB` App Profile
Portable PostgreSQL 19 starts on demand via `pg_ctl` bound to `127.0.0.1`
loopback inside the Win32 Job Object (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`,
`BELOW_NORMAL_PRIORITY_CLASS`) with DPAPI-protected `scram-sha-256` per-role
credentials and registry-configurable defaults tuned for `<= 1536 MB` resident
RAM on 16 GB Windows 11 hosts:
- `listen_addresses = '127.0.0.1'`, `ssl = off` (local loopback IPC only)
- `shared_buffers = 1024MB`, `work_mem = 4MB`, `maintenance_work_mem = 64MB`
- `wal_buffers = 16MB`, `effective_cache_size = 4096MB`, `max_connections = 16`
- `max_worker_processes = 4`, `max_parallel_workers = 2`
- `max_parallel_maintenance_workers = 1`
- `default_toast_compression = 'lz4'` (PG19 native low-CPU compression)
- `lock_timeout = '2s'`, `statement_timeout = '30s'`,
  `idle_in_transaction_session_timeout = '10s'`
  Worst-case bound: `1024 + 16 + 64 + (16 × 4) + (2 × 4) + (1 × 64) = 1240 MB`,
  leaving `296 MB` for PG19 overhead inside the `<= 1536 MB` cap; a 60k-doc
  soak test asserts RSS stays below the cap at `max_connections = 16` and
  during HNSW build. The composed `<= 8192 MB` Job Object cap is proven in
  `SPEC-01-BUDGET-001` with `>= 8 GiB` host RAM and OBS/DAW headroom.

### SPEC-02-PG19-002: Database-Enforced Per-Schema Role Isolation
During bootstrap, `REVOKE ALL ON DATABASE leviathan FROM PUBLIC` and
`REVOKE ALL ON SCHEMA <s_i> FROM PUBLIC` execute for all seven schemas. Each
`role_<schema>` receives `USAGE, CREATE` ONLY on its single owned schema
(`role_graph` additionally receives read/execute privileges on `ag_catalog`),
causing any accidental cross-schema SQL access to fail immediately at the
PostgreSQL permission engine as well as static AST gates.

### SPEC-02-PG19-003: Pre-Migration Vault Snapshot, Forward DDL & REPACK
1. Every schema owns an isolated `schema_migrations` ledger (`version BIGINT
   PRIMARY KEY`, `checksum_sha256 CHAR(64) NOT NULL`,
   `applied_at TIMESTAMPTZ NOT NULL`).
2. A non-module `role_ops` (granted `pg_read_all_data`) runs `pg_dump -Fc`
   into `../leviathan-vault/backups/pre_mig_<ts>.dump`, verifies `SHA-256`,
   and each module's `role_<mod>` applies only its own forward `.sql`
   migrations inside `BEGIN; ... COMMIT;` (`0` destructive DDL). Free space
   is preflighted; ENOSPC or digest mismatch aborts before DDL.
3. Periodic bloat compaction uses PostgreSQL 19 `REPACK (CONCURRENTLY)`
   during idle windows without taking long `ACCESS EXCLUSIVE` table locks.

---

## 3. Core Schemas I: `shell`, `corpus` (WP + XF) & `graph` (AGE/CSR)

### SPEC-02-SCH-001: `shell` Schema (Jobs, Leases, Models, Mods & Audit)
All `shell.*` tables enforce `TIMESTAMPTZ`, `NOT NULL`, and `CHECK` rules:
- `shell.workspaces`: `workspace_id UUID PK`, `slug TEXT UNIQUE`,
  `display_name TEXT`, `config_descriptor JSONB`, `row_version BIGINT NOT NULL DEFAULT 0`,
  `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`.
- `shell.connector_profiles`: `connector_id UUID PK`, `workspace_id UUID`,
  `kind TEXT` (data-driven registry key: `wp_rest_v2`, `xf_rest_v2`, `gsc`,
  `bing`, `ga4`, `dataforseo`, `windsor`), `base_url TEXT`,
  `dpapi_secret_ref TEXT` (`0` plaintext tokens in SQL), `enabled BOOLEAN`,
  `rate_budget_rpm INT`.
- `shell.jobs` & `shell.job_checkpoints`: `job_id UUID PK`,
  `workspace_id UUID`, `job_kind TEXT`, `state TEXT NOT NULL DEFAULT 'QUEUED'
  CHECK (state IN ('QUEUED', 'RUNNING', 'PAUSED', 'CHECKPOINTED', 'STUCK',
  'REPAIRING', 'COMPLETED', 'FAILED'))`, `items_done BIGINT NOT NULL DEFAULT 0 CHECK (items_done >= 0)`,
  `items_total BIGINT NOT NULL DEFAULT 0 CHECK (items_total >= items_done)`,
  `phase_label TEXT`, `eta_seconds INT`, `cursor_payload JSONB`,
  `remaining_digest CHAR(64)`, `repair_hint_en TEXT`, `stuck_reason TEXT`,
  `pause_requested BOOLEAN NOT NULL DEFAULT FALSE`,
  `idempotency_key TEXT NOT NULL UNIQUE`,
  `sync_epoch BIGINT NOT NULL CHECK (sync_epoch > 0)`,
  `fencing_token BIGINT NOT NULL DEFAULT nextval('shell.job_fence_seq') CHECK (fencing_token > 0)`,
  `heartbeat_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()`,
  `started_at TIMESTAMPTZ`, `row_version BIGINT NOT NULL DEFAULT 0`,
  `checkpoint_hmac CHAR(64) NOT NULL CHECK (checkpoint_hmac ~ '^[0-9a-f]{64}$')`
  (additive `SPEC-08` extension; HMAC over the canonical checkpoint payload and
  job lineage; a `shell.jobs` CHECK requires a non-null HMAC whenever
  `state IN ('RUNNING','PAUSED','CHECKPOINTED','REPAIRING')`).
- `shell.slot_leases`: `slot_key TEXT PK`, `holder_actor TEXT`,
  `fencing_token BIGINT NOT NULL DEFAULT 1 CHECK (fencing_token > 0)`,
  `expires_at TIMESTAMPTZ NOT NULL`, `created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()`
  (prevents GUI/MCP races).
- `shell.model_registry` & `shell.model_leases`: `model_id UUID PK`,
  `slot_key TEXT` (`embedding`, `reranker`, `sparse_colbert`, `nli`,
  `extractive_qa`, `entity_ner`, `causal_lm`), `format TEXT CHECK (format IN
  ('ONNX', 'GGUF', 'SAFETENSORS'))`, `vault_rel_path TEXT CHECK
  (vault_rel_path ~ '^[A-Za-z0-9][A-Za-z0-9._/-]*$' AND
  vault_rel_path !~ '(^|/)\.\.(/|$)')`, `sha256_digest CHAR(64)`,
  `vector_dims INT CHECK (vector_dims BETWEEN 64 AND 4000)`,
  `disk_bytes BIGINT`, `is_active BOOLEAN`,
  `active_leases INT NOT NULL DEFAULT 0 CHECK (active_leases >= 0)`,
  `fencing_token BIGINT NOT NULL DEFAULT 1 CHECK (fencing_token > 0)`
  (gates safe LM Studio-style on-disk model deletion).
- `shell.mod_registry`: `mod_id TEXT PK`, `manifest_json JSONB`,
  `manifest_sha256 CHAR(64)`, `capabilities TEXT[]`,
  `fault_count INT NOT NULL DEFAULT 0 CHECK (fault_count >= 0)`,
  `breaker_open BOOLEAN NOT NULL DEFAULT FALSE`, `prev_snapshot_json JSONB`
  (1-click rollback).
- `shell.audit_events`: `seq_id BIGSERIAL PK`, `actor TEXT NOT NULL`,
  `action_kind TEXT NOT NULL`, `target_ref TEXT NOT NULL`,
  `before_sha256 CHAR(64) NOT NULL CHECK (before_sha256 ~ '^[0-9a-f]{64}$')`,
  `after_sha256 CHAR(64) NOT NULL CHECK (after_sha256 ~ '^[0-9a-f]{64}$')`,
  `reason TEXT NOT NULL`,
  `prev_event_sha256 CHAR(64) NOT NULL UNIQUE`,
  `event_sha256 CHAR(64) NOT NULL UNIQUE CHECK (event_sha256 ~ '^[0-9a-f]{64}$')`,
  `created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()`; genesis is
  `prev_event_sha256 = repeat('0', 64)`, appends serialize on
  `pg_advisory_xact_lock(hashtext('shell.audit_events'))`,
  `REVOKE UPDATE, DELETE` enforces append-only forward `seq_id` checks, and
  `event_sha256` is computed over canonical
  `(actor, action_kind, target_ref, before_sha256, after_sha256, reason, prev_event_sha256, created_at)`.

### SPEC-02-SCH-002: `corpus` Schema (Dual-CMS & Shadow Vector Generations)
1. `corpus.documents`: `doc_id UUID PK`, `workspace_id UUID`,
   `connector_id UUID`, `cms_kind TEXT`, `remote_object_id TEXT`,
   `canonical_url TEXT`, `taxonomy_path TEXT`, `title TEXT`,
   `canonical_html TEXT` (`lz4` TOAST), `plain_text TEXT`,
   `word_count INT CHECK (word_count >= 0)`, `content_sha256 CHAR(64)`,
   `ranking_eligible BOOLEAN NOT NULL DEFAULT TRUE CHECK
   (ranking_eligible = TRUE)`, `remote_modified_at TIMESTAMPTZ`,
   `synced_at TIMESTAMPTZ`, `sync_epoch BIGINT NOT NULL CHECK
   (sync_epoch > 0)`, `UNIQUE (connector_id, remote_object_id)`.
   Every WordPress category/page and XenForo sub-forum/thread shares equal
   eligibility (`0` quarantine tables, `0` merge/redirect queues).
2. `corpus.document_sections`: `section_id UUID PK`, `doc_id UUID REFERENCES
   corpus.documents(doc_id) ON DELETE CASCADE`, `ordinal INT`,
   `heading_path TEXT`, `section_html TEXT`, `token_count INT`,
   `section_sha256 CHAR(64)`.
3. `corpus.embedding_generations` & Shadow Tables
   `corpus.doc_embeddings_g<gen_id>`:
   - `embedding_generations`: `gen_id INT PK`, `model_id UUID`,
     `vector_dims INT CHECK (vector_dims BETWEEN 64 AND 4000)`,
     `state TEXT CHECK (state IN ('BUILDING', 'ACTIVE', 'RETIRING'))`,
     `ndcg_at_10 DOUBLE PRECISION CHECK (ndcg_at_10 IS NULL OR
     ndcg_at_10 BETWEEN 0.0 AND 1.0)`.
   - Each generation table `corpus.doc_embeddings_g<gen_id>` stores
     `doc_id UUID PK REFERENCES corpus.documents(doc_id) ON DELETE CASCADE`,
     `dense_vec halfvec(<vector_dims>) NOT NULL` (default `halfvec(1024)`
     with `USING hnsw (dense_vec halfvec_cosine_ops) WITH (m = 16,
     ef_construction = 128)`, `< 360 MB` for `60,000+` docs), and
     `sparse_weights JSONB`.
   - Per-token ColBERT matrices are NEVER persisted in PG19 (`> 50 GB` bloat
     prevented); `BGE-M3` MaxSim runs in VRAM on top-50 candidates only.
4. `corpus.outbound_links`: `src_doc_id UUID`, `dst_url_hash CHAR(64)`,
   `dst_doc_id UUID NULL`, `anchor_text TEXT`, `PRIMARY KEY (src_doc_id,
   dst_url_hash)` (cross-CMS WordPress <-> XenForo internal link edges).

### SPEC-02-SCH-003: `graph` Schema & Apache AGE `GraphPort` Dual Driver
1. Relational & Fallback Tables (`graph.*`):
   - `graph.snapshots`: `snapshot_id UUID PK`, `workspace_id UUID`,
     `driver_used TEXT CHECK (driver_used IN ('AGE_CYPHER', 'NATIVE_CSR'))`,
     `vertex_count INT`, `edge_count INT`,
     `damping_factor DOUBLE PRECISION CHECK (damping_factor >= 0.0
     AND damping_factor < 1.0)`,
     `converged_iters INT CHECK (converged_iters <= 50)`,
     `created_at TIMESTAMPTZ`.
   - `graph.vertices`: `vertex_id UUID PK`, `workspace_id UUID`,
     `vertex_kind TEXT CHECK (vertex_kind IN ('DOCUMENT', 'ENTITY',
     'TOPIC'))`, `external_ref UUID`, `label_norm TEXT`,
     `salience REAL CHECK (salience >= 0.0 AND salience < 'Infinity'::real)`.
   - `graph.edges`: `src_vertex_id UUID`, `dst_vertex_id UUID`,
     `edge_kind TEXT CHECK (edge_kind IN ('LINKS_TO', 'MENTIONS',
     'BELONGS_TO'))`, `weight REAL CHECK (weight > 0.0 AND
     weight < 'Infinity'::real)`,
     `PRIMARY KEY (src_vertex_id, dst_vertex_id, edge_kind)` with
     `(src_vertex_id)` and `(dst_vertex_id)` B-tree indexes for `O(V + E)`
     CSR scans and `WITH RECURSIVE ... SEARCH ... CYCLE`.
   - `graph.pagerank_scores`: `workspace_id UUID`, `topic_ref UUID`,
     `doc_id UUID`, `ppr_score DOUBLE PRECISION CHECK (ppr_score >= 0.0
     AND ppr_score < 'Infinity'::float8)`,
     `updated_at TIMESTAMPTZ`, `PRIMARY KEY (workspace_id, topic_ref,
     doc_id)`.
2. Apache AGE Property Graph (`leviathan_kg`): When PG19 `age.dll` loads,
   `mod_graph/internal` mirrors `Document`, `Entity`, and `Topic` vertices
   into `leviathan_kg` and calls `ag_catalog.cypher('leviathan_kg', $$ ...
   $$, $1::agtype)` strictly with `$1::agtype` parameter maps (`0` string
   interpolation). Both drivers satisfy identical `GraphPort` invariants.

---

## 4. Core Schemas II: `discover`, `gate`, `learn` & `telemetry`

### SPEC-02-SCH-004: `discover` Schema (Clusters, c-TF-IDF & Bandits)
- `discover.topic_clusters`: `cluster_id UUID PK`, `workspace_id UUID`,
  `model_gen_id INT`, `label TEXT`, `ctfidf_terms JSONB`, `doc_count INT`,
  `coherence_score REAL CHECK (coherence_score BETWEEN -1.0 AND 1.0)`,
  `updated_at TIMESTAMPTZ`.
- `discover.cluster_memberships`: `cluster_id UUID`, `doc_id UUID`,
  `probability REAL CHECK (probability BETWEEN 0.0 AND 1.0)`,
  `PRIMARY KEY (cluster_id, doc_id)`.
- `discover.bandit_arms`: `arm_id UUID PK`, `workspace_id UUID`,
  `policy_kind TEXT CHECK (policy_kind IN ('LINUCB', 'THOMPSON'))`,
  `context_dim INT`, `a_matrix_lz4 BYTEA`, `b_vector_lz4 BYTEA`,
  `alpha_post DOUBLE PRECISION CHECK (alpha_post > 0.0 AND
  alpha_post < 'Infinity'::float8)`,
  `beta_post DOUBLE PRECISION CHECK (beta_post > 0.0 AND
  beta_post < 'Infinity'::float8)`,
  `hyperparams_json JSONB` (data-driven, zero hardcoded constants),
  `fencing_token BIGINT`, `updated_at TIMESTAMPTZ`.
- `discover.opportunities`: `opp_id UUID PK`, `workspace_id UUID`,
  `cluster_id UUID`, `query_norm TEXT`,
  `expected_reward REAL CHECK (expected_reward > '-Infinity'::real AND
  expected_reward < 'Infinity'::real)`,
  `uncertainty REAL CHECK (uncertainty >= 0.0 AND
  uncertainty < 'Infinity'::real)`,
  `cannibal_max_sim REAL CHECK (cannibal_max_sim BETWEEN 0.0 AND 1.0)`,
  `state TEXT`, `UNIQUE (workspace_id, query_norm)`.

### SPEC-02-SCH-005: `gate` Schema (Data-Driven Rules & Dual CMS Exports)
- `gate.rule_descriptors`: `rule_id TEXT PK`, `family_code TEXT`,
  `version INT`, `params_json JSONB`, `safety_floor_json JSONB`,
  `enabled BOOLEAN` (zero hardcoded check thresholds; extendable via `mods/`).
- `gate.evaluations`: `eval_id UUID PK`, `workspace_id UUID`,
  `target_doc_id UUID NULL`, `draft_sha256 CHAR(64)`,
  `content_rank_score REAL CHECK (content_rank_score BETWEEN 0.0 AND 100.0)`,
  `all_gates_passed BOOLEAN`, `evaluated_at TIMESTAMPTZ`.
- `gate.check_verdicts`: `eval_id UUID REFERENCES gate.evaluations(eval_id)
  ON DELETE CASCADE`, `rule_id TEXT`, `passed BOOLEAN`,
  `measured_value DOUBLE PRECISION CHECK (measured_value >
  '-Infinity'::float8 AND measured_value < 'Infinity'::float8)`,
  `plain_english_fix TEXT`, `PRIMARY KEY (eval_id, rule_id)`.
- `gate.snippet_audits` & `gate.dual_exports`: `eval_id UUID PK REFERENCES
  gate.evaluations(eval_id) ON DELETE CASCADE`, `word_span_len INT`,
  `spo_score REAL CHECK (spo_score BETWEEN 0.0 AND 1.0)`,
  `nli_entailment REAL CHECK (nli_entailment BETWEEN 0.0 AND 1.0)`,
  `squad2_confidence REAL CHECK (squad2_confidence BETWEEN 0.0 AND 1.0)`,
  `gliner_coverage REAL CHECK (gliner_coverage BETWEEN 0.0 AND 1.0)`,
  `canonical_html TEXT`,
  `wordpress_gutenberg_html TEXT`, `xenforo_bbcode TEXT`
  (`<span data-nosnippet>` and `[nosnippet]` dual exports).

### SPEC-02-SCH-006: `learn` Schema (XGBoost 0-100, MLP, TPE & NSGA-II)
- `learn.feature_descriptors`: `feature_key TEXT PK`, `extractor_hook TEXT`,
  `bounds_json JSONB`, `active BOOLEAN`.
- `learn.scoring_models`: `scoring_model_id UUID PK`, `workspace_id UUID`,
  `engine_kind TEXT CHECK (engine_kind IN ('XGBOOST_CUDA', 'RESIDUAL_MLP'))`,
  `vault_artifact_path TEXT CHECK (vault_artifact_path ~
  '^[A-Za-z0-9][A-Za-z0-9._/-]*$' AND
  vault_artifact_path !~ '(^|/)\.\.(/|$)')`, `artifact_sha256 CHAR(64)`,
  `weights_crc32 CHAR(8)`, `cv_ndcg_at_10 DOUBLE PRECISION CHECK
  (cv_ndcg_at_10 BETWEEN 0.0 AND 1.0)`,
  `is_active BOOLEAN`, `created_at TIMESTAMPTZ`.
- `learn.shap_attributions`: `eval_id UUID PK`, `scoring_model_id UUID`,
  `top_positive_json JSONB`, `top_negative_json JSONB`,
  `base_value REAL CHECK (base_value > '-Infinity'::real AND
  base_value < 'Infinity'::real)`.
- `learn.tpe_trials` & `learn.pareto_fronts`: `trial_id UUID PK`,
  `workspace_id UUID`, `params_json JSONB`, `safety_floor_sha256 CHAR(64)`,
  `objective_vector REAL[]` (trigger rejects NaN/Inf), `pareto_rank INT`,
  `crowding_distance REAL CHECK (crowding_distance >= 0.0 AND
  crowding_distance > '-Infinity'::real AND crowding_distance <> 'NaN'::real)`,
  `idempotency_key TEXT UNIQUE`, `created_at TIMESTAMPTZ`.

### SPEC-02-SCH-007: `telemetry` Schema (Search, GA4, Windsor.ai & SERP)
- `telemetry.sync_cursors`: `connector_id UUID`, `stream_key TEXT NOT NULL
  CHECK (stream_key <> '')`, `datasource_slug TEXT`, `account_ref TEXT`,
  `watermark_date DATE`, `cursor_token TEXT`,
  `fencing_token BIGINT NOT NULL CHECK (fencing_token > 0)`,
  `updated_at TIMESTAMPTZ`, `PRIMARY KEY (connector_id, stream_key)` (`0`
  shared watermarks across multiplexed Windsor datasources/accounts).
- `telemetry.source_priority`: `workspace_id UUID`, `source_kind TEXT CHECK
  (source_kind IN ('GSC', 'BING', 'GA4'))`, `account_ref TEXT NOT NULL
  DEFAULT ''`, `winning_provider_kind TEXT NOT NULL CHECK
  (winning_provider_kind IN ('DIRECT', 'WINDSOR'))`,
  `winning_rank SMALLINT NOT NULL CHECK (winning_rank >= 0)`,
  `provider_generation BIGINT NOT NULL CHECK (provider_generation > 0)`,
  `updated_at TIMESTAMPTZ`,
  `PRIMARY KEY (workspace_id, source_kind, account_ref)`.
- `telemetry.search_daily` (`PARTITION BY RANGE (metric_date)` monthly):
  `workspace_id UUID`, `connector_id UUID`, `account_ref TEXT NOT NULL
  DEFAULT ''`, `source_kind TEXT CHECK (source_kind IN ('GSC', 'BING'))`,
  `provider_kind TEXT NOT NULL DEFAULT 'DIRECT' CHECK (provider_kind IN
  ('DIRECT', 'WINDSOR'))`,
  `precedence_rank SMALLINT NOT NULL CHECK (precedence_rank >= 0)`,
  `provider_generation BIGINT NOT NULL CHECK (provider_generation > 0)`,
  `sync_epoch BIGINT NOT NULL CHECK (sync_epoch > 0)`,
  `metric_date DATE`, `url_hash CHAR(64)`, `query_norm TEXT`,
  `impressions BIGINT CHECK (impressions >= 0)`,
  `clicks BIGINT CHECK (clicks >= 0)`,
  `ctr REAL CHECK (ctr BETWEEN 0.0 AND 1.0)`,
  `avg_position REAL CHECK (avg_position >= 0.0 AND
  avg_position < 'Infinity'::real)`,
  `PRIMARY KEY (workspace_id, source_kind, account_ref, metric_date,
  url_hash, query_norm)`, plus `(workspace_id, connector_id, metric_date)`
  B-tree.
- `telemetry.engagement_daily`: `workspace_id UUID`, `connector_id UUID`,
  `account_ref TEXT NOT NULL DEFAULT ''`,
  `source_kind TEXT NOT NULL DEFAULT 'GA4' CHECK (source_kind IN ('GA4'))`,
  `provider_kind TEXT NOT NULL DEFAULT 'DIRECT' CHECK (provider_kind IN
  ('DIRECT', 'WINDSOR'))`,
  `precedence_rank SMALLINT NOT NULL CHECK (precedence_rank >= 0)`,
  `provider_generation BIGINT NOT NULL CHECK (provider_generation > 0)`,
  `sync_epoch BIGINT NOT NULL CHECK (sync_epoch > 0)`,
  `metric_date DATE`, `url_hash CHAR(64)`,
  `engaged_sessions BIGINT CHECK (engaged_sessions >= 0)`,
  `avg_dwell_sec REAL CHECK (avg_dwell_sec >= 0.0 AND
  avg_dwell_sec < 'Infinity'::real)`,
  `conversions DOUBLE PRECISION CHECK (conversions >= 0.0 AND
  conversions < 'Infinity'::float8)`,
  `PRIMARY KEY (workspace_id, source_kind, account_ref, metric_date,
  url_hash)`, plus `(workspace_id, connector_id, metric_date)` B-tree.
- `telemetry.serp_snapshots`: `snapshot_id UUID PK`, `workspace_id UUID`,
  `snapshot_key CHAR(64) UNIQUE`, `sync_epoch BIGINT NOT NULL CHECK
  (sync_epoch > 0)`, `query_norm TEXT`, `raw_payload_lz4 BYTEA`,
  `untrusted_external BOOLEAN NOT NULL DEFAULT TRUE CHECK
  (untrusted_external = TRUE)`, `captured_at TIMESTAMPTZ`; append-only
  grants/trigger reject UPDATE/DELETE; retries `ON CONFLICT (snapshot_key)
  DO NOTHING`.

---

## 5. SQL Discipline, Fencing, Edge-Case & STRIDE Matrix

### SPEC-02-CONC-001: Parameterization, Batch I/O & Lock Hierarchy
1. Every SQL query qualifies `schema.table`, enumerates explicit columns (`0`
   `SELECT *`), uses positional `$1..$k` bindings, and batches multi-row
   reads/writes via `UNNEST($1::uuid[])` or `COPY` (`0` `N+1` query loops).
2. Multi-row updates sort target keys ascending before acquiring row locks
   to prevent AB-BA deadlocks; queue claims use `FOR UPDATE SKIP LOCKED`;
   state mutations enforce `WHERE fencing_token = $2 AND row_version = $3`
   (`0` stale-worker overwrites). Telemetry upserts also enforce
   `EXCLUDED.precedence_rank <= t.precedence_rank` and
   `EXCLUDED.sync_epoch >= t.sync_epoch` and
   `EXCLUDED.provider_generation >= t.provider_generation`; `sync_epoch` is
   allocated via `mod_shell/ports` at batch start, and `fencing_token` only
   orders write ownership inside one job lineage.
   Aggregates use `NULLIF(<count>, 0)` and reject non-finite values before
   persistence; writers `SELECT ... FOR SHARE` the `source_priority` row and
   a trigger rejects stale `provider_generation` inserts/updates.
   Section rows are rewritten in the same fenced transaction. Vault paths
   persist relative slugs; loaders re-validate `filepath.IsLocal`/`Rel`
   containment after symlink/reparse before `mmap`/delete (`0` absolute/
   UNC/ADS), and DPAPI keys plus `policy/` stay outside model trees.

### SPEC-02-EDGE-001: Boundary Edge-Case, Failure-Mode & STRIDE Matrix

| ID | Edge Case / Failure Mode | STRIDE | Deterministic Schema Mitigation |
| :--- | :--- | :--- | :--- |
| E1 | 0-doc workspace or empty graph | D | Nullable aggregates; `NaN` guards |
| E11 | Zero denominators yield NaN/Inf | T, D | Finite `CHECK`s; `NULLIF` |
| E12 | Full disk or PG/NATS drop | D, T | Preflight; fenced resume |
| E2 | Cross-schema SQL query attempt | T, E | AST gate + `role_<mod>` deny |
| E3 | Crash mid-migration upgrade | D, T | `pg_dump -Fc` + `BEGIN/COMMIT` |
| E4 | Zombie worker writes old lease | T, R | Rejected by `fencing_token` |
| E5 | SQL or Cypher query injection | T, I | `$1` SQL + `$1::agtype` map |
| E6 | Swap to 768-d or 1536-d model | D | Shadow `doc_embeddings_g<id>` |
| E7 | PG19 `age.dll` missing on host | D | `GraphPort` uses `NATIVE_CSR` |
| E8 | New month has no partition yet | D | Pre-create +3 month partitions |
| E9 | HNSW / TOAST bloat at 60k docs | D | `lz4` + `REPACK (CONCURRENTLY)` |
| E10 | Plaintext token written to DB | I | `dpapi_secret_ref` enforced |

---

## 6. SBOM/CBOM Alignment & Measurable Definition of Done

### SPEC-02-DOD-001: Verification Criteria for `SPEC-02`
1. **CycloneDX v1.7 SBOM & CBOM Coverage:** Portable PostgreSQL 19,
   `pgvector`, Apache AGE (`age.dll`), `pgx/v5`, `lz4`, `scram-sha-256`, and
   DPAPI secret references trace directly to `SPEC-00-SBOM-001` (`0`
   Critical/High/KEV CVEs).
2. **Geometry & Zero Hardcoding:** This specification file
   (`specs/02-modular-monolith-and-pg19-age-schemas.md`) is UTF-8 (no BOM),
   `LF`-only, with zero hardcoded rules/models and 100% schema isolation.
   Markdown is exempt from the non-Markdown line/width caps per `AGENTS.md`
   Section 5.
3. **18-Skill DPAPI Gate:** Passes all 6 builder skills and all 12 in-session
   subagent audits with DPAPI-verified `pre-commit` and `pre-push` receipts.
