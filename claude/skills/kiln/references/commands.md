# Commands and flags

```text
kiln [flags] [paths...]           compile, lint, and do what the flags say
kiln lsp [flags]                  a language server for editors
kiln plugin new NAME [DIR] [flags]  write a new plugin, protoc-gen-NAME
kiln plugin test [DIR] [flags]    build a plugin and check it on its cases
```

Exit codes: `0` fine, `1` an error was reported, `2` kiln was called
wrongly (a bad flag or value). Problems go to stderr. Output of `--emit`
without a file, `--explain` and `--print` goes to stdout.

A path called `lsp` or `plugin` is the subcommand. Write `./lsp` for the
directory.

## Paths

With no path, kiln reads the current directory. A path is a directory of
protos, a `.proto` file, a descriptor set (`.binpb` or `.pb`), an OpenAPI
document (`.yaml`, `.yml`, `.json`) or GraphQL files (`.graphql`,
`.graphqls`, `.gql`). One run takes one kind of input. A directory you pass
is also where imports are found. See [inputs.md](inputs.md).

## Flags of kiln

| Flag | What it does |
| --- | --- |
| `--emit=KIND[=FILE]` | Write an output: `descriptors`, `facts`, `ir`, `ir-json`, `plugin-context`, `plugin-request`. Without `=FILE` it goes to stdout. Repeat it, or join with commas. See [emit.md](emit.md) |
| `--emit=NAME=DIR` | Run `protoc-gen-NAME` from `PATH` and write its files under `DIR`. Any name that is not a kind above is a plugin |
| `-C NAME.KEY=VALUE`, `--codegen` | A parameter for plugin `NAME`, such as `-C go.paths=source_relative`. Repeatable |
| `--fix` | Apply the fixes that are safe (machine-applicable). Same as `--fix=safe` |
| `--fix=unsafe` | Also apply fixes that may change a name or a type (maybe-incorrect). Read the diff after |
| `--against=REV` | Report what breaks for clients since `REV`: a git revision, a directory, or a document. See [breaking.md](breaking.md) |
| `-D RULE`, `--deny` | Make the problems of a rule errors. `RULE` is a rule, a group such as `core::0131`, or `warnings` for all. Repeatable |
| `--error-format=FORMAT` | `human` (default), `json` (the api-linter's JSON) or `sarif` (for code scanning). Printed to stderr |
| `--deps` | With `--emit=ir`, `ir-json` or `facts`, also include the files the inputs import |
| `--explain=KEY@NODE` | Print one fact of one node, its value, and where it came from. See [facts.md](facts.md) |
| `--explain=RULE` | Describe a lint rule: what it wants, its level, its docs link |
| `--print=fact-keys` | List the fact keys. Compiles nothing |
| `--print=lints` | List every lint rule with its default level. Compiles nothing |
| `-I DIR`, `--include` | Another directory to resolve imports against. Repeatable |
| `--edition=YEAR` | The edition of kiln's derivation rules, such as `2026`. Default: `kiln.yaml`'s, else the newest. Not the proto edition. See [editions.md](editions.md) |
| `--config=FILE` | The configuration file. Default: `kiln.yaml` in the current directory, if any |
| `-V`, `--version` | Print the version |
| `-h`, `--help` | Print help |

Nothing is emitted when the input has an error. Files are written only when
every plugin succeeded. Warnings do not stop output; `-D warnings` makes them
errors.

## Examples

```console
$ kiln protos/                                   # check a tree of protos
$ kiln -I protos -I third_party protos/acme      # with more import roots
$ kiln -D warnings                               # fail on any problem, for CI
$ kiln -D core::0192 -D kiln::sensitive-name     # fail on some rules only
$ kiln --fix                                     # safe fixes, checked before writing
$ kiln --fix=unsafe && git diff                  # also renames; review them
$ kiln --against=origin/main                     # breaking changes since the merge base
$ kiln --against=v1.4.0 --fix=unsafe             # also delete accept entries that do nothing
$ kiln --emit=ir                                 # what kiln understood, as text
$ kiln --emit=ir-json=api.json --emit=facts=facts.json
$ kiln --emit=descriptors=api.binpb              # a FileDescriptorSet, like buf build -o
$ kiln --emit=go=gen,go-grpc=gen -C go.paths=source_relative -C go-grpc.paths=source_relative
$ kiln --explain=aip.read_only@acme.library.v1.LibraryService.GetBook
$ kiln --explain=core::0131::http-method
$ kiln --error-format=sarif 2> kiln.sarif
$ kiln --print=lints
```

## kiln lsp

A language server over stdin and stdout. The editor starts it in the folder it
has open. See [editors.md](editors.md).

| Flag | What it does |
| --- | --- |
| `-I DIR`, `--include` | Import roots, relative to the open folder |
| `--config=FILE` | Default: `kiln.yaml` in the folder, if any |
| `--edition=YEAR` | The edition of the derivation rules |
| `-D RULE`, `--deny` | As for kiln |
| `-V`, `--version` | Print the version |
| `-h`, `--help` | Print help |

## kiln plugin new

`kiln plugin new NAME [DIR]` writes a plugin `protoc-gen-NAME` into `DIR`
(default `protoc-gen-NAME`). It builds and passes `kiln plugin test` at
once. See [plugins.md](plugins.md).

| Flag | What it does |
| --- | --- |
| `--lang=LANG` | `go` (default), `rust`, or `c` (CMake and Bazel, on kiln's C library) |
| `--module=PATH` | The Go module path, or a Rust plugin's repository. Default `example.com/protoc-gen-NAME` |
| `--abi=DIR` | Use the `abi/go` (Go, C) or `abi/rust` (Rust) in this directory. Needed with a kiln built from source |
| `-h`, `--help` | Print help |

## kiln plugin test

`kiln plugin test [DIR]` builds the plugin in `DIR` (default `.`) and runs
each case in `DIR/testdata`. It fails when the output differs from
`golden/`, when two runs differ, or when the output under `protoc` differs
from the output under kiln.

| Flag | What it does |
| --- | --- |
| `--update` | Rewrite the golden files from the output. The other two checks still run |
| `-h`, `--help` | Print help |

## Environment

| Variable | Used by |
| --- | --- |
| `KILN` | The plugin helpers and `kiln plugin test`: which kiln to run under `protoc` and `buf`. Default: `kiln` on `PATH` |
| `KILN_UPDATE=1` | `cargo test` of a Rust plugin: rewrite the golden files |
| `NO_COLOR` | Turns off colour in human output |
