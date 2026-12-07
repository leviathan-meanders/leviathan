# Leviathan

Leviathan is an open-source (**Apache License 2.0**) portable Windows
desktop **SEO & Content Intelligence Engine** with a headless MCP
server mode. No installer, no background service, no sign-up.

## What it is

A strict modular monolith:

- **Go + Wails** desktop shell (portable `.exe`, zero install)
- **Angular 22** front end
- Portable **PostgreSQL 19 + Apache AGE + pgvector** data engine
- Stateless **Python** ML worker for scoring and checks

One codebase, one binary family, every module behind a reviewed
interface. If a module cannot prove its contract, it does not ship.

## Portable split-folder design

- `./` — the replaceable app engine (this repository)
- `../leviathan-vault/` — permanent user data, model weights, and
  keys (lives outside Git, never deleted on update)

Copy `portable.toml.example` to `portable.toml` for local runs.
When Leviathan is closed it holds **0% idle background
CPU/RAM/VRAM**: no services, no tray agents, no schedulers.

## Spec-first workflow

Every feature travels the same road:

`AGENTS.md` + strict coding and subagent review skills
-> researched specs
-> modular code
-> hard-blocking quality gates

Gates measure; reviewers judge. Nothing merges on vibes.

## GitHub sync

Every local commit auto-pushes `main` (plus tags) to GitHub.
Cut a release with `scripts/release.ps1 -Version 1.2.3` and the
`release` workflow publishes the GitHub Release with generated
notes automatically.

## Quick start

1. Copy `portable.toml.example` to `portable.toml`.
2. Place your vault next to the checkout as `../leviathan-vault/`.
3. Build, run, close. Nothing lingers.

## License

Apache License 2.0 — see [LICENSE](LICENSE).
