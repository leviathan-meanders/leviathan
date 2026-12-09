#include "colbert.h"

#include <cmath>

namespace leviathan::engine {

namespace {

[[nodiscard]] bool IsFiniteFloat(float value) {
  return std::isfinite(value) != 0;
}

[[nodiscard]] float DotProduct(
    const float* left,
    const float* right,
    std::size_t dim) {
  double total = 0.0;
  for (std::size_t d = 0U; d < dim; ++d) {
    float a = left[d];
    float b = right[d];
    if (!IsFiniteFloat(a) || !IsFiniteFloat(b)) {
      return 0.0F;
    }
    total += static_cast<double>(a) * static_cast<double>(b);
  }
  if (!std::isfinite(total)) {
    return 0.0F;
  }
  return static_cast<float>(total);
}

}  // namespace

[[nodiscard]] float ColbertMaxSim(
    const float* query,
    std::size_t query_tokens,
    const float* doc,
    std::size_t doc_tokens,
    std::size_t dim) {
  if (query == nullptr || doc == nullptr) {
    return 0.0F;
  }
  if (query_tokens == 0U || query_tokens > kMaxQueryTokens) {
    return 0.0F;
  }
  if (doc_tokens == 0U || doc_tokens > kMaxDocTokens) {
    return 0.0F;
  }
  if (dim < kMinColbertDims || dim > kMaxColbertDims) {
    return 0.0F;
  }
  float total = 0.0F;
  for (std::size_t q = 0U; q < query_tokens; ++q) {
    const float* qvec = query + q * dim;
    float best = 0.0F;
    bool first = true;
    for (std::size_t d = 0U; d < doc_tokens; ++d) {
      const float* dvec = doc + d * dim;
      float score = DotProduct(qvec, dvec, dim);
      if (!IsFiniteFloat(score)) {
        return 0.0F;
      }
      if (first || score > best) {
        best = score;
        first = false;
      }
    }
    total += best;
    if (!IsFiniteFloat(total)) {
      return 0.0F;
    }
  }
  return total;
}

}  // namespace leviathan::engine
