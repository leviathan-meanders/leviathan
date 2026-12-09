#pragma once

#include <cstddef>

namespace leviathan::engine {

// Embedding bounds keep all vector math decidable.
inline constexpr std::size_t kMinVectorDims = 64U;
inline constexpr std::size_t kMaxVectorDims = 4000U;

// L2-normalizes dim floats in place; returns false on bad input.
[[nodiscard]] bool NormalizeL2(float* vec, std::size_t dim);

// Cosine similarity of two dim-vectors; 0 on bad input.
[[nodiscard]] float CosineSim(
    const float* left,
    const float* right,
    std::size_t dim);

}  // namespace leviathan::engine
