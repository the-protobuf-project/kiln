# Releasing kiln

Stamp the version into the Bazel modules and the Rust crate, commit, then push
a tag `vX.Y.Z` on `main`:

```console
$ scripts/set-version.sh 0.1.0
$ git commit -am "release: v0.1.0"
$ git tag v0.1.0 && git push origin HEAD v0.1.0
```

The Bazel Central Registry takes the version from `abi/MODULE.bazel` at the
tag, and crates.io from `abi/rust/Cargo.toml` (and `Cargo.lock`, which
`cargo publish --locked` needs to agree), so they must be stamped before
tagging. The release workflow checks it and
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
   `brew install --cask the-protobuf-project/tap/kiln` installs it, and the
   same cask as `Casks/kiln@X.Y.Z.rb`, which later releases leave alone, so
   that `kiln@X.Y.Z` pins that version;
8. as walle, publishes the crate `kiln-abi` (`abi/rust`) to crates.io: the
   first time with walle's token, after that with Trusted Publishing (see
   below); skipped until crates.io is set up, and when the version is on
   crates.io already.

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

## crates.io: walle publishes kiln-abi

The job `publish-crate` runs in the GitHub environment `crates-io`, which
only tags `v*` can use. walle publishes the crate; no person's name or token
is used.

**The first release of the crate.** crates.io allows Trusted Publishing only
for a crate that exists, so the first publish uses a token of walle's machine
account, `tpp-walle-bot`:

1. On crates.io, signed in with GitHub as `tpp-walle-bot` (the account needs
   a verified email: Account Settings), make a token under API Tokens: for the
   crate `kiln-abi` only, with the scopes `publish-new`, `publish-update`
   and `change-owners`.
2. Store it as the secret `RUST_CRATES_PUBLISH_TOKEN` of the environment
   `crates-io` only (not of the organisation), without showing it:

   ```console
   $ pbpaste | gh secret set RUST_CRATES_PUBLISH_TOKEN --repo the-protobuf-project/kiln --env crates-io
   ```

3. Set the variable `CRATES_IO_FIRST_PUBLISH` to `true` and tag. When
   crates.io has no `kiln-abi`, the job publishes it with that token and makes
   the team `the-protobuf-project/crates-owners` an owner. That team has no
   repository access; walle's account is in it, since crates.io lets only a
   member add a team. crates.io reads teams through its GitHub OAuth app, which
   the organisation must allow (Settings, Third-party access).

**Every release after.** Once the crate exists:

1. As `tpp-walle-bot`, in the crate's Settings on crates.io, under Trusted
   Publishing, add a GitHub publisher: owner `the-protobuf-project`,
   repository `kiln`, workflow `release.yaml`, environment `crates-io`.
   Turn on "require Trusted Publishing", so no token can publish the crate.
2. Delete the token on crates.io, and the secret and `CRATES_IO_FIRST_PUBLISH`
   on GitHub. Set the variable `CRATES_IO_PUBLISH` to `true`.

From then on, the job trades the workflow's GitHub OIDC token for a crates.io
token that lasts 30 minutes (`rust-lang/crates-io-auth-action`). The job is
skipped when the version is on crates.io already.

The crate goes out after the GitHub release is published, since a version on
crates.io cannot be taken back. If the job fails, re-run it: it skips a version
that is there already.

## Trying it

To try the build without publishing:

```console
$ goreleaser release --snapshot --clean --skip=publish
$ .github/workflows/release_prep.sh v0.0.0   # the abi archive and the notes
$ (cd abi/rust && cargo publish --locked --dry-run)
```
