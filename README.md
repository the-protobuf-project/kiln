<p align="center">
  <img src="docs/assets/logo.svg" alt="kiln" width="140">
</p>

<h1 align="center">kiln</h1>

<p align="center">
  A compiler for API definitions.<br>
  Many sources in, one intermediate representation, many targets out.
</p>

<p align="center">
  <a href="https://github.com/the-protobuf-project/kiln/releases/latest"><img src="https://img.shields.io/github/v/release/the-protobuf-project/kiln?label=release" alt="Latest release"></a>
  <a href="https://github.com/the-protobuf-project/kiln/actions/workflows/ci.yaml"><img src="https://github.com/the-protobuf-project/kiln/actions/workflows/ci.yaml/badge.svg" alt="CI"></a>
  <a href="https://crates.io/crates/kiln-abi"><img src="https://img.shields.io/crates/v/kiln-abi" alt="crates.io"></a>
  <a href="https://registry.bazel.build/modules/tpp_kiln.abi"><img src="https://img.shields.io/badge/BCR-tpp__kiln.abi-43a047" alt="Bazel Central Registry"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-AGPL--3.0--or--later-blue" alt="License"></a>
</p>

kiln compiles protos, OpenAPI documents and GraphQL schemas into one API graph.
It reports errors and AIP lint with fixes, finds breaking changes against git,
runs `protoc` plugins, and serves editors through `kiln lsp`. Every release is
tested on its tag, built for Linux, macOS and Windows, and signed with SLSA
provenance.

## Install

```console
$ brew install --cask the-protobuf-project/tap/kiln
$ kiln --version
```

To stay on one version, install the cask of that version, which no later
release changes: `brew install --cask the-protobuf-project/tap/kiln@X.Y.Z`.
The tap has one for each release from 0.4.3 on. It installs the same `kiln`
binary, so remove the other cask first.

