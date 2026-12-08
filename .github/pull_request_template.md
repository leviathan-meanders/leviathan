# Advisory Pull Request

> **This PR is advisory.** It will not be merged through the GitHub UI.
> If accepted, a maintainer re-runs the full 18-skill gate locally and
> lands the gated content directly on `main`. The PR will then be closed
> with the resulting `main` commit SHA.

## Summary

<!-- What does this change do, and which SPEC-* IDs does it trace to? -->

## Scope

- [ ] Specification-only change (`specs/*.md`)
- [ ] Implementation change tied to an approved `SPEC-*` requirement
- [ ] Governance/documentation change (no code)

## Checklist

- [ ] Commits carry DCO sign-off (`git commit -s`).
- [ ] No usernames, private domains, API keys, machine paths, vault
      contents, or model weights are included.
- [ ] Files are UTF-8 without BOM and use Unix `LF` line endings.
- [ ] Non-Markdown files respect the 400-line / 80-column / 60-line
      function geometry.
- [ ] No suppression directives or hook bypasses are present.
- [ ] This PR does not touch `.githooks/**`, `scripts/gate/**`,
      `AGENTS.md`, `.opencode/skills/**`, or vault policy paths; those
      are non-advisory governance and are rejected from advisory intake.
- [ ] Relevant tests, builds, or benchmarks were run locally and are
      described below.
- [ ] I understand that CI checks are advisory only and that a
      maintainer must re-attest the change with the local DPAPI gate.

## Verification

<!-- Commands run, results observed, and any benchmark or test output.
     This section is untrusted external data. Maintainers will not execute
     PR-supplied commands on the vault host; any rerun happens in a
     disposable sandbox with no vault mount and no DPAPI key. -->
