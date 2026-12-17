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
   draft, and writes the cask `Casks/kiln.rb`;
5. opens a pull request that adds `tpp_kiln.abi` at this version to the Bazel
   Central Registry, from the fork the-protobuf-project/bazel-central-registry
   (`.bcr/` holds the templates), as walle's machine account; skipped when
   `BCR_PUBLISH_TOKEN` is not set;
6. publishes the draft;
7. as walle, commits the cask to the-protobuf-project/homebrew-tap, so
   `brew install --cask the-protobuf-project/tap/kiln` installs it.

A tag with a hyphen, such as `v0.2.0-rc.1`, is a pre-release: it is published
on GitHub and to the registry, but the cask keeps the last full release.

The cask is committed only after the release is published, so brew never
points at a draft. If step 5 fails, steps 6 and 7 do not run: publish the
draft by hand with `gh release edit vX.Y.Z --draft=false`, then re-run the
failed jobs.

## Who publishes: walle

No person's token or name is used. walle, the organisation's steward, does it:

- The walle GitHub App (`tpp-walle[bot]`) commits the cask. It needs the
  variable `WALLE_CLIENT_ID` and the secret `WALLE_PRIVATE_KEY` (the same as
  walle's own workflow; set them for the organisation), and the app installed
  on homebrew-tap with write access to its contents.
- The Bazel Central Registry pull request must come from a user account: a
  GitHub App cannot open pull requests on bazelbuild/bazel-central-registry.
  So walle's machine account opens it, as bazel-contrib-bot does for
  bazel-contrib. It needs:
  - `BCR_PUBLISH_TOKEN`: a classic token of that account with the `repo` and
    `workflow` scopes; it pushes to the registry fork and opens the pull
    request. Without it, nothing is published to the registry and the rest of
    the release goes on.
  - the variables `WALLE_BOT_NAME` and `WALLE_BOT_EMAIL`: that account's name
    and its noreply address, used as author and committer.
  - Google's CLA, signed by that account: the registry checks it for the
    author and the committer.

The variable `BCR_FORK` names another fork of the registry, if one is needed.

The registry's `metadata.json` (`.bcr/abi/metadata.template.json`) still names
a person as maintainer: the registry notifies maintainers and lets them approve
new versions, which an account cannot do for its own pull request.

The kiln repository must be public: Homebrew downloads the release archives
without signing in, and the registry downloads `kiln-abi-X.Y.Z.tar.gz` and the
attestations the same way.

## Trying it

To try the build without publishing:

```console
$ goreleaser release --snapshot --clean --skip=publish
$ .github/workflows/release_prep.sh v0.0.0   # the abi archive and the notes
```
