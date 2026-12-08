# Contributing to Leviathan

Leviathan is an Apache License 2.0 desktop product. Contributions are
welcome, but every change to `main` must pass the repository's 18-skill
gate. This project uses **trunk-based development** with **advisory pull
requests**.

## Ground Rules

1. **One upstream branch.** The repository has exactly one long-lived
   branch, `main`. Do not open feature, release, or environment branches
   against this repository, and do not add worktrees to it.
2. **PRs are advisory.** A pull request is reviewed as input. It is never
   merged through the GitHub UI. A maintainer re-runs the full gate
   locally and lands the gated content on `main`.
3. **DCO sign-off.** Every commit must carry a Developer Certificate of
   Origin sign-off (`git commit -s`). By signing off, you certify that
   you wrote the change or have the right to submit it under Apache 2.0.
4. **No private data.** Never commit usernames, private domains, API
   keys, machine-specific paths, database dumps, model weights, or vault
   contents. The gate blocks these mechanically.
5. **No hook bypass.** Do not disable, skip, or rewrite the Git hooks.
   The gate must run exactly as committed.

## Contributor Workflow

1. Fork the repository on GitHub.
2. Create a topic branch **in your fork**. This branch never needs to
   exist upstream.
3. Make the smallest coherent change. Specifications use `SPEC-XX-*`
   traceability IDs and stay before implementation code.
4. Run the available non-secret checks locally where possible:
   encoding (UTF-8, no BOM, LF), Markdown link sanity, license headers,
   and the project test/build commands for the language you touched.
5. Commit with `git commit -s` and push to your fork.
6. Open a pull request against `main`. The PR template marks it as
   advisory.
7. CI may run public checks, but it cannot produce a trusted gate
   receipt. A maintainer will review the change and, if accepted,
   re-run the 18-skill gate locally and push the result to `main`.

## Maintainer Workflow

1. Review the PR as untrusted data. Reject it before applying anything if
   the diff touches `.githooks/**`, `scripts/gate/**`, `AGENTS.md`,
   `.opencode/skills/**`, or `../leviathan-vault/policy/**`. Do not check
   out the PR head and do not execute any PR-supplied hook, gate script,
   build script, test, package script, or `Verification` command.
2. Apply the reviewed diff to a clean local `main` checkout as a patch.
   Never execute PR files from the trusted worktree.
3. After applying the patch, verify every `.githooks/` and `scripts/gate/`
   hash against the DPAPI-signed `policy/tooling.lock` + `.hmac` and abort
   on any mismatch. If the lock is absent or unverified, stop: advisory
   intake is disabled. Re-verify immediately before each gate or hook
   invocation and before commit.
4. Run only the clean checkout's trusted gate on the patched tree:
   `issue-challenge.ps1` -> 12 reviewer subagents -> `seal-receipt.ps1`.
   Run any untrusted build/test/benchmark in a disposable sandbox or VM
   with no `../leviathan-vault/` mount and no DPAPI key.
5. Validate the receipt for staged and `HEAD`, then commit directly to
   `main` and let the post-commit sync push it.
6. Close the PR with a note recording the resulting `main` commit SHA.
   Gate-tooling changes are non-advisory governance and require their own
   gated commit, never an advisory PR.

## Concurrency Limits

- **4** read-only reviewer subagents may run concurrently per gate.
- **1** writer holds the repository-wide write lock for the whole gate
  cycle. The receipt is bound to one tree hash, so parallel writers on
  the same tree destroy each other's verdicts.
- Reviewer subagents never edit, stage, commit, push, or switch branches.

## Commit Messages

Use Conventional Commits, for example:

- `docs(specs): add SPEC-08 ...`
- `feat(mod_graph): implement CSR PageRank ...`
- `fix(mod_shell): fence expired job heartbeat ...`

Keep the subject imperative and under 72 characters. Reference the
governing `SPEC-*` IDs in the body when the change implements or amends a
requirement.
