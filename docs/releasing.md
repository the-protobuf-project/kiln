# Releasing kiln

Stamp the version into the Bazel modules, commit, then push a tag `vX.Y.Z` on
`main`:

```console
$ scripts/set-version.sh 0.1.0
$ git commit -am "release: v0.1.0"
$ git tag v0.1.0 && git push origin HEAD v0.1.0
```

The Bazel Central Registry takes the version from `abi/MODULE.bazel` at the
tag, so it must be stamped before tagging. The release workflow checks it and
stops when it is not.

The workflow `.github/workflows/release.yaml` then:

1. runs the tests again on the tag, so a broken tag is never published;
2. tags `abi/go/vX.Y.Z` on the same commit, which plugins need to require the
   helpers at this version;
3. runs the Bazel tests of `abi/` and `abi/e2e`, writes the source archive
   of the Bazel module `tpp_kiln.abi`, `kiln-abi-X.Y.Z.tar.gz`, with
   `.github/workflows/release_prep.sh`, attests it (SLSA provenance), and
   creates the GitHub release as a draft with the archive and the notes;
4. builds kiln for Linux and macOS (amd64 and arm64) and Windows (amd64) with
   GoReleaser (`.goreleaser.yaml`), adds the binaries and `SHA256SUMS` to the
   draft, and writes the cask `Casks/kiln.rb` in
   the-protobuf-project/homebrew-tap, so
   `brew install --cask the-protobuf-project/tap/kiln` installs it;
5. opens a pull request that adds `tpp_kiln.abi` at this version to the Bazel
   Central Registry, from the fork the-protobuf-project/bazel-central-registry
   (`.bcr/` holds the templates); skipped when `BCR_PUBLISH_TOKEN` is not
   set;
6. publishes the draft.

A tag with a hyphen, such as `v0.2.0-rc.1`, is a pre-release: it is published
on GitHub and to the registry, but the cask keeps the last full release.

The cask is written in step 4, while the release is still a draft, and its
downloads work once step 6 has published it. If step 5 fails, step 6 does not
run: publish the draft by hand with
`gh release edit vX.Y.Z --draft=false`.

## Secrets

The workflow needs these secrets in this repository:

- `HOMEBREW_TAP_GITHUB_TOKEN`: a token that may push to
  the-protobuf-project/homebrew-tap.
- `BCR_PUBLISH_TOKEN`: a classic token with the `repo` and `workflow`
  scopes, of a user who may push to the registry fork. Without it, nothing is
  published to the registry and the rest of the release goes on.

The variable `BCR_FORK` names another fork of the registry, if one is needed.

The kiln repository must be public: Homebrew downloads the release archives
without signing in, and the registry downloads `kiln-abi-X.Y.Z.tar.gz` and the
attestations the same way.

## Trying it

To try the build without publishing:

```console
$ HOMEBREW_TAP_GITHUB_TOKEN=x goreleaser release --snapshot --clean --skip=publish
$ .github/workflows/release_prep.sh v0.0.0   # the abi archive and the notes
```
