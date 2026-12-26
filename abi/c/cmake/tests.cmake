# The tests, the example plugins, and the fuzz target.
enable_language(CXX)
enable_testing()
set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

# The upb headers, to make requests in tests; the code is in kiln_abi.
add_library(kiln_abi_test_upb INTERFACE)
target_include_directories(kiln_abi_test_upb INTERFACE ${CMAKE_CURRENT_SOURCE_DIR}/gen)
target_link_libraries(kiln_abi_test_upb INTERFACE kiln_abi_upb)

add_library(kiln_abi_examples STATIC examples/json/json.c examples/echo/quote.c)

add_executable(kiln_abi_test
  tests/main.c tests/request.c tests/misc_test.c tests/request_test.c tests/context_test.c
  tests/kiln_test.c tests/response_test.c tests/header_test.c tests/naming_test.c tests/cache_test.c
  tests/parts_test.c tests/route_test.c tests/route_order_test.c tests/gonames_test.c tests/version_test.c)
target_link_libraries(kiln_abi_test PRIVATE kiln_abi kiln_abi_test_upb kiln_abi_examples)
add_test(NAME kiln_abi_test COMMAND kiln_abi_test ${CMAKE_CURRENT_SOURCE_DIR}/../testdata)

# The same against the shared library, which must export what the tests use.
add_executable(kiln_abi_test_shared tests/cxx_test.cc)
target_link_libraries(kiln_abi_test_shared PRIVATE kiln_abi_shared)
add_test(NAME kiln_abi_test_shared COMMAND kiln_abi_test_shared)

add_executable(kiln_abi_fuzz_smoke tests/fuzz_main.c tests/fuzz_request.c tests/request.c)
target_link_libraries(kiln_abi_fuzz_smoke PRIVATE kiln_abi kiln_abi_test_upb)
add_test(NAME kiln_abi_fuzz_smoke COMMAND kiln_abi_fuzz_smoke)

if(NOT WIN32)
  # The shared library exports the kiln_ functions and nothing else.
  add_test(NAME kiln_abi_exports
    COMMAND ${CMAKE_COMMAND} -DLIB=$<TARGET_FILE:kiln_abi_shared> -P ${CMAKE_CURRENT_SOURCE_DIR}/cmake/exports.cmake)
endif()

add_executable(protoc-gen-echo examples/echo/echo.c)
target_link_libraries(protoc-gen-echo PRIVATE kiln_abi kiln_abi_examples)
add_executable(protoc-gen-echo-cc examples/echo_cc/echo.cc)
target_link_libraries(protoc-gen-echo-cc PRIVATE kiln_abi kiln_abi_examples)

add_executable(plugin_run tests/plugin_run.c)
target_link_libraries(plugin_run PRIVATE kiln_abi kiln_abi_test_upb)
foreach(echo protoc-gen-echo protoc-gen-echo-cc)
  add_test(NAME ${echo} COMMAND plugin_run $<TARGET_FILE:${echo}>
    ${CMAKE_CURRENT_SOURCE_DIR}/tests/testdata/echo.request.binpb ${CMAKE_CURRENT_SOURCE_DIR}/tests/testdata/echo.txt)
endforeach()

if(KILN_ABI_FUZZ)
  add_executable(fuzz_request tests/fuzz_request.c)
  target_compile_options(fuzz_request PRIVATE -fsanitize=fuzzer)
  target_link_options(fuzz_request PRIVATE -fsanitize=fuzzer)
  target_link_libraries(fuzz_request PRIVATE kiln_abi)
endif()
