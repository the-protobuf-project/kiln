#!/usr/bin/env bash
# Rewrites the generated parts of the reference of the Claude Code plugin in
# claude/: today the list of lint rules,
# claude/skills/kiln/references/lint-rules.md, from this kiln's rules. Run it
# after updating Google's API linter or adding a rule. CI runs it and fails
# when the file changes; the test TestClaudeLintRules fails as well.
#
#   scripts/claude-reference.sh

set -euo pipefail
cd "$(dirname "$0")/.."
go test ./cmd/kiln -run '^TestClaudeLintRules$' -count=1 -update
