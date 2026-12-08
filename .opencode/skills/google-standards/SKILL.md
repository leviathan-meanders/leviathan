---
name: google-standards
description: >-
  Enforces mandatory Google Go Style Guide, Google C++ Style Guide, and
  Google Abseil (absl::StatusOr, absl::Mutex -Wthread-safety proofs, and
  cache-local containers) under -fno-exceptions and -fno-rtti in Leviathan.
---

# Skill: Google Go, C++ & Abseil Engineering Standards

Load and apply this skill before writing, refactoring, or reviewing any Go or
C++23/CUDA specification or source file in Leviathan.

## 1. Google C++ Style Guide & Mandatory Abseil Rules (`engine_cpp/`)

1. **Zero Exceptions, Zero RTTI & `absl::StatusOr<T>`:**
   - Compile all C++23 and host CUDA translation units with `-fno-exceptions`
     and `-fno-rtti` (`/EHs-c- /GR-` under MSVC-compatible drivers).
   - Never use `throw`, `try`, `catch`, `dynamic_cast`, or `typeid`.
   - Use `absl::Status` and `absl::StatusOr<T>` (annotated `[[nodiscard]]`)
     as the canonical error-handling contract across engine APIs.
2. **Abseil Compile-Time Thread-Safety Proofs (`-Wthread-safety`):**
   - Compile every C++23 target with Clang `-Wthread-safety` and
     `-Werror=thread-safety`.
   - Synchronize shared mutable state with `absl::Mutex` / `absl::MutexLock`
     and annotate every guarded member and method with `ABSL_GUARDED_BY`,
     `ABSL_PT_GUARDED_BY`, `ABSL_EXCLUSIVE_LOCKS_REQUIRED`,
     `ABSL_SHARED_LOCKS_REQUIRED`, and `ABSL_LOCKS_EXCLUDED`.
3. **Abseil Zero-Overhead Views & Cache-Local Containers:**
   - Pass non-owning slices via `absl::Span<const T>` and strings via
     `absl::string_view`; pass non-owning callbacks via `absl::FunctionRef`.
   - Prefer `absl::FixedArray<T>`, `absl::InlinedVector<T, N>`, and
     `absl::flat_hash_map` / `absl::flat_hash_set` inside pre-sized stages
     instead of pointer-heavy `std::unordered_map` or raw pointer arrays.
4. **Single Clear Ownership, Namespaces & Naming:**
   - Every heap/device resource has one RAII owner (`std::unique_ptr` or
     move-only handle). Never write `using namespace`; place engine symbols
     inside `namespace leviathan::engine`.
   - Mark single-argument constructors `explicit`, keep headers self-
     contained (`#pragma once`), and forbid non-trivial static globals.
   - Naming: `PascalCase` types/functions, `snake_case` locals, trailing
     `snake_case_` private fields, and `kPascalCase` constants.

## 2. Google Go Style Guide Mandatory Rules (`cmd/`, `modules/`)

1. **Clarity, Simplicity & Package Naming:**
   - Write direct control flow; avoid reflection or generic over-abstraction.
   - Use short lowercase noun packages (`corpus`, `ports`, `lease`); ban
     `util`, `common`, `helpers`, or stutter (`corpus.Document`).
2. **Synchronous APIs & Bounded Concurrency:**
   - Prefer synchronous functions; bound concurrent work via `errgroup.Group`
     and `ctx context.Context` with deterministic goroutine exit waits.
3. **Receiver, Value & Error Discipline:**
   - Keep struct receiver types uniform (`s *Service`), accept small
     consumer-defined interfaces, return concrete structs, and wrap lowercase
     errors via `fmt.Errorf("context: %w", err)`.
4. **Testing Discipline:**
   - Write deterministic table-driven tests with `got` / `want` diffs.
