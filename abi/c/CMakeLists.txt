# The C library of kiln's plugin contract, for builds without Bazel.
#
#   cmake -S abi/c -B build && cmake --build build && ctest --test-dir build
#
# It makes libkiln_abi.a and libkiln_abi.so (or .dylib, .dll), the header
# kiln/abi.h, and kiln_abi.pc for pkg-config. upb comes from an installed
# protobuf 37.0, or else from protobuf's source, fetched; see cmake/upb.cmake.
cmake_minimum_required(VERSION 3.20)

# The version is the ABI's, which kiln/abi.h defines.
foreach(part MAJOR MINOR PATCH)
  file(STRINGS "${CMAKE_CURRENT_SOURCE_DIR}/include/kiln/abi.h" line REGEX "^#define KILN_ABI_VERSION_${part} ")
  string(REGEX REPLACE "^#define KILN_ABI_VERSION_${part} +([0-9]+).*" "\\1" kiln_abi_${part} "${line}")
endforeach()
project(kiln_abi VERSION ${kiln_abi_MAJOR}.${kiln_abi_MINOR}.${kiln_abi_PATCH} LANGUAGES C)

include(GNUInstallDirs)

option(KILN_ABI_BUILD_TESTS "Build the tests and the example plugins" ${PROJECT_IS_TOP_LEVEL})
option(KILN_ABI_FUZZ "Build the libFuzzer target fuzz_request (clang)" OFF)

set(CMAKE_C_STANDARD 11)
set(CMAKE_C_STANDARD_REQUIRED ON)
set(CMAKE_C_EXTENSIONS OFF)

include(cmake/upb.cmake)

set(KILN_ABI_SOURCES
  src/accessors.c src/context.c src/header.c src/naming.c src/plugin.c src/request.c
  src/response.c src/spawn.c src/util.c src/words.c src/cache.c src/cacheentry.c src/parts.c src/pipe.c src/strip.c
  src/route.c src/route_parse.c src/route_match.c src/route_order.c
  src/gonames.c src/gonames_params.c src/gonames_walk.c src/gonames_strip.c src/gonames_enum.c src/gonames_text.c src/gonames_unicode.c src/wire.c
  src/version.c
  gen/google/protobuf/compiler/plugin.upb_minitable.c
  gen/kiln/plugin/v1/plugin.upb_minitable.c)

# The library is compiled once, as position-independent code, for the
# static and the shared library. Only the kiln_ functions are exported.
add_library(kiln_abi_objects OBJECT ${KILN_ABI_SOURCES})
target_include_directories(kiln_abi_objects
  PUBLIC $<BUILD_INTERFACE:${CMAKE_CURRENT_SOURCE_DIR}/include>
  PRIVATE ${CMAKE_CURRENT_SOURCE_DIR}/gen)
target_link_libraries(kiln_abi_objects PRIVATE kiln_abi_upb)
target_compile_definitions(kiln_abi_objects PRIVATE KILN_ABI_BUILDING_SHARED)
set_target_properties(kiln_abi_objects PROPERTIES POSITION_INDEPENDENT_CODE ON C_VISIBILITY_PRESET hidden)
if(NOT MSVC)
  target_compile_options(kiln_abi_objects PRIVATE -Wall -Wextra -Wno-unused-parameter)
endif()

add_library(kiln_abi STATIC $<TARGET_OBJECTS:kiln_abi_objects> ${KILN_ABI_UPB_OBJECTS})
add_library(kiln_abi_shared SHARED $<TARGET_OBJECTS:kiln_abi_objects> ${KILN_ABI_UPB_OBJECTS})
foreach(lib kiln_abi kiln_abi_shared)
  target_include_directories(${lib} PUBLIC
    $<BUILD_INTERFACE:${CMAKE_CURRENT_SOURCE_DIR}/include>
    $<INSTALL_INTERFACE:${CMAKE_INSTALL_INCLUDEDIR}>)
  if(KILN_ABI_UPB_FROM STREQUAL "SYSTEM")
    target_link_libraries(${lib} PUBLIC $<BUILD_INTERFACE:kiln_abi_upb>)
  endif()
endforeach()
# Only the kiln_ functions are exported, also on systems where a symbol that
# the linker makes (upb's __start_ and __stop_ sections) would be.
if(APPLE)
  target_link_options(kiln_abi_shared PRIVATE
    "LINKER:-exported_symbols_list,${CMAKE_CURRENT_SOURCE_DIR}/cmake/exports.txt")
elseif(UNIX)
  target_link_options(kiln_abi_shared PRIVATE "LINKER:--version-script=${CMAKE_CURRENT_SOURCE_DIR}/cmake/exports.map")
endif()
set_target_properties(kiln_abi_shared PROPERTIES
  OUTPUT_NAME kiln_abi
  VERSION ${PROJECT_VERSION}
  SOVERSION ${PROJECT_VERSION_MAJOR})
if(WIN32)
  # kiln_abi.lib is the static library; the DLL's import library is
  # kiln_abi_shared.lib.
  set_target_properties(kiln_abi_shared PROPERTIES ARCHIVE_OUTPUT_NAME kiln_abi_shared)
  target_compile_definitions(kiln_abi_shared INTERFACE KILN_ABI_SHARED)
endif()
add_library(kiln_abi::kiln_abi ALIAS kiln_abi)
add_library(kiln_abi::kiln_abi_shared ALIAS kiln_abi_shared)

# Install: the libraries, the header, a CMake package and a pkg-config file.
set(KILN_ABI_PC_REQUIRES "")
if(KILN_ABI_UPB_FROM STREQUAL "SYSTEM")
  set(KILN_ABI_PC_REQUIRES "Requires.private: upb")
endif()
configure_file(kiln_abi.pc.in kiln_abi.pc @ONLY)
install(TARGETS kiln_abi kiln_abi_shared EXPORT kiln_abi-targets
  ARCHIVE DESTINATION ${CMAKE_INSTALL_LIBDIR}
  LIBRARY DESTINATION ${CMAKE_INSTALL_LIBDIR}
  RUNTIME DESTINATION ${CMAKE_INSTALL_BINDIR})
install(FILES include/kiln/abi.h DESTINATION ${CMAKE_INSTALL_INCLUDEDIR}/kiln)
install(FILES ${CMAKE_CURRENT_BINARY_DIR}/kiln_abi.pc DESTINATION ${CMAKE_INSTALL_LIBDIR}/pkgconfig)
if(NOT KILN_ABI_UPB_FROM STREQUAL "SYSTEM")
  install(EXPORT kiln_abi-targets NAMESPACE kiln_abi:: FILE kiln_abiConfig.cmake
    DESTINATION ${CMAKE_INSTALL_LIBDIR}/cmake/kiln_abi)
endif()

if(KILN_ABI_BUILD_TESTS)
  include(cmake/tests.cmake)
endif()