Or take a binary for your platform from the
[releases](https://github.com/the-protobuf-project/kiln/releases): Linux,
macOS and Windows, each for amd64 and arm64 (Windows on arm64 from the next
release on; before it, the amd64 build runs there under the emulation of
Windows 11). Or build
from a checkout with `go build ./cmd/kiln` or `bazel build //cmd/kiln`.

Plugins depend on the contract, which is Apache-2.0:

```starlark
bazel_dep(name = "tpp_kiln.abi", version = "0.4.4")
```

```console
$ go get github.com/the-protobuf-project/kiln/abi/go@v0.4.4
$ cargo add kiln-abi
```

## Stability

The formats other programs read are versioned and only grow within a version:
the API graph (`kiln.ir.v1`), the facts (`kiln.facts.v1`) and the plugin
contract (`kiln.plugin.v1`). A change that is not an addition gets a new
version beside the old one. The output for the same input is the same bytes on
every run. Releases follow semantic versioning; until 1.0, flags and messages
of the command line may still change between minor versions, and the release
notes say when they do.

kiln is part of [The Protobuf Project](https://github.com/the-protobuf-project).
The project's mark is one pill fanning out into three: one `.proto` becomes many
things. kiln's mark adds the other half. Sources come in on the left, pass
through one representation in the middle, and leave as targets on the right.

<p align="center">
  <img src="docs/assets/pipeline.svg" alt="Many sources go into kiln, which parses once into one API graph, and many targets come out." width="900">
</p>

## Contents

- [Install](#install)
- [Stability](#stability)
- [Why](#why)
- [What you type](#what-you-type)
- [How it works](#how-it-works)
- [Facts, not annotations](#facts-not-annotations)
- [Lint that fixes](#lint-that-fixes)
- [Breaking changes](#breaking-changes)
- [Generating code](#generating-code)
- [Writing a plugin](#writing-a-plugin)
- [Bazel](#bazel)
- [Editors](#editors)
- [OpenAPI](#openapi)
- [GraphQL](#graphql)
- [Repository layout](#repository-layout)
- [Claude Code](#claude-code)
- [Roadmap](#roadmap)

## Why

Today every generator in the project is its own `protoc` plugin. Each one builds its
own model from raw descriptors and defines its own options. kiln does that
part once: it is the compiler, and generators are plugins outside it.

| Today | With kiln |
| --- | --- |
| Five unrelated models; plugins re-read raw descriptors | One API graph that any plugin can read |
| 43 custom options, most restating what the API already says | Typed facts derived from the AIP shape |
| The AIP linter is a separate tool that only reports | Lint is a compiler pass, and it carries fixes |
| Breaking changes are found by yet another tool | `kiln --against=main`, by the AIP rules |

## What you type

```console
$ kiln                            # check: errors and AIP lint, rustc-style
$ kiln --fix                      # apply the fixes that are safe
$ kiln --emit=go=gen,go-grpc=gen  # run the official protoc-gen-go and protoc-gen-go-grpc
$ kiln --emit=ir                  # see exactly what kiln understood
$ kiln --explain=aip.read_only@acme.library.v1.LibraryService.GetBook
$ kiln --emit=facts               # every fact as JSON, for other programs
$ kiln --against=main             # what this change breaks
```

It is one command, in the manner of `rustc`: protos go in, and flags say what
comes out. Only what is not a compile gets a subcommand: `kiln lsp` for
editors, and `kiln plugin new` and `kiln plugin test` for writing plugins.

These protos are built in, so they need no `-I` and no copy on disk:
`google/api`, `google/type`, `google/rpc`, `google/longrunning`, and
`buf/validate/validate.proto` from protovalidate
(`v1.36.12-20260709200747-435963d16310.1` of the Go module, Apache-2.0). A
file with the same path on an `-I` path wins over the built-in one. A built-in
file can be an input too, by its path, such as
`kiln --emit=plugin-request=req.bin google/protobuf/timestamp.proto`, as
protoc takes one from its include directory; lint skips it.

The built-in files come without their comments, as they are linked in as
descriptors. To have them, add `--builtin-comments`, or put this in
`kiln.yaml` (the flag wins over the file, and `--builtin-comments=false` turns
the key off):

```yaml
builtins:
  comments: true
```

Then `--emit=descriptors` and `--emit=plugin-request` write the built-in
files with their source code info, and `--emit=ir` and `ir-json` hold their
comments. Spans of a built-in file stay empty, as there is no text to point at,
and lint reports the same. With `--deps`, the facts of built-in nodes may gain
`aip.description` and `aip.summary`; those of your own nodes do not change.
Off, the outputs are byte for byte what they were. The comments come from the
.proto text of googleapis, protovalidate and protobuf, which
`cmd/builtinsgen` compiled into `compiler/frontend/proto/data` (about 140 KB
gzipped; kiln reads it only when asked). A test fails when a bump of a Go module
makes the data differ from the linked files, and says how to make it again.

kiln runs with zero configuration: every lint rule has a default level, and
`kiln.yaml` is optional and holds only overrides.

## How it works

kiln is built the way LLVM is: a front end, an intermediate representation in
levels, and passes over it. Code generation is left to plugins, which are
programs of their own.

<p align="center">
  <img src="docs/assets/levels.svg" alt="Descriptors become the API graph, facts are derived from it, and plugins outside kiln read the output." width="900">
</p>

| Level | What it holds | Who reads it |
| --- | --- | --- |
| **L0** | Descriptors with source positions | The L1 builder, Google's lint rules, `protoc` plugins |
| **L1** | The API graph: resources, methods, fields, patterns, standard options decoded | Lint, facts, the breaking-change check |
| **Facts** | What the AIPs say follows from the graph, such as which methods only read | Lint, and plugins with `--emit=facts` |

The IR has a text form for people and tests and a JSON form for programs.

proto2, proto3 and the editions 2023 and 2024 all become the same graph. It holds what a file
means, not how it says so: `required` in proto2 and
`features.field_presence = LEGACY_REQUIRED` in an edition are one flag, as are a
group and `DELIMITED`. A file can move from one to the other, and `--against`
then reports only what really changed. Google's rules ask every API for proto3,
so a file in another syntax gets that one warning.

In edition 2024 a message or an enum can be local to its file, and what is
nested in a message is so unless it says `export`. The graph says which are
local, and which files are imported only for their options.

kiln reads protos with [protocompile](https://github.com/bufbuild/protocompile),
which has two compilers. Only the newer one, which is still marked
experimental, reads edition 2024. kiln uses it when a file of the build is in
that edition, and the older one otherwise. Tests check that the two agree, and
that edition 2024 comes out as `protoc` has it.

## Facts, not annotations

Nobody has to read an option. kiln takes a typed question and answers it from
the first place that has an answer.

<p align="center">
  <img src="docs/assets/facts.svg" alt="How a fact is resolved: overlay, then annotation, then derived, then default." width="900">
</p>

Most answers come from step 3, so most annotations can go:

```proto
// Before: the option restates the method.
rpc GetBook(GetBookRequest) returns (Book) {
  option (google.api.http) = { get: "/v1/{name=shelves/*/books/*}" };
  option (mcp.v1.tool) = {
    description: "Get a book."
    read_only: true
    idempotent: true
    destructive: false
  };
}

// After: nothing to add. kiln derives all four from the method's shape,
// and the description from the comment.
// Retrieves one book.
rpc GetBook(GetBookRequest) returns (Book) {
  option (google.api.http) = { get: "/v1/{name=shelves/*/books/*}" };
}
```

Every answer records where it came from. `kiln --explain` prints the value,
the step that produced it, and the rule id. `kiln --emit=facts` writes all of
them as JSON, in a versioned format that [docs/facts.md](docs/facts.md)
describes.

## Lint that fixes

The AIP rules run inside the compiler and report in the style of rustc: the
line, what is wrong, and the edit that fixes it.

```text
warning[core::0123::resource-singular]: Resources should declare singular: "book"
  --> acme/library/v1/library.proto:19:3
   |
19 |   option (google.api.resource) = {
   |   ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^ and 3 more lines
   = help: see https://linter.aip.dev/123/resource-singular
help: declare it
   |
22 |     singular: "book"
   | ~~~~~~~~~~~~~~~~~~~~
23 |   };
```

The rules are the ones of [Google's API linter](https://github.com/googleapis/api-linter),
unmodified, so updating that module is how kiln follows the AIPs. kiln adds the
levels, the fixes, and rules that need facts: an option or a line of `kiln.yaml`
that says what kiln derives anyway, and a field that is named like a secret but
not marked `debug_redact`. `kiln --print=lints` lists them all, and
`kiln --explain=core::0123::resource-singular` describes one.

Every problem is a warning. `-D RULE` makes one an error, `-D warnings` all of
them, and so does `kiln.yaml`:

```yaml
lint:
  core::0192: deny       # a rule, or every rule of an AIP
  core::0215::foreign-type-reference:
    level: allow
    reason: The schema belongs to another team.
```

That last rule is the only one that can be allowed, there or by a comment in the
proto. A comment that disables any other rule has no effect, and kiln says so.

Three problems are never reported, because no change to the protos could fix
them:

- `core::0192::has-comments` on the field of a proto2 group, whose comment
  protoc keeps on the group's message (which the rule checks);
- `core::0191::proto-version` on a file that defines editions features, which
  protoc does not allow to be proto3;
- `core::0191::file-option-consistency` on `java_multiple_files` when an
  edition 2024 file has the same value in effect. Edition 2024 removed the
  option, and its files behave as if it were `true`. kiln compares the value
  in effect, so a package whose files really differ is still reported, even
  when the option as written agrees.

An API written in an edition is still reported, as AIP-191 asks for proto3.

For programs, `--error-format=json` prints the linter's own JSON and
`--error-format=sarif` what code scanning reads, both to stderr.

Every run that compiles also lints; no flag skips it. A tool that wants lint and
an output can ask for both in one call, `kiln -D warnings --emit=descriptors=F`.
With `-D warnings` a problem fails the run, so `F` is not written. A tool that
lints first, `kiln -D warnings`, and emits after, `kiln --emit=descriptors=F`,
does not pay for lint twice: kiln keeps the problems of a run in a store on disk
(`kiln/lint` in the user's cache directory), and a run on the same files, with
the same kiln, rule levels and `kiln.yaml`, reports them again, as they were
reported, and does not run the rules again. A change to any file, any import,
`kiln.yaml`, a level or the edition runs them. `KILN_LINT_CACHE=DIR` keeps the
store in DIR, and `KILN_LINT_CACHE=off` turns it off, which makes the rules run
every time; it does not skip lint. The loop of `--fix` and `kiln lsp` do not use it. See
[docs/plugins.md](docs/plugins.md#the-lint-store).

Each fix states how safe it is. Only the safe ones are applied automatically,
and no file is written until the result has been compiled and linted again. A
fix that makes anything worse is taken back, and kiln says why.

<p align="center">
  <img src="docs/assets/fix.svg" alt="The checked fix loop: collect safe edits, apply in memory, recompile, then write." width="900">
</p>

| Applicability | Meaning | Applied by |
| --- | --- | --- |
| machine-applicable | No name in the API or the generated code changes | `kiln --fix` |
| maybe-incorrect | Right for the rule, but changes a name or a type someone may depend on | `--fix=unsafe`, or one click in the editor |
| has-placeholders | A person must write part of it, such as a comment | The editor, as a template |

## Breaking changes

`kiln --against=main` compares the protos with an earlier version and reports
what stops working for its clients, whether they were generated from the protos
or call the API as JSON over HTTP.

```text
error[kiln::breaking::renamed]: field title was renamed to heading
  --> library.proto:41:10
   |
41 |   string heading = 2 [(google.api.field_behavior) = REQUIRED];
   |          ^^^^^^^
  ::: main:library.proto:41:3
   |
41 |   string title = 2 [(google.api.field_behavior) = REQUIRED];
   |   ---------------------------------------------------------- this is what main has
```

The earlier version is a git revision, or a directory of protos. For a branch
it is the commit where yours left it, so what others merged since does not look
removed. Uncommitted changes count.

Reported are declarations that are removed, renamed or renumbered; other types,
JSON names and oneofs of fields; fields that clients must now set or may no
longer set; defaults, closed enums, extensions and `required` in proto2 and the
editions; messages and enums that became local to their file; other requests,
responses, HTTP routes and signatures of methods; and name patterns that a
resource lost. Moving a declaration to another file of
its package is fine. In an alpha or a beta version, such as `v1beta1`, a
breaking change is a warning.

A break that is meant is accepted in `kiln.yaml`, and nowhere else:

```yaml
against:
  accept:
    - break: renamed                       # the code, without kiln::breaking::
      node: acme.library.v1.Book.title     # its full name in the earlier version
      reason: No client has read it since 2024.
```

It then is a note that gives the reason, also with `-D warnings`. An entry covers
every break with its code and its node, such as a method that takes and returns
something else, and no other node:

- A message that is removed is one break. Its fields are not listed, so the entry
  names the message. A field elsewhere that used it is a break of its own.
- A new field that clients must set breaks the message it is in, so the entry
  names the message. It covers every such field.
- A resource is named by its message, or by its type when it has none. An entry
  that lets a message stop being a resource (`removed`) lets the message go too.

An entry that accepts nothing is a warning, so the list does not outlive the
change. `kiln --against=main --fix` deletes those that are certain to be of no
use, which a run on a part of the protos cannot always tell. Entries are for the
version you compare with: one that is of no use against `main` may still be
needed against an older release.

## Generating code

kiln generates no code itself. `--emit=NAME=DIR` runs the program
`protoc-gen-NAME` on the compiled protos, so every `protoc` plugin works:

```console
$ kiln --emit=go=gen,go-grpc=gen -C go.paths=source_relative
```

A plugin runs only when the protos have no errors, and files are written only
when every plugin succeeded. Plugins run in the order given, and one can put
lines into a file that one before it wrote into the same directory, at an
insertion point, as under `protoc`: `--emit=prost=gen --emit=tonic=gen`. A plugin lives in its own repository and has its
own releases; kiln has no registry. kiln sends each plugin the request that
`protoc` would, plus the API graph and the facts of its files, in a field that
plugins which do not know kiln skip. A plugin that says which editions it
supports is held to them: kiln names the file and its edition when one is
outside the range.

The protos can also come as a descriptor set, a `.binpb` or `.pb` file such as
`buf build -o` and `kiln --emit=descriptors` write. It becomes the same graph
and facts, without source text: no spans, and no `--fix`.

## Writing a plugin

A kiln plugin is a `protoc` plugin, so it also runs under `protoc` and
`buf generate`. What it gets from kiln is the API graph and the facts, so it
need not work out from descriptors what a resource or a standard method is.
[docs/plugins.md](docs/plugins.md) describes the contract, which is
[`abi/proto/kiln/plugin/v1/plugin.proto`](abi/proto/kiln/plugin/v1/plugin.proto),
and the graph and the facts are in [docs/ir.md](docs/ir.md) and
[docs/facts.md](docs/facts.md).

Helpers do the reading and writing, and behave the same in each language:

- Go: the module `github.com/the-protobuf-project/kiln/abi/go`
  ([abi/go](abi/go)).
- Rust: the crate `kiln-abi` ([abi/rust](abi/rust)).
- C and C++: the library `kiln_abi` ([abi/c](abi/c)), one header
  `kiln/abi.h` with a stable ABI, built with Bazel or CMake.

```go
func main() {
	plugin.Run(func(g *plugin.Gen) error {
		graph, err := g.IR()
		if err != nil {
			return err
		}
		for _, fd := range g.Generate {
			g.Write(fd.Path()+".txt", []byte(graph.File(fd.Path()).Package))
		}
		return nil
	})
}
```

Under kiln the graph comes with the request. Under `protoc` or `buf` the
helper runs `kiln` on the request's descriptors to get the same graph, so kiln
must be installed there. The helpers declare editions support, from proto2 to
2024 unless the plugin says otherwise. See
[docs/plugins.md](docs/plugins.md#writing-a-plugin-in-go) for each language.

Two commands start and test a plugin:

```console
$ kiln plugin new docs        # write protoc-gen-docs: a Go plugin, its test cases and CI
$ kiln plugin new docs --lang=rust   # the same in Rust
$ kiln plugin new docs --lang=c      # the same in C, with CMake and Bazel files
$ cd protoc-gen-docs
$ kiln plugin test            # build it, run each case, compare with the golden files
$ kiln plugin test --update   # rewrite the golden files from the output
```

A new plugin builds and passes at once, on a proto2, a proto3, an edition 2023
and an edition 2024 file. `kiln plugin test` also fails when two runs differ,
or when the output under `protoc` differs from the output under kiln. See
[docs/plugins.md](docs/plugins.md#starting-a-plugin).

## Bazel

kiln builds and tests with Bazel as well as with the go command. Bazel's
version is in `.bazelversion`; `bazelisk` picks it up.

```console
$ bazel build //cmd/kiln            # bazel-bin/cmd/kiln/kiln_/kiln
$ bazel test //...
$ bazel run //:gazelle              # after adding a Go file or an import
```

A few tests need what Bazel does not give a test: the whole repository
(`internal/repocheck`, tagged manual), or the go command (the tests that build
plugins, which skip themselves under Bazel). `go test ./...` runs them all.

The plugin contract is a Bazel module of its own, `tpp_kiln.abi`, in `abi/`.
Each release publishes it to the Bazel Central Registry:

```starlark
bazel_dep(name = "tpp_kiln.abi", version = "X.Y.Z")  # the version of kiln
```

| Target | What it is |
| --- | --- |
| `@tpp_kiln.abi//proto/kiln/plugin/v1:plugin_proto` | `proto_library` of `kiln/plugin/v1/plugin.proto` |
| `@tpp_kiln.abi//go/pluginv1` | its Go code, `go_library` |
| `@tpp_kiln.abi//go/plugin` | the entry point of a Go plugin; also `go/plugintest`, `go/golden`, `go/naming`, `go/header`, `go/templates`, `go/irv1`, `go/factsv1`, `go/scaffold` |
| `@tpp_kiln.abi//rust:kiln_abi` | the `kiln-abi` crate, `rust_library`, used as `kiln_abi` as with Cargo |

A `.proto` file imports the contract as `kiln/plugin/v1/plugin.proto`, and
Go code as `github.com/the-protobuf-project/kiln/abi/go/...`, as with the go
command. [abi/e2e](abi/e2e) is a module that uses it that way; the registry
builds it for every release.

## Editors

`kiln lsp` is a language server: the editor starts it and talks to it on stdin
and stdout. It compiles the folder the editor has open as `kiln` would, with
the text of the editor in place of what is on disk, and shows:

- the problems of every proto and of `kiln.yaml` while you type, also in files
  that are not saved, and none once they are fixed;
- a quick fix for each suggestion of a problem; the ones `kiln --fix` would
  apply are marked preferred;
- on hover, the comment of a declaration and its facts, with where each came
  from;
- go to definition for type names, imports and resource types in strings,
  such as that of a `resource_reference`; and the outline of a file.

Hover, go to definition and the outline need a compile without errors. While
some file has an error, they answer from the last compile without one, for a
document that has not changed since; problems and their quick fixes are always
those of the newest text.

It takes `-I`, `--config`, `--edition`, `--builtin-comments` and `-D` as `kiln` does,
and reads `builtins: comments` of `kiln.yaml`, so that hover shows the comments of
`google.api` options. Relative paths
are below the open folder. A directory called `lsp` is `./lsp`. What did not
change since the last compile is kept in memory: in a workspace of 1170 files
an edit shows its problems in about 0.3 seconds: 0.1 waiting for more typing
and 0.2 compiling, where a whole compile takes about 0.9.

In Neovim 0.11 or later:

```lua
vim.lsp.config('kiln', {
  cmd = { 'kiln', 'lsp', '-I', '.', '-I', '../deps' },
  filetypes = { 'proto' },
  root_markers = { 'kiln.yaml', '.git' },
})
vim.lsp.enable('kiln')
```

Any other editor needs the same: run `kiln lsp` with its flags over stdio for
`*.proto` files, and for `kiln.yaml` too if the editor can send it. Positions
are counted in UTF-16, or in UTF-8 when the editor offers that.

## OpenAPI

An OpenAPI 3.0, 3.1 or 3.2 document, or a Swagger 2.0 one, in YAML or JSON, is a
second way in. It becomes the same API graph, so the facts, kiln's own lint rules, `--explain`,
`--emit=ir`, `--emit=ir-json`, `--emit=facts` and `--against` work on it
unchanged:

```console
$ kiln api.yaml --against=main
```

Schemas become messages and enums, operations become methods of a service for
each tag, and what the graph has no place for is reported, never dropped in
silence. A `101` response is kept as `upgrade` of its method. OpenAPI has no field numbers, so kiln derives each from its field's
name, and adding or reordering properties breaks nothing. Google's lint rules
and `protoc` plugins need descriptors, which only protos have.
[docs/openapi.md](docs/openapi.md) says what becomes what.

## GraphQL

A GraphQL schema is a third way in. Its files, ending in `.graphql`,
`.graphqls` or `.gql`, are read together as one schema, and become the same API
graph:

```console
$ kiln schema.graphql --emit=facts
```

Object types, interfaces and input types become messages, unions messages with
a `oneof`, and each field of `Query`, `Mutation` and `Subscription` a method
whose request holds its arguments. A query reads and a mutation does not, and
the facts say so. Field numbers come from names, as for OpenAPI, so
`--against` reports only what clients notice. kiln reads schemas and not
queries, and what the graph has no place for is reported.
[docs/graphql.md](docs/graphql.md) says what becomes what.

## Repository layout

The compiler's stages are under `compiler/`. What sits beside it is for people
outside the compiler.

```text
cmd/kiln/            the command line
compiler/
  source/ diag/      files and positions; diagnostics and how they print
  frontend/proto/    .proto files to descriptors
  frontend/descset/  descriptor sets (.binpb) to descriptors
  frontend/openapi/  OpenAPI documents to the API graph
  frontend/graphql/  GraphQL schemas to the API graph
  frontend/lower/    names and numbers that both of those derive
  ir/                the API graph; ir/build makes it, ir/text prints and parses it,
                     ir/export writes it as JSON
  fact/ aip/         typed facts; the standard AIP ones
  config/ overlay/   the optional kiln.yaml
  lint/              the AIP rules, kiln's own, and the edits that fix them;
                     lint/store keeps the problems of a run on disk
  fix/               applies fixes, checked
  snapshot/ compat/  an earlier version from git; what the new one breaks
  driver/            runs the stages in order
  lsp/               the language server, for editors
plugin/protoc/       runs protoc-gen-* programs, and attaches the graph and facts
internal/repocheck/  the rules below, as a test
abi/                 the plugin contract and the Go module for plugins; Apache-2.0;
                     the Bazel module tpp_kiln.abi
  proto/             kiln/plugin/v1/plugin.proto
  go/                plugin (the entry point), irv1 and factsv1 (the JSON
                     formats as Go types), pluginv1 (the contract's Go code),
                     plugintest and golden (for tests), scaffold (what
                     kiln plugin new writes), naming, header, templates
  e2e/               a Bazel module that depends on tpp_kiln.abi, as a user's would
.bcr/                how tpp_kiln.abi is published to the Bazel Central Registry
```

Packages are layered, and a package imports only from layers below it. The order
is in `internal/repocheck/layers.go`. Nothing under `abi/` imports the rest of
kiln; the same test holds it to that, and to the rules below.

Three rules are enforced by a test, not by review: no Go file is longer than
200 lines, no directory is more than three levels deep, and every exported
name has a doc comment.

## Claude Code

kiln has a plugin for [Claude Code](https://code.claude.com): a reference
skill and five agents that run kiln and check what it says. One designs APIs
that pass lint, one handles breaking changes, one writes plugins, one moves a
project to kiln, and one makes kiln fast. None turns off a lint rule or edits
generated code.

```text
/plugin marketplace add the-protobuf-project/claude-plugins
/plugin install kiln@the-protobuf-project
```

The plugin lives in the project's private marketplace,
`the-protobuf-project/claude-plugins`, with the project's other plugins; you
need read access to it. See [docs/claude.md](docs/claude.md).

## Roadmap

| | Delivers | You can run |
| --- | --- | --- |
| Done | Sources, diagnostics, the API graph, the proto front end, text IR | `kiln --emit=ir` |
| Done | Facts, the AIP catalogue, optional config, overlay | `kiln --explain` |
| Done | Google's AIP rules, kiln's own rules, checked fixes | `kiln --fix` |
| Done | Breaking changes against git or a directory, and accepting one that is meant | `kiln --against` |
| Done | Facts as versioned JSON for other programs | `kiln --emit=facts` |
| Done | The API graph as versioned JSON for other programs | `kiln --emit=ir-json` |
| Done | proto2, proto3 and the editions 2023 and 2024 in one graph, with extensions, defaults and reserved numbers | `kiln --emit=ir` |
| Done | Editor support, and caching for large APIs | `kiln lsp` |
| Done | Swagger 2.0 and OpenAPI 3.0, 3.1 and 3.2 documents as a second front end | `kiln api.yaml` |
| Done | GraphQL schemas as a third front end | `kiln schema.graphql` |
| Done | The plugin contract: the graph and facts sent to plugins, a Go module for plugins, descriptor sets as input | `kiln --emit=NAME=DIR` |
| Done | Writing and testing plugins | `kiln plugin new`, `kiln plugin test` |
| Done | Bazel builds, and the contract in the Bazel Central Registry | `bazel_dep(name = "tpp_kiln.abi")` |
| Done | Releases for every platform, with Homebrew and SLSA provenance | `brew install --cask the-protobuf-project/tap/kiln` |

## License

Copyright © 2026 Srikanth K. kiln is licensed under the
[GNU Affero General Public License](LICENSE), version 3 or later
(`AGPL-3.0-or-later`), except for the `abi/` directory.

| Part | License |
| --- | --- |
| `cmd/`, `compiler/`, `plugin/`, `internal/` | AGPL-3.0-or-later |
| `abi/`: the plugin contract, the Go module `abi/go` and the Rust crate `kiln-abi` | [Apache-2.0](abi/LICENSE) |

Using kiln puts no license on your work: not on your protos, and not on what
kiln writes about them or what a plugin generates from them. A plugin is a
program of its own that kiln starts, and can have any license. A program that
imports kiln's Go packages is built on kiln, and the AGPL covers it; a plugin
imports only `abi/go`, or uses only the `kiln-abi` crate, which are Apache-2.0.
