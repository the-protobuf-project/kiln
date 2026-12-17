# Installing kiln

## The binary

```console
$ brew install --cask the-protobuf-project/tap/kiln   # macOS and Linux
$ kiln --version
```

Or take an archive from the
[releases](https://github.com/the-protobuf-project/kiln/releases). Each release
has `kiln-vX.Y.Z-OS-ARCH.tar.gz` for `linux` and `darwin` on `amd64`
and `arm64`, `kiln-vX.Y.Z-windows-amd64.zip`, and `SHA256SUMS`. Check
the sum before you use the binary:

```console
$ curl -fsSLO https://github.com/the-protobuf-project/kiln/releases/download/v0.1.2/kiln-v0.1.2-linux-amd64.tar.gz
$ curl -fsSLO https://github.com/the-protobuf-project/kiln/releases/download/v0.1.2/SHA256SUMS
$ sha256sum --check --ignore-missing SHA256SUMS
$ tar -xzf kiln-v0.1.2-linux-amd64.tar.gz kiln
```

From a checkout of the repository:

```console
$ go build ./cmd/kiln          # needs the Go of go.mod
$ bazel build //cmd/kiln       # bazel-bin/cmd/kiln/kiln_/kiln
```

`go install ...@VERSION` does not work: kiln's `go.mod` has a `replace`
directive for `abi/go`, and the go command refuses that. A kiln built from
source prints `kiln 0.0.0-dev`.

## What comes with it

- The protos of `google/protobuf`, `google/api`, `google/rpc`,
  `google/type` and `google/longrunning` are built in. Do not pass `-I`
  for them. Other imports, such as `buf/validate/validate.proto`, need `-I`
  to a directory that has them.
- Google's API linter rules, unmodified, and kiln's own rules.
- No code generators. `--emit=NAME=DIR` runs `protoc-gen-NAME` from
  `PATH`, so install the plugins you use.

## The plugin contract

Plugins depend on the contract, not on kiln. It is Apache-2.0. Use the same
version as kiln:

```console
$ go get github.com/the-protobuf-project/kiln/abi/go@v0.1.2
$ cargo add kiln-abi@0.1.2
```

```starlark
bazel_dep(name = "tpp_kiln.abi", version = "0.1.2")
```

## Check the install

```console
$ kiln --version
$ kiln --print=lints | head
$ mkdir -p /tmp/k && cd /tmp/k && printf 'syntax = "proto3";\npackage acme.v1;\n' > a.proto && kiln
```

The last line should print warnings and exit 0.

## Versions

Before 1.0, flags and messages may change between minor versions. The formats
that programs read only grow within a version: `kiln.ir.v1`,
`kiln.facts.v1` and `kiln.plugin.v1`. The output for the same input is the
same bytes on every run. Pin the version in CI.
