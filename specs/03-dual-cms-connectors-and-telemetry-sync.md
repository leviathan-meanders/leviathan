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
   custom shortcodes or URL rules without modifying compiled Go or C++23 code.

### SPEC-03-CMS-002: Mechanical GET-Only CMS Transport & SSRF Guard
1. The `mod_corpus` HTTP client enforces a mechanical transport-layer verb
   guard permitting ONLY `GET` and `HEAD` requests. Any attempt by code or a
   mod descriptor to dispatch `POST`, `PUT`, `PATCH`, or `DELETE` against a
   WordPress or XenForo host aborts pre-socket with `ErrWriteVerbForbidden`
   (`0` remote publish, edit, merge, redirect, or delete capability).
2. Outbound CMS and telemetry sockets require `TLS 1.3` (with `TLS 1.2` AEAD
   fallback only when upstream servers lack 1.3), validate DNS answers before
   connect to block SSRF against loopback/link-local/RFC1918 private networks
   (unless explicitly unlocked in `portable.toml` for local staging tests),
   and unwrap Windows DPAPI `dpapi_secret_ref` credentials into zeroized byte
   slices strictly for header signing.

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
   UTF-8 HTML5 AST (`<script>`, `<style>`, `<iframe>`, inline event handlers,
   and hidden prompt-injection spans stripped), compute `content_sha256`, and
   skip downstream tokenization/CUDA embedding when `content_sha256` matches
   the stored row (`O(1)` unchanged-document skip).
3. **Cross-CMS Link Extraction:** Anchor tags resolving to either the
   workspace's WordPress domain/path or XenForo domain/subpath write normalized
   `dst_url_hash` (`SHA-256`) edges into `corpus.outbound_links` so
   `mod_graph` computes unified cross-CMS Personalized PageRank.

---

## 2. Search & Engagement Telemetry Pipelines (`mod_telemetry`)

### SPEC-03-TEL-001: GSC & Bing Webmaster Partitioned Delta Sync
1. `mod_telemetry` syncs **Google Search Console (`gsc`)** and **Bing Webmaster
   (`bing`)** daily `(date, page_url, query)` rows into monthly partitions of
   `telemetry.search_daily` (`0` cross-schema SQL joins to `corpus.*`; URLs
   join logically across module `ports` via canonical 64-hex `url_hash`).
2. Read-query `POST` endpoints required by search/analytics APIs (such as GSC
   `searchAnalytics.query` and GA4 `runReport`) are whitelisted strictly per
   immutable provider-descriptor path schemas over `TLS 1.3`.
3. Each run re-queries a configurable rolling finalization window (default `3`
   days) behind `telemetry.sync_cursors.watermark_date` and upserts rows
   idempotently (`ON CONFLICT DO UPDATE`) so retroactive search-engine metric
   adjustments converge cleanly without double-counting clicks or impressions.

### SPEC-03-TEL-002: GA4 Engagement & Untrusted SERP Snapshot Sync
1. **GA4 (`ga4`):** Syncs `engaged_sessions`, `avg_dwell_sec`, and
   `conversions` keyed by `(workspace_id, metric_date, url_hash)` into
   `telemetry.engagement_daily` to supply behavioral reward signals for
   `mod_discover` bandits and `mod_learn` calibration.
2. **SERP Snapshots (`dataforseo` / pluggable SERP provider):** Compresses raw
   top-10/top-20 SERP JSON payloads with `lz4` into `telemetry.serp_snapshots`.
   All external SERP titles, snippets, and scraped competitor blocks carry an
   immutable `untrusted_external = true` tag and MUST NEVER be concatenated
   into LLM system instructions or MCP tool arguments (`OWASP LLM01:2026`).

---

## 3. 8 GB RAM Streaming, Resilience, Checkpoints & OBS Privacy

### SPEC-03-RES-001: Bounded Streaming Memory, Rate Limiter & Breaker
1. **8 GB RAM Protection (`<= 32 MB` Sync Footprint):** Connectors stream HTTP
   response bodies through bounded `sync.Pool` buffers (`<= 4 MB` max response
   frame, `B <= 100` docs/batch) and flush each batch directly to PG19 `COPY` /
   `UNNEST` upserts (`0` full-corpus in-memory slice accumulation; `O(B)` RAM,
   `O(N)` time at `60,000+` documents; `0 allocs/op` steady-state URL/hash
   normalizers verified by Go `testing.B`).
2. **Rate Budgets & 3-State Circuit Breaker:** Per-connector token buckets
   enforce `rate_budget_rpm`, honor HTTP `429 Retry-After` headers with
   full-jitter exponential backoff, and open a per-connector circuit breaker
   after `3` consecutive `5xx`/timeout failures (`CLOSED -> OPEN -> HALF_OPEN`)
   so a down CMS or analytics API never stalls sibling connectors or UI views.

### SPEC-03-RES-002: Fenced Checkpoints, Pause/Resume/Repair & OBS Mask
1. After every committed batch `B`, the Temporal activity atomically updates
   `shell.job_checkpoints` (`items_done`, `items_total`, `phase_label`,
   `eta_seconds`, `cursor_payload`, `remaining_digest`, `fencing_token`) and
   emits an Embedded NATS JetStream progress frame (`<= 100 ms` UI latency).
2. Clicking **Pause** halts before the next page fetch and seals `PAUSED`;
   **Resume** (and automatic startup recovery) continues from the exact saved
   `cursor_payload`; **Repair** fences stale workers (`fencing_token + 1`),
   re-verifies the last `3` cursor pages idempotently, and heals partial gaps.
3. When OBS **Streamer Privacy Mode** is active, Gin SSE, logs, and job cards
   redact workspace domains, query tokens, and endpoint URLs automatically.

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
| E10 | Stale worker writes old rows | T, R | PG19 rejects old `fencing_token` |

---

## 5. SBOM/CBOM Impact & Measurable Definition of Done

### SPEC-03-DOD-001: Verification Criteria for `SPEC-03`
1. **CycloneDX v1.7 SBOM & CBOM Traceability:** Go stdlib `net/http` (`TLS 1.3`
   `crypto/tls`), `golang.org/x/net/html` (Apache-2.0 compatible BSD-3-Clause),
   `SHA-256` URL/content hashing, and Windows DPAPI secret zeroization register
   under `SPEC-00-SBOM-001` with `0` Critical/High/KEV CVEs.
2. **Geometry & Zero Hardcoding:**
   `specs/03-dual-cms-connectors-and-telemetry-sync.md` is UTF-8 (no BOM),
   `LF`-only, `<= 400` lines, and `<= 80` chars/line, with greppable
   `SPEC-03-*` IDs and zero hardcoded URLs, taxonomies, or limits.
3. **18-Skill DPAPI Gate:** Verified `PASS` across all 6 builder skills and 12
   in-session subagent reviewers on both `pre-commit` and `pre-push`.
