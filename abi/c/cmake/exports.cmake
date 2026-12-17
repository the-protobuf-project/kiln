# Fails unless the shared library LIB exports only symbols that start with
# kiln_. Run with cmake -DLIB=... -P exports.cmake.
#
# GCC on macOS links its own runtime helpers into every shared library and
# exports them whatever the export list says (__emutls_* for thread-local
# storage, __gcc_nested_func_ptr_*). They belong to the compiler, not to the
# ABI, so they are allowed; anything else fails.
find_program(NM nm REQUIRED)
if(APPLE)
  execute_process(COMMAND ${NM} -gU ${LIB} OUTPUT_VARIABLE out COMMAND_ERROR_IS_FATAL ANY)
else()
  execute_process(COMMAND ${NM} -D --defined-only ${LIB} OUTPUT_VARIABLE out COMMAND_ERROR_IS_FATAL ANY)
endif()
string(REPLACE "\n" ";" lines "${out}")
set(count 0)
foreach(line IN LISTS lines)
  if(line MATCHES "^[0-9a-fA-F]+ ([A-Za-z]) _?([^ ]+)$")
    set(type "${CMAKE_MATCH_1}")
    set(name "${CMAKE_MATCH_2}")
    if(type MATCHES "^[TDBRS]$" AND NOT name MATCHES "^kiln_"
       AND NOT (APPLE AND name MATCHES "^__(emutls_|gcc_nested_func_ptr_)"))
      message(SEND_ERROR "${LIB} exports ${name}, which is not a kiln_ symbol")
    endif()
    if(name MATCHES "^kiln_")
      math(EXPR count "${count} + 1")
    endif()
  endif()
endforeach()
if(count LESS 50)
  message(FATAL_ERROR "${LIB} exports only ${count} kiln_ functions")
endif()
message(STATUS "${LIB} exports ${count} kiln_ functions and nothing else")
