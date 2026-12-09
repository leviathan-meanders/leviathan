#include "simhash.h"

namespace leviathan::engine {

[[nodiscard]] std::uint64_t Fnv1a64(
    const char* data,
    std::size_t len) {
  if (data == nullptr) {
    return 0U;
  }
  if (len == 0U || len > kMaxInputBytes) {
    return 0U;
  }
  std::uint64_t hash = kFnvOffset64;
  for (std::size_t i = 0U; i < len; ++i) {
    std::uint64_t byte =
        static_cast<std::uint64_t>(data[i]);
    hash ^= byte & 0xFFU;
    hash *= kFnvPrime64;
  }
  return hash;
}

[[nodiscard]] std::uint64_t SimHash64(
    const std::uint64_t* hashes,
    std::size_t count) {
  if (hashes == nullptr) {
    return 0U;
  }
  if (count == 0U || count > kMaxTokens) {
    return 0U;
  }
  int votes[kHashBits] = {};
  for (std::size_t n = 0U; n < count; ++n) {
    std::uint64_t h = hashes[n];
    for (std::size_t b = 0U; b < kHashBits; ++b) {
      std::uint64_t bit = (h >> b) & 1U;
      if (bit == 1U) {
        votes[b] += 1;
      } else {
        votes[b] -= 1;
      }
    }
  }
  std::uint64_t out = 0U;
  for (std::size_t b = 0U; b < kHashBits; ++b) {
    if (votes[b] > 0) {
      out |= (1ULL << b);
    }
  }
  return out;
}

[[nodiscard]] int HammingDistance(
    std::uint64_t left,
    std::uint64_t right) {
  std::uint64_t diff = left ^ right;
  int total = 0;
  for (std::size_t b = 0U; b < kHashBits; ++b) {
    std::uint64_t bit = (diff >> b) & 1U;
    if (bit == 1U) {
      total += 1;
    }
  }
  return total;
}

}  // namespace leviathan::engine
