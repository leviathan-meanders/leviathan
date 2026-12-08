# SPEC-03: Simultaneous Dual-CMS Connectors & Telemetry Sync

Status: Approved (Stage 2 Ingestion & Telemetry Contract - Pre-Code)
License: Apache License 2.0
Parent Specs: `SPEC-00`, `SPEC-01`, `SPEC-02`
Traceability Prefix: `SPEC-03-*`

---

## 1. Zero-Hardcoding Connector Registry & Read-Only Dual-CMS Parity

### SPEC-03-CMS-001: Data-Driven Multi-Connector Workspace Registry
1. `mod_corpus` resolves active CMS connectors dynamically from
   `shell.connector_profiles` via `mod_shell/ports` (`0` hardcoded site URLs,
   REST routes, post types, forum IDs, or pagination constants).
2. A single workspace MAY enable **WordPress REST API v2 (`wp_rest_v2`)** and
   **XenForo 2.x REST API (`xf_rest_v2`)** simultaneously, syncing both
   platforms concurrently into `corpus.documents` without key, slug, or vector
   collisions (`UNIQUE (connector_id, remote_object_id)`).
3. Typed `ApplyFilters` hooks (`corpus.filter.normalize_url`,
   `corpus.filter.sanitize_html`, `corpus.filter.extract_links`) allow
   capability-sandboxed `mods/` (`<= 5 ms`, `0` network/SQL access) to adapt
   custom shortcodes or URL rules without modifying compiled Go or C++23 code;
   the CMS-005(2) allowlist pass remains immutable and always runs last.

### SPEC-03-CMS-002: Mechanical GET-Only CMS Transport & SSRF Guard
1. The `mod_corpus` HTTP client enforces a mechanical transport-layer verb
   guard permitting ONLY `GET` and `HEAD` requests. Any attempt by code or a
   mod descriptor to dispatch `POST`, `PUT`, `PATCH`, or `DELETE` against a
   WordPress or XenForo host aborts pre-socket with `ErrWriteVerbForbidden`
   (`0` remote publish, edit, merge, redirect, or delete capability).
2. Outbound CMS and telemetry sockets require `TLS 1.3` (no downgrade),
   validate DNS answers before connect to block SSRF against
   loopback/link-local/RFC1918 private networks unconditionally, and unwrap
   Windows DPAPI `dpapi_secret_ref` credentials into zeroized byte slices
   strictly for header signing.
3. Every request and redirect hop pins the configured `https` origin
   (scheme, host, port); redirects are capped, cross-origin hops drop all
   credential headers, and discovery `rest_base`, node/thread IDs validate
   `^[A-Za-z0-9_-]+$`, namespaces validate `^[A-Za-z0-9_/-]+$`, and all
   resolve only against that origin (`0` absolute or downgraded targets).

### SPEC-03-CMS-003: WordPress REST API v2 Incremental Sync (`wp_rest_v2`)
1. Discovers registered public content collections via
   `GET /wp-json/wp/v2/types` and taxonomies via
   `GET /wp-json/wp/v2/taxonomies` (data-driven; covers `posts`, `pages`, and
   public custom post types equally).
2. Fetches delta pages ordered by `orderby=modified&order=asc&per_page=B`
   (`B <= 100` from descriptor) using cursor watermark `modified_after`
   (`ISO-8601 UTC`) paired with deterministic ID tie-breaking so edits sharing
   identical second-precision timestamps are never skipped.

### SPEC-03-CMS-004: XenForo 2.x REST API Incremental Sync (`xf_rest_v2`)
1. Verifies on handshake that the DPAPI-protected `XF-Api-Key` holds strictly
   read-only scopes (`thread:read`, `node:read`); keys exposing write/admin
   scopes trigger a plain-English Setup Wizard warning and local read-only
   transport lock.
2. Traverses public forum/sub-forum trees via `GET /api/nodes` and incrementally
   fetches threads and canonical starter/indexed posts via `GET /api/threads`
   and `GET /api/threads/{id}` ordered by `last_post_date` / `thread_id`
   watermarks without loading unbounded reply pagination into RAM.

### SPEC-03-CMS-005: Equal Taxonomy Parity & Canonical HTML Normalization
1. **Equal Ranking Law:** Every WordPress category/page/post-type and every
   XenForo forum/sub-forum receives `ranking_eligible = TRUE` (`0` node
   quarantining, `0` low-value pruning queues, `0` thread-merge audits).
