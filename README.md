# Leviathan

Leviathan is an open-source (**Apache License 2.0**) portable Windows
desktop **SEO & Content Intelligence Engine** with a headless MCP
server mode. No installer, no background service, no sign-up.

## What it is

A strict modular monolith built for 16 GB hosts with a `<= 8 GB` app Job Object:

- **Browser Console, API & MCP Host:** native Windows `Go 1.24+`
  (Angular 22 browser console at `127.0.0.1:7777`, in-memory **Gin** HTTP/SSE
  router, headless `stdio` MCP server; `0` Wails/WebView2). Zero Python anywhere.
- **Native Compute Engine:** multicore `C++23` + `CUDA`
  (`engine_cpp/`) — 12-family SEO/patent checks, snippet parsers,
  HDBSCAN/BERTopic, bandits, native TPE tuning, NSGA-II, plus
  custom kernels (1024-d ColBERTv2 MaxSim, CSR PageRank,
  Residual MLP). All CPU cores by default, async CUDA streams.
- **Messaging & Workflows:** embedded **NATS JetStream**
  (`<= 128 MB` RAM) for module events and GPU work queues;
  demand-started single-binary **Temporal** for durable sagas.
- **Dashboard:** `Angular 22` (zoneless Signals, `OnPush`,
  strict TypeScript), Material 3 Expressive,
  Kraken x BBC GEL x GOV.UK design, Apache ECharts,
  plain-English tooltips on 100% of controls.
- **Database & Knowledge Graph:** demand-started portable
  `PostgreSQL 19 + Apache AGE + pgvector` (`halfvec(1024)`),
  tuned for 16 GB hosts / `<= 8 GB` app (`shared_buffers = 1024MB`).

## Connectors & Outputs

Simultaneous read-only **WordPress (REST API v2) + XenForo 2.x
(REST API)** workspaces with equal ranking eligibility, shared
1024-d index, and dual exporters (WordPress Gutenberg/HTML and
XenForo BBCode). Connectors and app code never write to remote
sites — publishing stays a human copy-paste step.

Telemetry connectors: **Google Search Console**, **Bing Webmaster**,
**GA4**, **DataForSEO SERP**, and **Windsor.ai** unified marketing
data, all resolved from the workspace connector registry.

## Portable split-folder design

- `./` — replaceable app engine, sources, configs, runtimes.
- `../leviathan-vault/` — permanent data, models, keys, secrets
  (outside Git, never deleted on update).
- `./.cache/` — all tool caches, 7-day auto-pruned, hard
  `< 2 GB` ceiling.
- `0%` idle background CPU/RAM/VRAM when closed.

## Spec-first workflow

`AGENTS.md` + 6 builder skills + 12 subagent reviewers
-> researched specs (`specs/00`–`specs/11`)
-> clean-room modular code
-> hard-blocking gates (`100%` tests, `>= 95%`
coverage + mutation, CDP E2E, DPAPI-signed receipts).

## GitHub sync

Every commit auto-pushes `main` (plus tags) to GitHub.
Cut a release with `scripts/release.ps1 -Version 1.2.3` and the
`release` workflow publishes the GitHub Release with generated
notes automatically.

## Quick start

1. Copy `portable.toml.example` to `portable.toml`.
2. Place your vault next to the checkout as `../leviathan-vault/`.
3. Build, run, close. Nothing lingers.

## License

Apache License 2.0 — see [LICENSE](LICENSE).
