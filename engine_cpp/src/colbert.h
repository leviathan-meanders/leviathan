#pragma once

#include <cstddef>

namespace leviathan::engine {

// Late-interaction caps keep MaxSim decidable on CPU fallback.
inline constexpr std::size_t kMaxQueryTokens = 128U;
inline constexpr std::size_t kMaxDocTokens = 4096U;
inline constexpr std::size_t kMinColbertDims = 64U;
inline constexpr std::size_t kMaxColbertDims = 4000U;

// Sum of per-query-token max dot products over doc tokens.
[[nodiscard]] float ColbertMaxSim(
    const float* query,
    std::size_t query_tokens,
    const float* doc,
    std::size_t doc_tokens,
    std::size_t dim);

}  // namespace leviathan::engine