2. **Canonical Normalization & `O(1)` Hash Skip:** Both WordPress rendered
   HTML and XenForo rendered post HTML/BBCode normalize into one canonical
   UTF-8 HTML5 AST through a strict element/attribute/URI allowlist (`http`,
   `https`, `mailto`, and relative only). `javascript:`, `vbscript:`, `data:`,
   `file:`, and `blob:` URIs are dropped; `<script>`, `<style>`, `<iframe>`,
   `<object>`, `<embed>`, `<form>`, refresh `<meta>`, inline handlers, and
   hidden prompt-injection spans are removed. This sanitizer is an immutable
   post-filter safety pass that `mods/` cannot remove. The AST computes
   `content_sha256`; unchanged matches skip tokenization/CUDA embedding
   (`O(1)` unchanged-document skip).
3. **Cross-CMS Link Extraction:** Anchor tags resolving to either the
   workspace's WordPress domain/path or XenForo domain/subpath write normalized
   `dst_url_hash` (`SHA-256`) edges into `corpus.outbound_links` so
   `mod_graph` computes unified cross-CMS Personalized PageRank.
4. **Export Defense in Depth:** `mod_gate` re-runs the same allowlist
   sanitizer over `gate.dual_exports.wordpress_gutenberg_html` and
   `xenforo_bbcode` (`[url=]` targets included) and fails closed if any
   dangerous URI or disallowed element survives. Angular renders untrusted
   CMS/SERP text via interpolation or `textContent`, never `innerHTML` or
   `bypassSecurityTrustHtml`; hostile-URI fixtures join the `libFuzzer` and
   CDP E2E corpora under a strict `default-src 'self'` CSP.

---

## 2. Search & Engagement Telemetry Pipelines (`mod_telemetry`)

### SPEC-03-TEL-001: GSC & Bing Webmaster Partitioned Delta Sync
1. `mod_telemetry` syncs **Google Search Console (`gsc`)** and **Bing Webmaster
   (`bing`)** daily `(date, page_url, query)` rows into monthly partitions of
   `telemetry.search_daily`, directly or through the `windsor` connector
   (`0` cross-schema SQL joins to `corpus.*`; URLs join logically across
   module `ports` via canonical 64-hex `url_hash`).
2. Direct read-query `POST` endpoints (GSC `searchAnalytics.query`, GA4
   `runReport`) are whitelisted strictly per immutable provider descriptor
   schemas over `TLS 1.3`; Windsor.ai and all CMS traffic stay `GET`-only.
3. Each run re-queries a configurable rolling finalization window (default `3`
   days) behind its `(connector_id, stream_key)` cursor watermark and upserts
   rows idempotently (`ON CONFLICT DO UPDATE`) so retroactive search-engine
   metric adjustments converge without double-counting clicks or impressions.

### SPEC-03-TEL-002: GA4 Engagement & Untrusted SERP Snapshot Sync
1. **GA4 (`ga4`):** Syncs `engaged_sessions`, `avg_dwell_sec`, and
   `conversions` directly or via the `windsor` GA4 datasource, keyed by
   `(workspace_id, metric_date, url_hash)`, into `telemetry.engagement_daily`
   to supply behavioral reward signals for `mod_discover` bandits and
   `mod_learn` calibration.
2. **SERP Snapshots (`dataforseo` / pluggable SERP provider):** Compresses raw
   top-10/top-20 SERP JSON payloads with `lz4` into `telemetry.serp_snapshots`.
   All external SERP titles, snippets, and scraped competitor blocks carry an
   immutable, append-only `untrusted_external = true` column and MUST NEVER
   be concatenated into LLM system instructions or MCP tool arguments
   (`OWASP LLM01:2026`).
   They render as plain text via Angular interpolation/`textContent` or
   allowlist sanitization, never `innerHTML` or `bypassSecurityTrustHtml`.
   `snapshot_key` is `SHA-256(workspace_id, connector_id, query_norm, UTC
   captured_at bucket)` so retries dedupe idempotently.

### SPEC-03-TEL-003: Windsor.ai Unified Marketing Data Connector (`windsor`)
1. `mod_telemetry` resolves `kind = 'windsor'` profiles via
   `mod_shell/ports` (`shell.connector_profiles` behind the port); endpoint
   templates, `connector_slug`,
   `datasource_map`, `field_map`, `accounts`, `precedence`, and
   `rate_budget_rpm` load from the DPAPI-sealed provider descriptor (`0`
   hardcoded Windsor URLs, datasource names, or field lists). Each
   `(connector, datasource, account)` pair owns a distinct `stream_key`.
