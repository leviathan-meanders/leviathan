#pragma once

#include <cstdint>

namespace leviathan::engine {

// Class-based TF-IDF ceilings keep scoring decidable.
inline constexpr std::uint32_t kMaxClassWords = 100000000U;
inline constexpr std::uint32_t kMaxTermFreq = 100000000U;

// c-TF-IDF with log(1 + A / f_t) class reweighting.
[[nodiscard]] float CtfIdf(
    std::uint32_t term_in_class,
    std::uint32_t words_in_class,
    std::uint32_t term_across_classes,
    float avg_words_per_class);

}  // namespace leviathan::engine
