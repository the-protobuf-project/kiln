#!/usr/bin/env bash
# Stamps a release version into the Bazel modules, the kiln-abi crate and the
# Claude Code plugin, before the release is tagged. The Bazel Central Registry
# takes the version from abi/MODULE.bazel at the tag, crates.io from
# abi/rust/Cargo.toml, and Claude Code from claude/.claude-plugin/plugin.json,
# so they must name the version being released.
#
#   scripts/set-version.sh 0.2.0           stamp it
#   scripts/set-version.sh --check v0.2.0  fail unless it is stamped
#
# A release is then:
#
#   scripts/set-version.sh 0.2.0
#   git commit -am "release: v0.2.0"
#   git tag v0.2.0 && git push origin HEAD v0.2.0

set -euo pipefail
cd "$(dirname "$0")/.."

check=false
if [[ "${1:-}" == "--check" ]]; then
  check=true
  shift
fi
version="${1:-}"
version="${version#v}"
if [[ ! "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
  echo "usage: scripts/set-version.sh [--check] X.Y.Z[-prerelease]   (got '${1:-}')" >&2
  exit 2
fi

# Each line that holds the version: a file, and a Perl pattern whose first
# group is the text before the version. Only the first match in the file
# counts. A pattern may span lines, as in Cargo.lock, which "cargo publish
# --locked" needs to be current.
lines=(
  'MODULE.bazel'        '^(    version = )"[^"]*"'
  'MODULE.bazel'        '^(bazel_dep\(name = "tpp_kiln\.abi", version = )"[^"]*"'
  'abi/MODULE.bazel'    '^(    version = )"[^"]*"'
  'abi/rust/Cargo.toml' '^(version = )"[^"]*"'
  'abi/rust/Cargo.lock' '^(name = "kiln-abi"\nversion = )"[^"]*"'
  'claude/.claude-plugin/plugin.json' '^(  "version": )"[^"]*"'
)

status=0
for ((i = 0; i < ${#lines[@]}; i += 2)); do
  file="${lines[i]}" pattern="${lines[i+1]}"
  if ! perl -0ne "exit !/$pattern/m" "$file"; then
    echo "$file: no line matches $pattern" >&2
    exit 1
  fi
  if $check; then
    if ! perl -0ne "/$pattern/m; exit \$& !~ /\"\Q$version\E\"\\z/" "$file"; then
      echo "$file does not name version $version" >&2
      status=1
    fi
  else
    perl -0pi -e "s/$pattern/\${1}\"$version\"/m" "$file"
  fi
done
if ! $check; then
  echo "set the Bazel modules, the kiln-abi crate and the Claude Code plugin to $version"
fi
exit $status
