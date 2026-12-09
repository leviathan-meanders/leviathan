#pragma once

#include <cstdint>

namespace leviathan::engine {

// Engine API version triplet for Stage 3 scaffolding.
struct ApiVersion {
  std::uint32_t major;
  std::uint32_t minor;
  std::uint32_t patch;
};

// Returns the compiled engine API version.
[[nodiscard]] ApiVersion GetApiVersion();

// Returns true when versions match exactly.
[[nodiscard]] bool IsSameVersion(
    ApiVersion left,
    ApiVersion right);

}  // namespace leviathan::engine