2. Transport is strictly read-only `GET` over `TLS 1.3`; the API key unwraps
   from `dpapi_secret_ref`, is sent only in the descriptor-approved header,
   is never logged or persisted in SQL/NATS/Temporal, and is zeroized after
   each request. Every request and redirect pins the configured origin and
   drops credential headers on cross-origin hops (`0` token leakage via 3xx).
   `429`/`401` responses honor bounded backoff and emit a plain-English
   re-authentication prompt without crashing the sync job.
3. Windsor rows map by descriptor (`google_search_console` -> `GSC`,
   `bing_webmaster` -> `BING`, `google_analytics_4` -> `GA4`) into
   `telemetry.search_daily` / `telemetry.engagement_daily` with
   `provider_kind = 'WINDSOR'`, `connector_id`, and canonical `url_hash`.
   Unknown datasources or fields fail closed with an audited plain-English
   warning (`0` silent drops, `0` unbounded schema guesses).
4. Idempotent `ON CONFLICT DO UPDATE` upserts plus per-stream
   `telemetry.sync_cursors` (`connector_id`, `stream_key`, `watermark_date`,
   `fencing_token`) make Windsor retries safe. Before each batch,
   `telemetry.source_priority` resolves the winning provider for
   `(workspace_id, source_kind, account_ref)`; descriptors reject equal
   `precedence_rank` for distinct providers and duplicate enabled connectors
   for one account. A switch locks that row `FOR UPDATE`, bumps
   `provider_generation`, deletes rows with the old generation, and writes the
   winner with the new generation; stale generations are rejected. Writes
   guard on `EXCLUDED.precedence_rank <= t.precedence_rank` and
   `EXCLUDED.sync_epoch >= t.sync_epoch`; writers `SELECT ... FOR SHARE` the
   `source_priority` row and a trigger rejects stale `provider_generation`
   inserts/updates (`0` double-count, `0` stale-gen resurrection).
   `precedence_rank` is `0` for DIRECT and `1` for WINDSOR (overridable).
5. Windsor payloads are untrusted external data: strings are sanitized before
   UI rendering, never concatenated into LLM prompts or MCP tool arguments
   (`OWASP LLM01:2026`), and OBS **Streamer Privacy Mode** redacts account
   identifiers and API keys from SSE frames and logs.

---

## 3. 16 GB Host / `<= 8 GB` App Streaming, Resilience, Checkpoints & OBS Privacy

### SPEC-03-RES-001: Bounded Streaming Memory, Rate Limiter & Breaker
1. **16 GB Host / `<= 8 GB` App Protection (`<= 32 MB` Sync Footprint):** Connectors stream HTTP
   response bodies through bounded `sync.Pool` buffers (`<= 4 MB` max response
   frame, `B <= 100` docs/batch, and the binding `batch_bytes <= 32 MB` cap so
   100 frames can never accumulate 400 MB) and flush each batch directly to PG19 `COPY` /
   `UNNEST` upserts (`0` full-corpus in-memory slice accumulation; `O(B)` RAM,
   `O(N)` time at `60,000+` documents; `0 allocs/op` steady-state URL/hash
   normalizers verified by Go `testing.B` with a 60k-scale allocation proof).
2. **Rate Budgets & 3-State Circuit Breaker:** Per-connector token buckets
   enforce `rate_budget_rpm` across WordPress, XenForo, GSC, Bing, GA4,
   DataForSEO, and Windsor.ai, honor HTTP `429 Retry-After` headers with
   full-jitter exponential backoff, and open a per-connector circuit breaker
   after `3` consecutive `5xx`/timeout failures (`CLOSED -> OPEN -> HALF_OPEN`)
   so a down CMS or analytics API never stalls sibling connectors or UI views.

### SPEC-03-RES-002: Fenced Checkpoints, Pause/Resume/Repair & OBS Mask
1. After every committed batch `B`, the Temporal activity calls
   `mod_shell/ports` `CheckpointPort`, which atomically updates
   `shell.job_checkpoints` (`items_done`, `items_total`, `phase_label`,
   `eta_seconds`, `cursor_payload`, `remaining_digest`, `fencing_token`) and
   emits a `leviathan.telemetry.v1.job_progress` typed DTO frame
   (`<= 100 ms` UI latency).
   Batches carry the job `fencing_token` plus a workspace-scoped monotonic
   `sync_epoch`; upserts guard `EXCLUDED.sync_epoch >= t.sync_epoch` and
   monotonic timestamps (`fencing_token` orders one job lineage only). On
   ENOSPC or PG disconnect, the batch aborts without advancing the cursor and
   Resume replays the last page idempotently.
