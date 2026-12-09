#pragma once

#include <cstddef>
#include <cstdint>

namespace leviathan::engine {

// CSR graph ceilings keep SpMV bounded and decidable.
inline constexpr std::size_t kMaxVertices = 4194304U;
inline constexpr std::size_t kMaxEdges = 8388608U;
inline constexpr std::uint32_t kMaxPagerankIters = 50U;

// Damped PageRank parameters with L1 epsilon stop rule.
struct PagerankParams {
  double damping;
  double epsilon;
  std::uint32_t max_iters;
};

// One damped power iteration sweep over CSR adjacency.
// Returns iterations run, 0 on bad input.
[[nodiscard]] std::uint32_t PagerankPowerIteration(
    const std::uint32_t* row_ptr,
    std::size_t v_plus_one,
    const std::uint32_t* col_idx,
    std::size_t edge_count,
    const double* teleport,
    double* rank_out,
    std::size_t vertex_count,
    const PagerankParams& params);

// True when damping in [0.50, 0.98] and iters in [1, 50].
[[nodiscard]] bool IsValidPagerankParams(const PagerankParams& params);

}  // namespace leviathan::engine
