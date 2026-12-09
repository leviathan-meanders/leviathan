cmake_minimum_required(VERSION 3.28)
project(leviathan_engine VERSION 0.1.0 LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 23)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)

add_library(leviathan_engine STATIC
  src/version.cpp
  src/simhash.cpp
  src/bm25f.cpp
  src/pagerank.cpp
  src/cosine.cpp
  src/colbert.cpp
  src/tfidf.cpp
)

target_include_directories(leviathan_engine PUBLIC src)

target_compile_options(leviathan_engine PRIVATE
  -fno-exceptions
  -fno-rtti
  -Wall
  -Wextra
  -Wconversion
  -Wsign-conversion
  -Wshadow
  -Werror
)

set_target_properties(leviathan_engine PROPERTIES
  OUTPUT_NAME leviathan_engine
)
