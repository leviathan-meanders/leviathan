#pragma once

#include <cstddef>
#include <cstdint>

namespace leviathan::engine {

// Eight search zones from Z0 TITLE to Z7 body plus Z5 anchor.
inline constexpr std::size_t kBm25Zones = 8U;
// Upper bound keeps per-document scoring bounded and decidable.
inline constexpr std::size_t kMaxDocTerms = 4096U;

// BM25F saturation and length normalization parameters.
struct Bm25fParams {
  float k1;
  float zone_b[8];
  float zone_weight[8];
};

// Scores one term with per-zone frequencies and lengths.
[[nodiscard]] float ScoreBm25fTerm(
    const std::uint32_t term_freq[8],
    const std::uint32_t doc_len[8],
    const float avg_len[8],
    float idf,
    const Bm25fParams& params);

// Checks 0 < k1, 0 <= b <= 1, weights >= 0, all finite.
[[nodiscard]] bool IsValidBm25fParams(const Bm25fParams& params);

}  // namespace leviathan::engine