2. Clicking **Pause** halts before the next page fetch and seals `PAUSED`;
   **Resume** (and automatic startup recovery) continues from the exact saved
   `cursor_payload`; **Repair** grants a new fence through `SPEC-08-HA-001` (`nextval` under a workspace lock),
   re-verifies the last `3` cursor pages idempotently, and heals partial gaps.
3. When OBS **Streamer Privacy Mode** is active, Gin SSE, logs, and job cards
   redact workspace domains, query tokens, and endpoint URLs automatically.
4. The same fenced checkpoint contract governs `MODEL_REINDEX` swap/delete
   jobs: `CheckpointPort`, idempotency key, generation rollback, and startup
   auto-resume (`0` orphaned leases or duplicate audit events).
5. A watchdog fences expired `RUNNING` heartbeats, bumps `fencing_token`,
   rolls back partial chunks, releases slot/model leases, sets `REPAIRING`,
   and auto-resumes from the last committed checkpoint.

---

## 4. Boundary Edge-Case, Failure-Mode & STRIDE Threat Matrix

### SPEC-03-EDGE-001: Mandatory Ingestion & Telemetry Failure Coverage

| ID | Edge Case / Failure Mode | STRIDE | Deterministic Mitigation |
| :--- | :--- | :--- | :--- |
| E1 | 0 posts/threads on brand-new CMS | D | Commit empty cursor; `0` div-0 |
| E2 | Mod/bug attempts CMS POST/DELETE | T, E | Transport blocks non-GET/HEAD |
| E3 | WP + XF identical slug/ID clash | T | Composite `(connector_id, id)` |
| E4 | HTTP 429 or 503 storm mid-sync | D | `Retry-After` + 3-fault breaker |
| E5 | Power loss at doc 31,400 of 60k | D | Startup auto-resume via cursor |
| E6 | Hostile HTML / injection | S, T, E | Sanitize AST; untrusted buffer |
| E7 | Malicious CMS URL hits LAN IP | S, I, E | Pre-connect DNS/IP SSRF block |
| E8 | GSC 72h retroactive click update | T | Rolling 3d lookback upsert |
| E9 | Oversized (>4 MB) malformed JSON | D | Bounded `io.LimitReader` abort |
| E10 | Stale worker writes old rows | T, R | PG19 rejects old `sync_epoch` |
| E11 | Windsor key revoked or expired | D, E | Fail closed; re-auth prompt |
| E12 | Windsor schema/field drift | T, D | Descriptor version check; audit |
| E13 | Direct + Windsor duplicate rows | T | `direct_first` precedence upsert |
| E14 | NaN/Inf metric from zero denominators | T, D | Finite `CHECK`s |
| E15 | `javascript:`/`data:` URI in CMS HTML | S, T | Allowlist; fail closed |
| E16 | Cross-origin redirect leaks API key | I, T | Origin pin; strip headers |
| E17 | `..`/UNC path escapes models | T, E | Slug CHECK; root containment |
| E18 | SERP HTML rendered in browser console | S, E | Text-only; CSP; fuzz |
| E19 | Full disk mid-batch | D, T | Abort; no cursor advance |
| E20 | PG19 drop during COPY | D | Backoff; idempotent re-upsert |

---

## 5. SBOM/CBOM Impact & Measurable Definition of Done

### SPEC-03-DOD-001: Verification Criteria for `SPEC-03`
1. **CycloneDX v1.7 SBOM & CBOM Traceability:** Go stdlib `net/http` (`TLS 1.3`
   `crypto/tls`), `golang.org/x/net/html` (Apache-2.0 compatible BSD-3-Clause),
   `SHA-256` URL/content hashing, the `windsor` connector descriptor, and
   Windows DPAPI secret zeroization register under `SPEC-00-SBOM-001` with
   `0` Critical/High/KEV CVEs.
2. **Geometry & Zero Hardcoding:**
   `specs/03-dual-cms-connectors-and-telemetry-sync.md` is UTF-8 (no BOM),
   `LF`-only, with greppable `SPEC-03-*` IDs and zero hardcoded URLs,
   taxonomies, or limits. Markdown is exempt from the non-Markdown line/width
   caps per `AGENTS.md` Section 5.
3. **18-Skill DPAPI Gate:** Verified `PASS` across all 6 builder skills and 12
   in-session subagent reviewers on both `pre-commit` and `pre-push`.
4. **Chaos & Availability:** Offline chaos tests cover SIGKILL/power loss,
   PG/NATS drops, 429/503 storms, CUDA OOM, mod panic, model swap/delete,
   and Windsor/GSC/Bing/GA4/DataForSEO retries with `0` crashes and `0`
   data loss.
