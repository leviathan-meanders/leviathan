#include "tfidf.h"

#include <cmath>

namespace leviathan::engine {

namespace {

[[nodiscard]] bool IsFiniteFloat(float value) {
  return std::isfinite(value) != 0;
}

}  // namespace

[[nodiscard]] float CtfIdf(
    std::uint32_t term_in_class,
    std::uint32_t words_in_class,
    std::uint32_t term_across_classes,
    float avg_words_per_class) {
  if (term_in_class == 0U) {
    return 0.0F;
  }
  if (term_in_class > kMaxTermFreq) {
    return 0.0F;
  }
  if (words_in_class == 0U || words_in_class > kMaxClassWords) {
    return 0.0F;
  }
  if (term_in_class > words_in_class) {
    return 0.0F;
  }
  if (term_across_classes == 0U) {
    return 0.0F;
  }
  if (!IsFiniteFloat(avg_words_per_class) || avg_words_per_class <= 0.0F) {
    return 0.0F;
  }
  float term_f = static_cast<float>(term_in_class);
  float words_f = static_cast<float>(words_in_class);
  float across_f = static_cast<float>(term_across_classes);
  float ratio = term_f / words_f;
  float reweight = 1.0F + (avg_words_per_class / across_f);
  if (!IsFiniteFloat(ratio) || !IsFiniteFloat(reweight)) {
    return 0.0F;
  }
  if (reweight <= 0.0F) {
    return 0.0F;
  }
  float idf = std::log(reweight);
  if (!IsFiniteFloat(idf)) {
    return 0.0F;
  }
  float score = ratio * idf;
  if (!IsFiniteFloat(score)) {
    return 0.0F;
  }
  return score;
}

}  // namespace leviathan::engine
