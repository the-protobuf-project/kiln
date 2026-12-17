# upb, Google's C runtime for protobuf, which the library reads and writes
# messages with. The code in gen/ was generated for the upb of protobuf 37.0,
# so the runtime must be that version.
#
# KILN_ABI_UPB says where upb comes from:
#   AUTO    an installed protobuf 37.0 with libupb (find_package(protobuf
#           CONFIG)), or else FETCH; the default
#   SYSTEM  an installed protobuf 37.0, or fail
#   FETCH   protobuf's source release, of which only upb is built and put
#           into the kiln libraries, so they need nothing else
#
# With FETCH, set FETCHCONTENT_SOURCE_DIR_KILN_ABI_PROTOBUF to a protobuf
# 37.0 source directory to build without the network.
set(KILN_ABI_PROTOBUF_VERSION 37.0)
set(KILN_ABI_PROTOBUF_URL
  "https://github.com/protocolbuffers/protobuf/releases/download/v37.0/protobuf-37.0.tar.gz")
set(KILN_ABI_PROTOBUF_SHA256 d754516f16e6b7ebe8a7bb7584e58660732cfff9e26a06d559153d72ed52467d)

set(KILN_ABI_UPB AUTO CACHE STRING "Where upb comes from: AUTO, SYSTEM or FETCH")
set_property(CACHE KILN_ABI_UPB PROPERTY STRINGS AUTO SYSTEM FETCH)

set(KILN_ABI_UPB_FROM "")
set(KILN_ABI_UPB_OBJECTS "")
if(NOT KILN_ABI_UPB STREQUAL "FETCH")
  find_package(protobuf CONFIG QUIET)
  if(TARGET protobuf::libupb AND protobuf_VERSION VERSION_EQUAL "${KILN_ABI_PROTOBUF_VERSION}.0")
    add_library(kiln_abi_upb INTERFACE)
    target_link_libraries(kiln_abi_upb INTERFACE protobuf::libupb)
    # upb's inline functions differ with NDEBUG, and an installed libupb is
    # built with it, so code that includes upb's headers must be too.
    target_compile_definitions(kiln_abi_upb INTERFACE NDEBUG)
    set(KILN_ABI_UPB_FROM SYSTEM)
  elseif(KILN_ABI_UPB STREQUAL "SYSTEM")
    message(FATAL_ERROR "KILN_ABI_UPB=SYSTEM needs protobuf ${KILN_ABI_PROTOBUF_VERSION} with libupb "
      "installed; found '${protobuf_VERSION}'. Use KILN_ABI_UPB=FETCH to build upb from source.")
  endif()
endif()

if(NOT KILN_ABI_UPB_FROM)
  include(FetchContent)
  # SOURCE_SUBDIR names a directory with no CMakeLists.txt, so that the
  # source is only downloaded: protobuf's own build would build C++ too.
  FetchContent_Declare(kiln_abi_protobuf
    URL "${KILN_ABI_PROTOBUF_URL}"
    URL_HASH SHA256=${KILN_ABI_PROTOBUF_SHA256}
    SOURCE_SUBDIR upb/cmake
    DOWNLOAD_EXTRACT_TIMESTAMP TRUE)
  FetchContent_MakeAvailable(kiln_abi_protobuf)
  set(protobuf_SOURCE_DIR "${kiln_abi_protobuf_SOURCE_DIR}")
  # libupb_srcs: the sources of upb, as protobuf's own CMake build lists them.
  include("${protobuf_SOURCE_DIR}/src/file_lists.cmake")
  set(boot "${protobuf_SOURCE_DIR}/upb/reflection/cmake")
  add_library(kiln_abi_upb_objects OBJECT
    ${libupb_srcs}
    "${boot}/google/protobuf/descriptor.upb_minitable.c"
    "${boot}/google/protobuf/json_enumvalue_options.upb_minitable.c"
    "${protobuf_SOURCE_DIR}/third_party/utf8_range/utf8_range.c")
  target_include_directories(kiln_abi_upb_objects SYSTEM PUBLIC
    "${protobuf_SOURCE_DIR}" "${boot}" "${protobuf_SOURCE_DIR}/third_party/utf8_range")
  set_target_properties(kiln_abi_upb_objects PROPERTIES
    POSITION_INDEPENDENT_CODE ON
    C_VISIBILITY_PRESET hidden
    C_EXTENSIONS ON)
  if(MSVC)
    target_compile_options(kiln_abi_upb_objects PRIVATE /Zc:preprocessor)
  else()
    target_compile_options(kiln_abi_upb_objects PRIVATE -w)
  endif()
  add_library(kiln_abi_upb INTERFACE)
  target_include_directories(kiln_abi_upb SYSTEM INTERFACE
    "${protobuf_SOURCE_DIR}" "${boot}" "${protobuf_SOURCE_DIR}/third_party/utf8_range")
  set(KILN_ABI_UPB_OBJECTS $<TARGET_OBJECTS:kiln_abi_upb_objects>)
  set(KILN_ABI_UPB_FROM FETCH)
endif()
message(STATUS "kiln_abi: upb from ${KILN_ABI_UPB_FROM}")
