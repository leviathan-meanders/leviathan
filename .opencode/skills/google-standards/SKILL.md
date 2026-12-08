---
name: google-standards
description: >-
  Enforces mandatory Google Go Style Guide and Google C++ Style Guide rules
  (-fno-exceptions, -fno-rtti, explicit ownership, std::expected status
  codes, clarity-first naming, and synchronous concurrency) in Leviathan.
---

# Skill: Google Go & C++ Engineering Standards

Load and apply this skill before writing, refactoring, or reviewing any Go or
C++23/CUDA specification or source file in Leviathan.

## 1. Google C++ Style Guide Mandatory Rules (`engine_cpp/`)

1. **Zero Exceptions & Zero RTTI:**
   - Compile all C++23 and host CUDA translation units with `-fno-exceptions`
     and `-fno-rtti` (`/EHs-c- /GR-` under MSVC-compatible drivers).
   - Never use `throw`, `try`, `catch`, `dynamic_cast`, or `typeid`.
   - Propagate recoverable failures explicitly via `std::expected<T, Status>`
     with `[[nodiscard]]` status codes.
2. **Single Clear Ownership & RAII:**
   - Every dynamically lifetime-managed resource has exactly one owner
     (`std::unique_ptr` or move-only RAII handle). Avoid `std::shared_ptr`
     unless shared lifetime is mathematically required and documented.
   - Pass read-only inputs by value (small trivially copyable types) or
     `const T&` / `std::span<const T>` / `std::string_view`.
3. **Header, Namespace & Declaration Hygiene:**
   - Place all engine code under `namespace leviathan::engine` (or explicit
     sub-namespaces). Never write `using namespace` in headers or sources.
   - Make all single-argument constructors and conversion operators
     `explicit`.
   - Declare headers self-contained with `#pragma once` and minimal includes
     (Include-What-You-Use; forward-declare only when needed).
   - Ban non-trivial static or global objects with dynamic initializers or
     destructors (prevents static initialization order fiascos).
4. **Google Naming Conventions:**
   - Types, structs, enums, functions: `PascalCase` (`ComputeMaxSim`).
   - Local variables & parameters: `snake_case` (`token_count`).
   - Private class data members: trailing underscore `snake_case_` (`pool_`).
   - Compile-time & enum constants: `kPascalCase` (`kVectorDims = 1024`).

## 2. Google Go Style Guide Mandatory Rules (`cmd/`, `modules/`)

1. **Clarity, Simplicity & Package Naming:**
   - Write straightforward, readable control flow; avoid clever reflection,
     deep interface hierarchies, or generic over-abstraction.
   - Name packages with short lowercase nouns (`corpus`, `ports`, `lease`);
     ban catch-all `util`, `common`, `helpers`, or `shared` packages.
   - Avoid stutter in exported identifiers (`corpus.Document`, never
     `corpus.CorpusDocument` inside package `corpus`).
2. **Synchronous APIs & Bounded Concurrency:**
   - Prefer synchronous functions; let callers manage concurrency explicitly
     via `errgroup.Group` and `ctx context.Context` cancellation.
   - Every goroutine must have a deterministic exit condition and observable
     completion wait before its parent scope returns.
3. **Receiver, Value & Error Discipline:**
   - Keep receiver types consistent across a struct (all pointer or all value
     receivers) with short 1-2 letter receiver names (`s *Service`).
   - Return concrete structs and accept small consumer-defined interfaces.
   - Format error strings lowercase without trailing punctuation and wrap
     underlying causes with `fmt.Errorf("context: %w", err)`.
4. **Testing Discipline:**
   - Write deterministic table-driven tests using descriptive `got` / `want`
     comparisons (`cmp.Diff` or explicit field checks) and subtests.
