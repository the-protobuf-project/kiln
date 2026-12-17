# abi

The contract between kiln and its plugins, and the Go module that plugins
import. Everything here is under the [Apache License 2.0](LICENSE); the rest of
kiln is under the AGPL. Nothing here imports the rest of kiln.

```text
proto/kiln/plugin/v1/plugin.proto  the contract, in edition 2023
go/                                github.com/the-protobuf-project/kiln/abi/go
  plugin/                          the entry point of a plugin: plugin.Run
  irv1/ factsv1/                   kiln.ir.v1 and kiln.facts.v1 as Go types
  pluginv1/                        the Go code of plugin.proto, generated
  plugintest/ golden/              running a generator in a Go test, golden files
  naming/ header/ templates/       identifiers, file headers, embedded templates
  scaffold/                        the files that "kiln plugin new" writes
```

It is also the Bazel module `tpp_kiln.abi`, published to the Bazel Central
Registry with each release; see the README's section
[Bazel](../README.md#bazel). `e2e/` is a module that depends on it, as a
user's would.

[docs/plugins.md](../docs/plugins.md) describes the contract. A release of kiln
`vX.Y.Z` tags this module `abi/go/vX.Y.Z` on the same commit; see its
section "Versions".

## Regenerating pluginv1

Use the `protoc-gen-go` of the version that `go/go.mod` requires, so the code
matches the runtime that plugins get. CI checks that the code is current. From
`abi/go`:

```console
$ go build -o /tmp/protoc-gen-go google.golang.org/protobuf/cmd/protoc-gen-go
$ protoc -I ../proto --plugin=protoc-gen-go=/tmp/protoc-gen-go --go_out=. \
    --go_opt=module=github.com/the-protobuf-project/kiln/abi/go kiln/plugin/v1/plugin.proto
```
