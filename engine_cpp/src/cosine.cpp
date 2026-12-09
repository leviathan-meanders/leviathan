#include "cosine.h"

#include <cmath>

namespace leviathan::engine {

namespace {

[[nodiscard]] bool IsFiniteFloat(float value) {
  return std::isfinite(value) != 0;
}

}  // namespace

[[nodiscard]] bool NormalizeL2(float* vec, std::size_t dim) {
  if (vec == nullptr) {
    return false;
  }
  if (dim < kMinVectorDims || dim > kMaxVectorDims) {
    return false;
  }
  double sum = 0.0;
  for (std::size_t i = 0U; i < dim; ++i) {
    float v = vec[i];
    if (!IsFiniteFloat(v)) {
      return false;
    }
    sum += static_cast<double>(v) * static_cast<double>(v);
  }
  if (!(sum > 0.0) || !std::isfinite(sum)) {
    return false;
  }
  double norm = std::sqrt(sum);
  if (!(norm > 0.0) || !std::isfinite(norm)) {
    return false;
  }
  for (std::size_t i = 0U; i < dim; ++i) {
    double scaled = static_cast<double>(vec[i]) / norm;
    if (!std::isfinite(scaled)) {
      return false;
    }
    vec[i] = static_cast<float>(scaled);
  }
  return true;
}

[[nodiscard]] float CosineSim(
    const float* left,
    const float* right,
    std::size_t dim) {
  if (left == nullptr || right == nullptr) {
    return 0.0F;
  }
  if (dim < kMinVectorDims || dim > kMaxVectorDims) {
    return 0.0F;
  }
  double dot = 0.0;
  for (std::size_t i = 0U; i < dim; ++i) {
    float a = left[i];
    float b = right[i];
    if (!IsFiniteFloat(a) || !IsFiniteFloat(b)) {
      return 0.0F;
    }
    dot += static_cast<double>(a) * static_cast<double>(b);
  }
  if (!std::isfinite(dot)) {
    return 0.0F;
  }
  return static_cast<float>(dot);
}

}  // namespace leviathan::engine
