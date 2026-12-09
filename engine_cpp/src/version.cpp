#include "version.h"

namespace leviathan::engine {

[[nodiscard]] ApiVersion GetApiVersion() {
  ApiVersion out{};
  out.major = 0U;
  out.minor = 1U;
  out.patch = 0U;
  return out;
}

[[nodiscard]] bool IsSameVersion(
    ApiVersion left,
    ApiVersion right) {
  bool same = true;
  if (left.major != right.major) {
    same = false;
  }
  if (left.minor != right.minor) {
    same = false;
  }
  if (left.patch != right.patch) {
    same = false;
  }
  return same;
}

}  // namespace leviathan::engine
