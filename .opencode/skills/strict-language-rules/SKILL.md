---
name: strict-language-rules
description: >-
  Enforces strict typing, error handling, 400/80/60 code geometry, and zero
  linter suppressions across Go, Angular 22 TypeScript, Python 3.12+, SQL,
  and automation scripts in Leviathan.
---

# Skill: Strict Language Rules

Load and apply this skill before writing, refactoring, or reviewing any
specification snippet, configuration, test, migration, or source file in
Leviathan.

## 1. Universal Geometry & Zero-Suppression Rules

1. **Physical File Limits (All Non-Markdown Files):**
   - **Max File Length:** `400` physical lines (including blanks, comments,
     imports, and tests).
   - **Max Line Width:** `80` UTF-8 characters per line.
   - **Max Function Length:** `60` physical lines per function, method,
     constructor, lambda, or test block.
   - **Encoding & Newlines:** UTF-8 without BOM and Unix `LF` (`\n`) only.
2. **Natural Splitting (No Line Cramming):**
   - When a file approaches `400` lines or a function approaches `60` lines,
     extract cohesive helper functions or sibling files by responsibility.
   - Never chain dense one-liners or strip helpful error handling to hide
     line counts.
3. **Zero Suppression & Zero Bypass Law:**
   - Forbidden tokens anywhere in the repository: `//nolint`,
     `/* eslint-disable`, `// eslint-disable`, `@ts-ignore`,
     `@ts-expect-error`, `# noqa`, `# type: ignore`, `# pragma: no cover`.
   - Never run `git commit --no-verify` or `git push --no-verify`.
4. **Clean-Slate Public Privacy:**
   - Never hardcode personal usernames, private domains, machine paths, or
     live credentials in code, tests, fixtures, or comments.

## 2. Go 1.24+ Rules (Desktop Host, MCP Server & Gate)

1. **Context & Cancellation:**
   - Accept `ctx context.Context` as the first parameter on every function
     performing I/O, SQL, RPC, HTTP, or subprocess execution.
   - Bound every goroutine with `ctx` cancellation or `errgroup.Group`;
     never spawn fire-and-forget background goroutines.
2. **Explicit Error Handling:**
   - Check every returned `error` immediately; never assign an error to `_`.
   - Wrap propagated errors with context: `fmt.Errorf("op name: %w", err)`.
   - Use typed errors or sentinel errors checked via `errors.Is` and
     `errors.As`.
   - Never call `panic` outside top-level `main()` startup wiring.
3. **Strict Types & Zero Global State:**
   - Avoid `any` (`interface{}`); use concrete structs, small interfaces
     defined by the consumer, or constrained generics.
   - Ban `init()` functions and mutable package-level global variables; pass
     dependencies explicitly through constructors.
4. **Windows Process & Concurrency Safety:**
   - Attach all spawned child processes (`postgres`, `python`, subagents) to
     a Windows Job Object with `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`.
   - Run background batch workers at `BELOW_NORMAL_PRIORITY_CLASS`.
   - All packages must pass `go vet` and `go test -race`.

## 3. TypeScript & Angular 22 Rules (Desktop Dashboard)

1. **Maximum Compiler Strictness:**
   - Require `strict: true`, `noImplicitAny: true`, `strictNullChecks: true`,
     `noUncheckedIndexedAccess: true`, `exactOptionalPropertyTypes: true`,
     `noImplicitOverride: true`, `noPropertyAccessFromIndexSignature: true`,
     and Angular `strictTemplates: true`.
2. **Banned Unsafe Constructs:**
   - Never use `any`, non-null assertions (`value!`), unsafe casts
     (`as unknown as T`), `eval`, or untyped `Function` / `Object`.
   - Type external JSON/RPC payloads as `unknown` and narrow them with
     explicit runtime type guards before use.
3. **Zoneless Angular 22 Architecture:**
   - Build standalone components only with
     `changeDetection: ChangeDetectionStrategy.OnPush`.
   - Drive all state via Angular Signals (`signal`, `computed`,
     `input.required`, `output`); avoid manual `.subscribe()` leaks.
   - Split every component into separate `.ts`, `.html`, `.scss`, and
     `.spec.ts` files, and extract Apache ECharts option builders into pure
     typed helper files.
4. **Noob-Friendly UX Contract:**
   - Every visible metric, chart, badge, and setting control must bind a
     plain-English beginner tooltip (1–2 jargon-free sentences).

## 4. Python 3.12+ Rules (Check Suite & Stateless ML Worker)

1. **Strict Static Typing:**
   - Begin every `.py` file with `from __future__ import annotations`.
   - Annotate 100% of function parameters, return types, and attributes so
     every file passes `mypy --strict` with zero `Any` usage.
   - Model immutable contracts with `@dataclass(frozen=True, slots=True)`,
     `TypedDict`, or `Protocol`.
2. **Deterministic Error & Resource Handling:**
   - Never write bare `except:` or swallowed `except Exception:`; catch
     narrow exception classes and raise typed domain exceptions.
   - Release ONNX, GGUF, and XGBoost GPU buffers explicitly (`del` + session
     close) at the end of every batch stage to stay `<= 3.8 GB` VRAM.
   - Seed all stochastic routines (`numpy`, `xgboost`, `optuna`, bandits)
     explicitly for reproducible test runs.
3. **Two-Tier Dependency Cap:**
   - Deterministic check scripts use the Python standard library only.
   - The isolated ML worker tier uses only approved lean native wheels
     (`onnxruntime-directml`, `xgboost`, `optuna`, `hdbscan`, `numpy`,
     `tokenizers`, `llama-cpp-python`). Never import `torch`, `pandas`, or
     `spacy`.

## 5. PostgreSQL 19, Apache AGE & `pgvector` SQL Rules

1. **Explicit Qualification & Parameterization:**
   - Qualify every object with its owning module schema
     (`corpus.documents`, `learn.model_runs`).
   - Use positional parameters (`$1`, `$2`) for all values and parameterized
     `agtype` inputs for Apache AGE `cypher(...)` queries; never interpolate
     strings into SQL or Cypher.
   - Never use `SELECT *`; enumerate required columns explicitly.
2. **Types, Constraints & Safe Migrations:**
   - Use `TIMESTAMPTZ` for all timestamps, `halfvec(1024)` for all 1024-d
     dense embeddings, and explicit `NOT NULL` and `CHECK` constraints.
   - Wrap migrations in forward-only transactions (`BEGIN; ... COMMIT;`)
     that preserve existing user vault data without destructive drops.

## 6. Shell & PowerShell Automation Rules

- **PowerShell (`.ps1`):** Enable `Set-StrictMode -Version Latest` and
  `$ErrorActionPreference = 'Stop'` at the top of every script.
- **POSIX Hooks (`.sh`):** Start with `#!/usr/bin/env sh` and `set -eu`, and
  double-quote every variable expansion (`"$var"`).

## 7. Mandatory Pre-Finish Checklist

Before completing any file edit, verify all six invariants:
1. Every touched non-Markdown file is `<= 400` lines, `<= 80` chars/line,
   and `<= 60` lines/function.
2. File encoding is UTF-8 without BOM with `0` `CRLF` characters.
3. Zero banned suppression comments exist in the diff.
4. All functions and types satisfy strict compiler/linter checks.
5. Zero private domains, usernames, or local machine paths appear anywhere.
6. Every CMS assumption treats WordPress and XenForo with equal, read-only
   parity.
