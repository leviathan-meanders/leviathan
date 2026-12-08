---
name: misra-safety-rules
description: >-
  Enforces mandatory MISRA C++:2023 safety, decidability, fixed-width
  typing, bounded-loop, no-narrowing, and deterministic memory rules across
  C++23, CUDA kernels, and Go system boundaries in Leviathan.
---

# Skill: MISRA C++:2023 & Deterministic Safety Rules

Load and apply this skill before writing, refactoring, or reviewing any
C++23, CUDA, or native interop code in Leviathan.

## 1. Deterministic Control Flow & Decidability

1. **Banned Unstructured Constructs:**
   - Zero `goto`, `setjmp`/`longjmp`, recursion (direct or mutual), comma
     operators, or side effects inside `sizeof`, `&&`, `||`, or `?:`
     operands.
2. **Bounded Loops & Exhaustive Branches:**
   - Every loop (`for`, `while`)—especially iterative solvers like PageRank,
     HDBSCAN, TPE, and NSGA-II—must enforce an explicit finite upper bound
     (`kMaxIterations`) to guarantee termination.
   - Always brace `if`, `else`, `for`, `while`, and `switch` bodies (`{}`),
     and make `switch` statements over `enum class` exhaustive.

## 2. Strict Type System & Checked Arithmetic

1. **Fixed-Width Primitives Only:**
   - Use `<cstdint>` fixed-width integer types (`int32_t`, `uint32_t`,
     `int64_t`, `uint64_t`, `size_t`) instead of platform-ambiguous `int`,
     `long`, or `unsigned`.
2. **Zero Implicit Narrowing or C-Style Casts:**
   - Compile with `-Wall -Wextra -Wconversion -Wsign-conversion -Wshadow
     -Werror`. Never mix signed and unsigned operands implicitly.
   - Ban C-style `(T)x` and functional `T(x)` casts; use `static_cast<T>(x)`.
     Ban `reinterpret_cast` outside isolated C-ABI boundary wrappers; use
     `std::bit_cast` where bit-level representation transfer is required.
3. **Numerical & Division Guards:**
   - Validate denominators (`!= 0`), floating-point inputs (`std::isfinite`),
     and integer overflow bounds prior to arithmetic or vector normalization.

## 3. Memory Safety & Hot-Path Heap Prohibition

1. **Zero Raw Owning Pointers or C Arrays:**
   - Never call raw `new`, `delete`, `malloc`, or `free` in domain logic.
   - Replace raw C arrays (`T arr[N]`) and pointer arithmetic with
     `std::array<T, N>` and bounds-validated `std::span<T>`.
2. **No Dynamic Heap Allocation After Arena Initialization:**
   - Preallocate fixed host arenas (`<= 2048 MB` budget on 16 GB host / `<= 8 GB` app machines)
     and GPU buffers at stage startup; hot-path checks, scoring, and kernel
     dispatches must perform `0` dynamic heap allocations.
3. **Mandatory Return Checking:**
   - Annotate all status- and value-returning functions `[[nodiscard]]`;
     discarding a return value is a hard compile and gate failure.

## 4. CUDA Kernel & C-ABI Boundary Rules

1. **CUDA Kernel Safety:**
   - Guard every kernel entry with explicit index bounds (`if (idx >= count)
     { return; }`), forbid in-kernel dynamic `malloc`, bound shared memory
     statically, and check every `cudaError_t` and `cudaGetLastError()`.
2. **Formal C-ABI Deviation Isolation:**
   - Calls into prebuilt C APIs (`onnxruntime`, `libxgboost`, `ggml`, Win32)
     must live strictly inside dedicated RAII wrapper files with documented
     MISRA boundary records in `specs/`.
