# Bazel

## The contract module: tpp_kiln.abi

Every kiln release publishes `abi/` to the Bazel Central Registry as the
module `tpp_kiln.abi`, at the same version as kiln. Plugins built with Bazel
depend on it:

```starlark
# MODULE.bazel
bazel_dep(name = "tpp_kiln.abi", version = "0.1.2")
```

| Target | What it is |
| --- | --- |
| `@tpp_kiln.abi//proto/kiln/plugin/v1:plugin_proto` | `proto_library` of `kiln/plugin/v1/plugin.proto` |
| `@tpp_kiln.abi//go/pluginv1` | its Go code |
| `@tpp_kiln.abi//go/plugin` | the entry point of a Go plugin; also `go/plugintest`, `go/golden`, `go/naming`, `go/header`, `go/templates`, `go/irv1`, `go/factsv1`, `go/scaffold` |
| `@tpp_kiln.abi//rust:kiln_abi` | the `kiln-abi` crate as a `rust_library` |
| `@tpp_kiln.abi//c:kiln_abi` | the C library; `//c:kiln_abi_headers` the header alone, `//c:kiln_abi_shared` the shared library |

A `.proto` imports the contract as `kiln/plugin/v1/plugin.proto`, and Go
code as `github.com/the-protobuf-project/kiln/abi/go/...`, as with the go
command. `kiln plugin new NAME --lang=c` writes `MODULE.bazel` and
`BUILD.bazel` on `tpp_kiln.abi`, and `kiln plugin test` builds a
`cc_binary` named `protoc-gen-NAME` with Bazel when there is no CMake file.

## Running kiln from Bazel

kiln itself is not in the registry. Two ways that work:

1. Run kiln outside Bazel, in CI and in editors. Lint and `--against` read
   source files and need no build graph.
2. Fetch the release binary with `http_archive` and its sha256 from
   `SHA256SUMS`, then call it from a `sh_test` or a `genrule`. Pin the
   version.

Inside a `genrule` or a test, pass every import root with `-I` and the
files as inputs; the sandbox has nothing else. Set `KILN` to the binary's path
for a plugin that runs under `protoc` in Bazel's proto rules.

## Building kiln with Bazel

From a checkout:

```console
$ bazel build //cmd/kiln            # bazel-bin/cmd/kiln/kiln_/kiln
$ bazel test //...
$ bazel run //:gazelle              # after adding a Go file or an import
```

`.bazelversion` pins Bazel; `bazelisk` reads it.
