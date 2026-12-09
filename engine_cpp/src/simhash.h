#pragma once

#include <cstddef>
#include <cstdint>

namespace leviathan::engine {

// FNV-1a 64-bit basis and prime for deterministic token hashing.
inline constexpr std::uint64_t kFnvOffset64 = 14695981039346656037ULL;
inline constexpr std::uint64_t kFnvPrime64 = 1099511628211ULL;

// Input ceilings keep every kernel loop bounded and decidable.
inline constexpr std::size_t kMaxInputBytes = 1048576U;
inline constexpr std::size_t kMaxTokens = 4096U;
inline constexpr std::size_t kHashBits = 64U;

// 64-bit FNV-1a over exactly len bytes; returns 0 on bad input.
[[nodiscard]] std::uint64_t Fnv1a64(
    const char* data,
    std::size_t len);

// Charikar SimHash over up to 4096 token hashes; 0 on bad input.
[[nodiscard]] std::uint64_t SimHash64(
    const std::uint64_t* hashes,
    std::size_t count);

// Hamming distance between two 64-bit fingerprints (0..64).
[[nodiscard]] int HammingDistance(
    std::uint64_t left,
    std::uint64_t right);

}  // namespace leviathan::engine
