#include "pagerank.h"

#include <cmath>

namespace leviathan::engine {

namespace {

[[nodiscard]] bool IsFiniteDouble(double value) {
  return std::isfinite(value) != 0;
}

[[nodiscard]] bool InitUniformRanks(
    const double* teleport,
    double* rank_out,
    std::size_t vertex_count) {
  double uniform = 1.0 / static_cast<double>(vertex_count);
  for (std::size_t v = 0U; v < vertex_count; ++v) {
    if (!IsFiniteDouble(teleport[v]) || teleport[v] < 0.0) {
      return false;
    }
    rank_out[v] = uniform;
  }
  return true;
}

[[nodiscard]] bool HasValidCsrShape(
    const std::uint32_t* row_ptr,
    const std::uint32_t* col_idx,
    const double* teleport,
    const double* rank_out,
    std::size_t vertex_count,
    std::size_t v_plus_one,
    std::size_t edge_count,
    const PagerankParams& params) {
  if (row_ptr == nullptr || col_idx == nullptr) {
    return false;
  }
  if (teleport == nullptr || rank_out == nullptr) {
    return false;
  }
  if (vertex_count == 0U || vertex_count > kMaxVertices) {
    return false;
  }
  if (v_plus_one != vertex_count + 1U) {
    return false;
  }
  if (edge_count > kMaxEdges) {
    return false;
  }
  return IsValidPagerankParams(params);
}

}  // namespace

[[nodiscard]] bool IsValidPagerankParams(const PagerankParams& params) {
  if (!IsFiniteDouble(params.damping)) {
    return false;
  }
  if (params.damping < 0.50 || params.damping > 0.98) {
    return false;
  }
  if (!IsFiniteDouble(params.epsilon) || params.epsilon <= 0.0) {
    return false;
  }
  if (params.max_iters == 0U || params.max_iters > kMaxPagerankIters) {
    return false;
  }
  return true;
}

[[nodiscard]] std::uint32_t PagerankPowerIteration(
    const std::uint32_t* row_ptr,
    std::size_t v_plus_one,
    const std::uint32_t* col_idx,
    std::size_t edge_count,
    const double* teleport,
    double* rank_out,
    std::size_t vertex_count,
    const PagerankParams& params) {
  if (!HasValidCsrShape(
          row_ptr, col_idx, teleport, rank_out,
          vertex_count, v_plus_one, edge_count, params)) {
    return 0U;
  }
  if (!InitUniformRanks(teleport, rank_out, vertex_count)) {
    return 0U;
  }
  for (std::uint32_t iter = 0U; iter < params.max_iters; ++iter) {
    double delta = 0.0;
    for (std::size_t v = 0U; v < vertex_count; ++v) {
      std::uint32_t begin = row_ptr[v];
      std::uint32_t end = row_ptr[v + 1U];
      if (end < begin || end > edge_count) {
        return 0U;
      }
      std::uint32_t out_degree = end - begin;
      if (out_degree == 0U) {
        continue;
      }
      double share = rank_out[v] / static_cast<double>(out_degree);
      for (std::uint32_t e = begin; e < end; ++e) {
        std::uint32_t dst = col_idx[e];
        if (dst >= vertex_count) {
          return 0U;
        }
        rank_out[dst] += params.damping * share;
      }
      delta += share;
      if (!IsFiniteDouble(delta)) {
        return 0U;
      }
    }
    if (delta < params.epsilon) {
      return iter + 1U;
    }
  }
  return params.max_iters;
}

}  // namespace leviathan::engine
