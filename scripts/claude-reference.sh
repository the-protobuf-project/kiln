#!/usr/bin/env bash
# Rewrites the generated parts of the reference of the kiln plugin for Claude
# Code, which lives in the-protobuf-project/claude-plugins under plugins/kiln:
# today the list of lint rules, skills/kiln/references/lint-rules.md, from
# this kiln's rules. Run it after updating Google's API linter or adding a
# rule. The CI of that repository runs it with this kiln and fails when the
# file changes.
#
#   scripts/claude-reference.sh PLUGIN_DIR

set -euo pipefail
if [[ $# -ne 1 ]]; then
  echo "usage: scripts/claude-reference.sh PLUGIN_DIR   (plugins/kiln of claude-plugins)" >&2
  exit 2
fi
plugin=$(cd "$1" && pwd)
cd "$(dirname "$0")/.."
KILN_CLAUDE_PLUGIN="$plugin" go test ./cmd/kiln -run '^TestClaudeLintRules$' -count=1 -update
