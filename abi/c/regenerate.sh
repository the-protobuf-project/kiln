#!/usr/bin/env bash
# Copies the upb code of the contract, which Bazel's upb rules generate, into
# gen/, for builds without Bazel (CMake). CI runs it with --check, which fails
# when gen/ is not what the rules generate.
#
#   abi/c/regenerate.sh           copy
#   abi/c/regenerate.sh --check   fail unless gen/ is current
#
# The code is for the upb of protobuf 37.0, the version in abi/MODULE.bazel and
# CMakeLists.txt; change all three together.

set -euo pipefail
cd "$(dirname "$0")/.."

check=false
if [[ "${1:-}" == "--check" ]]; then
  check=true
fi

# --remote_download_all: with a disk or remote cache, Bazel otherwise leaves
# the .upb_minitable files, which are not top-level outputs, in the cache.
bazel build --remote_download_all //c:plugin_upb //c:compiler_plugin_upb >&2
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT

# Each generated .upb.h sits beside its .upb_minitable.h and .c. The C API's
# .upb.c is empty and is left out.
for target in //c:plugin_upb //c:compiler_plugin_upb; do
  for header in $(bazel cquery --output=files "$target" 2>/dev/null | grep '\.upb\.h$'); do
    rel=${header#*/_virtual_imports/*/}
    mkdir -p "$out/$(dirname "$rel")"
    for ext in upb.h upb_minitable.h upb_minitable.c; do
      cp "${header%.upb.h}.$ext" "$out/${rel%.upb.h}.$ext"
      chmod 644 "$out/${rel%.upb.h}.$ext"
    done
  done
done

if $check; then
  if ! diff -r "$out" c/gen; then
    echo "abi/c/gen is not current: run abi/c/regenerate.sh" >&2
    exit 1
  fi
  echo "abi/c/gen is current"
else
  rm -rf c/gen
  cp -R "$out" c/gen
  echo "wrote abi/c/gen"
fi
