---
name: google-benchmark
description: >-
  Enforces mandatory Google Benchmark (C++23/CUDA) and Go testing.B +
  benchstat microbenchmarks, dead-code-elimination barriers, multicore
  scaling proofs, and zero-allocation hot-path gates in Leviathan.
---

# Skill: Google Benchmark & Regression Verification

Load and apply this skill whenever specifying, implementing, or modifying
compute kernels, SEO gates, parsers, graph algorithms, NATS pipelines, or
database/IPC hot paths in Leviathan.

## 1. Mandatory Benchmark Coverage

1. **No Unbenchmarked Hot Paths:**
   - Every C++23/CUDA compute unit in `engine_cpp/` must ship with a paired
     `*_bench.cpp` target built against **Google Benchmark**
     (`google/benchmark`).
   - Every Go hot path (Gin handlers, NATS JetStream consumers, MCP tools,
     document normalizers, exporters) must ship with `BenchmarkXxx(b
     *testing.B)` in `*_bench_test.go`.

## 2. Google Benchmark (`C++23` & `CUDA`) Rules

1. **Defeating Dead-Code Elimination:**
   - Wrap computed results and mutable buffers in
     `benchmark::DoNotOptimize(result)` inside `for (auto _ : state)` so the
     optimizer cannot elide measured work.
   - Call `benchmark::ClobberMemory()` when benchmarking memory writes,
     cache-line loads, lock-free queues, or arena resets.
2. **Setup Isolation & Multicore Scaling:**
   - Allocate arenas, load fixtures, and warm caches *outside* the timed
     `for (auto _ : state)` loop. Never perform file/network I/O inside a
     timed microbenchmark loop.
   - Report throughput explicitly via `state.SetItemsProcessed(...)` and
     `state.SetBytesProcessed(...)`.
   - Benchmark multicore scaling across logical CPU threads using
     `->ThreadRange(1, max_threads)` and input scaling via
     `->RangeMultiplier(2)->Range(min_n, max_n)`.
3. **CUDA Kernel Timing:**
   - Measure device latency with `cudaEventRecord` / `cudaEventElapsedTime`
     paired with `->UseManualTime()` so host launch overhead and GPU compute
     time are both accurately captured.

## 3. Go `testing.B` & `benchstat` Rules

1. **Zero-Allocation Hot Paths:**
   - Call `b.ReportAllocs()` and `b.ResetTimer()` after fixture setup in
     every Go benchmark, assigning outputs to a package-scope sink variable
     in `_bench_test.go` to prevent compiler elision.
   - Hot-path parsers, ring buffers, and normalizers must sustain
     `0 allocs/op` (`0 B/op`) at steady state.
2. **Statistical Regression Blocking:**
   - Run C++ benchmarks with `--benchmark_repetitions=5
     --benchmark_report_aggregates_only=true` (JSON output stored in
     `./.cache/bench/`) and Go benchmarks with `-count=6` verified via
     `benchstat`. Any `> 3%` statistically significant latency regression or
     new hot-path heap allocation blocks the commit.
