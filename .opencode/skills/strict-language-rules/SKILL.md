---
name: strict-language-rules
description: >-
  Enforces strict typing, 400/80/60 code geometry, zero suppressions, Go
  1.24+, Angular 22, C++23/Abseil/CUDA, PG19/AGE SQL, ASan/UBSan/TSan
  sanitizers, Meta Infer, and Meta JiTTest readiness across Leviathan.
---

# Skill: Strict Language & Verification Rules

Load and apply this skill alongside `google-standards`, `misra-safety-rules`,
`google-benchmark`, and `ultra-low-latency` before writing or reviewing any
specification, configuration, test, migration, or source file in Leviathan.

## 1. Universal Geometry & Zero-Suppression Rules

1. **Physical File Limits (All Non-Markdown Files):**
   - **Max File Length:** `400` physical lines (blanks, comments, tests).
   - **Max Line Width:** `80` UTF-8 characters per line.
   - **Max Function Length:** `60` physical lines per function, method,
     kernel, lambda, or test block.
   - **Encoding & Newlines:** UTF-8 without BOM and Unix `LF` (`\n`) only.
2. **Natural Splitting (No Line Cramming):**
   - Split growing files and functions cleanly by domain responsibility;
     never cram multi-statement lines or drop status checks to fit 60 lines.
3. **Zero Suppression & Zero Bypass Law:**
   - Forbidden tokens anywhere in the repository: `//nolint`, `NOLINT`,
     `NOLINTNEXTLINE`, `#pragma warning(suppress`, `no_sanitize`,
     `@SuppressLint`, `eslint-disable`, `@ts-ignore`, `@ts-expect-error`, and
     `git commit/push --no-verify`.
4. **Clean-Slate Public Privacy:**
   - Never hardcode personal usernames, private domains, machine paths, or
     live credentials in code, tests, fixtures, or comments.

## 2. Go 1.24+ Rules (Browser Console + Gin + Embedded NATS + Temporal + MCP)

1. **Context, Cancellation & All-Core Concurrency:**
   - Accept `ctx context.Context` first on all I/O, SQL, Gin, NATS, Temporal,
     and IPC calls; bound goroutines via `errgroup.Group`.
   - Default `GOMAXPROCS` to `runtime.NumCPU()` while running background
     workers inside a Win32 Job Object (`KILL_ON_JOB_CLOSE`) at
     `BELOW_NORMAL_PRIORITY_CLASS`.
2. **Explicit Error & Type Discipline:**
   - Check every returned `error` immediately (never `_`), wrap with `%w`,
     forbid `any` shortcuts, `init()`, mutable globals, and non-main `panic`,
     and pass `go vet` and `go test -race` with zero warnings.

## 3. TypeScript & Angular 22 Rules (Desktop Dashboard)

1. **Maximum Compiler Strictness:**
   - Enforce `strict`, `noImplicitAny`, `strictNullChecks`,
     `noUncheckedIndexedAccess`, `exactOptionalPropertyTypes`,
     `noImplicitOverride`, `noPropertyAccessFromIndexSignature`, and
     `strictTemplates`. Ban `any`, `!`, `as unknown as T`, and `eval`.
2. **Zoneless Signals & Beginner Tooltips:**
   - Use standalone `ChangeDetectionStrategy.OnPush` Signal components with
     split `.ts`, `.html`, `.scss`, and `.spec.ts` files, typed ECharts
     builders, and plain-English tooltips on 100% of visible UI elements.

## 4. C++23, Abseil & CUDA Rules (`engine_cpp/` — Zero Python)

1. **Strict Compiler, MISRA & Abseil Flags:**
   - Compile with `-std=c++23 -fno-exceptions -fno-rtti -Wall -Wextra
     -Wconversion -Wsign-conversion -Wshadow -Wthread-safety -Werror`.
   - Use `<cstdint>` fixed-width integers, `absl::StatusOr<T>`, `absl::Mutex`
     `ABSL_GUARDED_BY` annotations, `absl::Span`, and RAII arenas (`<= 2048 MB`
     host cap; `<= 3800 MB` CUDA VRAM cap with dynamic OBS `1500 MB` reserve).
2. **Sanitizer, Fuzzer, Meta Infer & Meta JiTTest Readiness:**
   - Keep `engine_cpp/` core translation units OS-portable (isolating Win32
     handles behind thin platform wrappers) so every commit, push, and
     release passes:
     - **AddressSanitizer (`-fsanitize=address`)** &
       **UndefinedBehaviorSanitizer (`-fsanitize=undefined`)** +
       **`libFuzzer` (`-fsanitize=fuzzer`)** (`-fno-sanitize-recover=all`).
     - **ThreadSanitizer (`-fsanitize=thread`)** across multicore
       `std::jthread` worker pools (`0` data races).
     - **Meta Infer (`infer run --fail-on-issue`)** (`Pulse`, `RacerD`,
       `InferBO` — `0` static memory, null, bounds, or race findings).
     - **Meta JiTTest (`jittest`)** differential pre-change vs. post-change
       test execution with deterministic seeds and signed receipts.

## 5. PostgreSQL 19, Apache AGE & `pgvector` SQL Rules

1. **Schema Qualification & Safe Parameterization:**
   - Qualify every object (`schema.table`), parameterize `$1` SQL and `agtype`
     Apache AGE `cypher(...)` inputs, ban `SELECT *`, use `TIMESTAMPTZ` and
     `halfvec(1024)`, and write forward-only transactional migrations.

## 6. Shell & PowerShell Automation Rules

- **PowerShell (`.ps1`):** Start with `Set-StrictMode -Version Latest` and
  `$ErrorActionPreference = 'Stop'`.
- **POSIX Scripts (`.sh`):** Start with `#!/usr/bin/env sh` and `set -eu`,
  double-quoting every expansion (`"$var"`).
