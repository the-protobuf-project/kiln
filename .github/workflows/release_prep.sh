#!/usr/bin/env bash
# Run by bazel-contrib's release_ruleset workflow (release.yaml, release-abi)
# at the release tag, from the repository root, after the Bazel tests pass.
#
# Writes the source archive of the Bazel module tpp_kiln.abi,
# kiln-abi-<version>.tar.gz, which that workflow attests
# (kiln-abi-<version>.tar.gz.intoto.jsonl) and attaches to the release, and
# prints the release notes on stdout.
#
# Usage: .github/workflows/release_prep.sh v0.2.0

set -euo pipefail

TAG="$1"
VERSION="${TAG#v}"
REPO="${GITHUB_REPOSITORY:-the-protobuf-project/kiln}"
PREFIX="kiln-abi-$VERSION"
ARCHIVE="$PREFIX.tar.gz"

# scripts/set-version.sh stamps the version before tagging; the BCR rejects
# an archive whose MODULE.bazel names another version.
scripts/set-version.sh --check "$VERSION" >&2

# abi/ as it is at the tag, and nothing else: the Apache-2.0 part of the
# repository. git archive leaves out what is not committed.
git archive --format=tar --prefix="$PREFIX/" "HEAD:abi" | gzip -n > "$ARCHIVE"
sha256sum "$ARCHIVE" > "$ARCHIVE.sha256"

integrity="sha256-$(openssl dgst -sha256 -binary "$ARCHIVE" | openssl base64 -A)"
url="https://github.com/$REPO/releases/download/$TAG"

cat <<EOF
## Install kiln $VERSION

| | |
| - | - |
| Homebrew | \`brew install --cask the-protobuf-project/tap/kiln\` |
| Binaries | the \`kiln-$TAG-<os>-<arch>\` archives below, with \`SHA256SUMS\` |
| Bazel | \`bazel build //cmd/kiln\` in a checkout of $TAG |

## The plugin contract

Go: \`go get github.com/$REPO/abi/go@$TAG\`

Rust: \`cargo add kiln-abi@$VERSION\` (the crate kiln-abi on crates.io, once published)

Bazel: \`tpp_kiln.abi\` on the Bazel Central Registry.

\`\`\`starlark
bazel_dep(name = "tpp_kiln.abi", version = "$VERSION")
\`\`\`

Until the BCR entry is merged, pin the release archive:

\`\`\`starlark
archive_override(
    module_name = "tpp_kiln.abi",
    urls = ["$url/$ARCHIVE"],
    strip_prefix = "$PREFIX",
    integrity = "$integrity",
)
\`\`\`

The archive carries SLSA build provenance (\`$ARCHIVE.intoto.jsonl\`):

\`\`\`sh
gh attestation verify $ARCHIVE --repo $REPO --signer-repo bazel-contrib/.github
\`\`\`
EOF
