#include "bm25f.h"

#include <cmath>

namespace leviathan::engine {

namespace {

[[nodiscard]] bool IsFiniteFloat(float value) {
  return std::isfinite(value) != 0;
}

}  // namespace

[[nodiscard]] bool IsValidBm25fParams(const Bm25fParams& params) {
  if (!IsFiniteFloat(params.k1) || params.k1 <= 0.0F) {
    return false;
  }
  for (std::size_t z = 0U; z < kBm25Zones; ++z) {
    float b = params.zone_b[z];
    float w = params.zone_weight[z];
    if (!IsFiniteFloat(b) || b < 0.0F || b > 1.0F) {
      return false;
    }
    if (!IsFiniteFloat(w) || w < 0.0F) {
      return false;
    }
  }
  return true;
}

[[nodiscard]] float ScoreBm25fTerm(
    const std::uint32_t term_freq[8],
    const std::uint32_t doc_len[8],
    const float avg_len[8],
    float idf,
    const Bm25fParams& params) {
  if (term_freq == nullptr) {
    return 0.0F;
  }
  if (doc_len == nullptr) {
    return 0.0F;
  }
  if (avg_len == nullptr) {
    return 0.0F;
  }
  if (!IsFiniteFloat(idf) || idf < 0.0F) {
    return 0.0F;
  }
  if (!IsValidBm25fParams(params)) {
    return 0.0F;
  }
  float weighted_tf = 0.0F;
  for (std::size_t z = 0U; z < kBm25Zones; ++z) {
    std::uint32_t tf = term_freq[z];
    if (tf == 0U) {
      continue;
    }
    if (tf > kMaxDocTerms) {
      return 0.0F;
    }
    std::uint32_t len = doc_len[z];
    float avg = avg_len[z];
    if (!IsFiniteFloat(avg) || avg <= 0.0F) {
      return 0.0F;
    }
    float tf_f = static_cast<float>(tf);
    float len_f = static_cast<float>(len);
    float b = params.zone_b[z];
    float norm = 1.0F - b + b * (len_f / avg);
    if (norm <= 0.0F || !IsFiniteFloat(norm)) {
      return 0.0F;
    }
    float denom = tf_f + params.k1 * norm;
    if (denom <= 0.0F || !IsFiniteFloat(denom)) {
      return 0.0F;
    }
    float sat = (tf_f * (params.k1 + 1.0F)) / denom;
    weighted_tf += sat * params.zone_weight[z];
  }
  if (!IsFiniteFloat(weighted_tf)) {
    return 0.0F;
  }
  return idf * weighted_tf;
}

}  // namespace leviathan::engine
