---
name: ultra-low-latency
description: >-
  Enforces cache-aligned lock-free data structures, zero-copy arenas, AVX2
  SIMD, pinned sub-2ms async CUDA streams, 16 GB host / `<= 8 GB` app bounds, and live OBS
  Studio + DAW (FL Studio) capture and frame-pacing coexistence.
---

# Skill: Ultra-Low-Latency & OBS / DAW Coexistence

Load and apply this skill across all Go, Gin, NATS JetStream, C++23, CUDA,
and browser-console window specifications and implementations.

## 1. CPU Cache, Memory & Zero-GC Latency Rules

1. **Cache-Line Alignment & Data-Oriented Layout:**
   - Align shared atomics, ring-buffer cursors, and per-thread worker slots
     to 64-byte cache lines (`alignas(64)`) to prevent false sharing across
     all logical CPU cores.
   - Prefer contiguous Structure-of-Arrays (SoA) buffers over pointer-chasing
     trees or linked lists so `AVX2` SIMD lanes stay saturated.
2. **Zero-Copy Arenas & Zero-GC Pressure:**
   - Memory-map (`mmap` / `CreateFileMappingW`) quantized model weights
     read-only instead of copying gigabytes into heap RAM, keeping total
     active application RAM `<= 8192 MB` on 16 GB host / `<= 8 GB` app Windows machines.
   - Use preallocated thread-local bump arenas in C++23 and value structs /
     `sync.Pool` byte buffers in Go/Gin/NATS to eliminate GC stop-the-world
     spikes.
   - Pass flat binary payloads (zero JSON re-parsing on large float16/int32
     arrays) across Go <-> C++ engine IPC and NATS JetStream subjects.

## 2. CUDA Low-Latency Streaming (`<= 3.8 GB` Base Cap)

1. **Pinned Staging & Async Overlap:**
   - Stage host-to-device transfers through bounded `cudaMallocHost` pinned
     ring buffers over non-blocking `cudaStream_t` (`cudaStreamNonBlocking`)
     so tokenization overlaps GPU execution.
2. **Sub-2ms Time-Sliced Kernel Dispatches:**
   - Tile batch inference, ColBERTv2 MaxSim, and PageRank `SpMV` dispatches
     into `< 2 ms` GPU slices so Windows WDDM never stalls desktop or video
     compositors.

## 3. OBS Studio (`obs64.exe`) & DAW (`FL64.exe`) Coexistence

1. **OBS Window Capture Discovery & Streamer Safety:**
   - Configure the browser console window with `ContentProtectionEnabled: false`, a
     stable window title (`"Leviathan"`), and standard DWM hardware
     composition so OBS Studio **Window Capture** (`Windows Graphics Capture`
     and `BitBlt`) discovers and captures Leviathan immediately with zero
     black-screen failures.
   - Provide a one-click **Streamer Privacy Mode** in the UI shell that
     redacts API keys, tokens, and private URLs during live OBS capture.
2. **Live OBS NVENC/VRAM & Frame-Pacing Guard:**
   - Poll active processes and `cudaMemGetInfo` before every GPU lease. When
     `obs64.exe` is running, reserve `>= 1500 MB` free VRAM for OBS D3D11
     scene compositing and NVENC encoder surfaces
     (`effective_cap = min(3800 MB, free_vram - 1500 MB)`).
   - When `obs64.exe` or a DAW (`FL64.exe`) is active, reserve 2 logical CPU
     threads for real-time encoding/ASIO audio while keeping all Leviathan
     workers at `BELOW_NORMAL_PRIORITY_CLASS`, preventing dropped 60fps OBS
     frames or audio buffer underruns.
