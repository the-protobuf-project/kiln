# Releasing kiln

Push a tag `vX.Y.Z` on `main`:

```console
$ git tag v0.1.0 && git push origin v0.1.0
```

The workflow `.github/workflows/release.yaml` then:

1. runs the tests again on the tag, so a broken tag is never published;
2. tags `abi/go/vX.Y.Z` on the same commit, which plugins need to require the
   helpers at this version;
3. builds kiln for Linux and macOS (amd64 and arm64) and Windows (amd64) with
   GoReleaser (`.goreleaser.yaml`), and publishes the GitHub release with
   `SHA256SUMS`;
4. writes the cask `Casks/kiln.rb` in the-protobuf-project/homebrew-tap, so
   `brew install --cask the-protobuf-project/tap/kiln` installs it.

A tag with a hyphen, such as `v0.2.0-rc.1`, is a pre-release: it is published
on GitHub, but the cask keeps the last full release.

The workflow needs the secret `HOMEBREW_TAP_GITHUB_TOKEN` in this repository:
a token that may push to the-protobuf-project/homebrew-tap.

Homebrew downloads the release archives without signing in, so the kiln
repository must be public for `brew install` to work.

To try the build without publishing:

```console
$ HOMEBREW_TAP_GITHUB_TOKEN=x goreleaser release --snapshot --clean --skip=publish
```
