<p align="center">
  <img src="docs/assets/logo.svg" alt="kiln" width="140">
</p>

<h1 align="center">kiln</h1>

<p align="center">
  A compiler for API definitions.<br>
  Many sources in, one intermediate representation, many targets out.
</p>

> **Status: milestone 3 of 7 is built.** `kiln` compiles protos, reports
> syntax and link errors, lints against Google's AIP rules, fixes with `--fix`,
> prints the IR with `--emit=ir`, explains facts with `--explain`, and runs
> `protoc` plugins with `--emit=go=gen`. kiln's own plugins and everything
> else on this page are designed but not built, and there is no release to
> install yet. To try it: `go run ./cmd/kiln <dir>`.

kiln is part of [The Protobuf Project](https://github.com/the-protobuf-project).
The project's mark is one pill fanning out into three: one `.proto` becomes many
things. kiln's mark adds the other half. Sources come in on the left, pass
through one representation in the middle, and leave as targets on the right.

<p align="center">
  <img src="docs/assets/pipeline.svg" alt="Many sources go into kiln, which parses once into one API graph, and many targets come out." width="900">
</p>

## Contents

- [Why](#why)
- [What you type](#what-you-type)
- [How it works](#how-it-works)
- [Facts, not annotations](#facts-not-annotations)
- [Lint that fixes](#lint-that-fixes)
- [Writing a plugin](#writing-a-plugin)
- [Repository layout](#repository-layout)
- [Roadmap](#roadmap)

## Why

Today every generator in the project is its own `protoc` plugin. Each one parses
the same files again, builds its own model, defines its own options, and ships
on its own schedule. kiln replaces that with one compiler.

| Today | With kiln |
| --- | --- |
| One process per plugin, each decoding the request again | One process, one parse |
| Five unrelated models; plugins re-read raw descriptors | One API graph every plugin reads |
| 43 custom options, most restating what the API already says | Typed facts derived from the AIP shape |
| The AIP linter is a separate tool that only reports | Lint is a compiler pass, and it carries fixes |
| Plugins only in Go | Plugins in any language over a serialized IR |
| A config file per plugin | No config needed; one optional `kiln.yaml` for overrides |

## What you type

```console
$ kiln                            # check: errors and AIP lint, rustc-style
$ kiln --fix                      # apply the fixes that are safe
$ kiln --emit=store,mcp,cli       # run plugins; no config file needed
$ kiln --emit=go=gen,go-grpc=gen  # run the official protoc-gen-go and protoc-gen-go-grpc
$ kiln --emit=ir                  # see exactly what kiln understood
$ kiln --explain=aip.read_only@acme.library.v1.LibraryService.GetBook
$ kiln --against=main             # what this change breaks
```

It is one command, in the manner of `rustc`: protos go in, and flags say what
comes out. Only what is not a compile gets a subcommand: `kiln serve` (a mock of the API), `kiln lsp` (the
editor) and `kiln new` (scaffold a plugin or a runtime).

kiln runs with zero configuration. It finds protos through `buf.yaml` or the
working directory, reads Go paths from `go.mod`, and runs every lint rule at its
default level. `kiln.yaml` is optional and holds only overrides.

## How it works

kiln is built the way LLVM is: front ends, an intermediate representation in
levels, passes over it, and back ends. Descriptors are the first level. They
are kept for the official generators, which need them as input; kiln's own
plugins never read them.

<p align="center">
  <img src="docs/assets/levels.svg" alt="The four IR levels and what is produced from each." width="900">
</p>

| Level | What it holds | Who reads it |
| --- | --- | --- |
| **L0** | Descriptors with source positions | The L1 builder, `protoc` plugins, the wire-compatibility check |
| **L1** | The API graph: resources, methods, fields, patterns, standard options decoded | Lint, facts, simple plugins |
| **L2** | Dialects, one per feature: schema, service, agent, client, event, wire | Plugin templates, SQL and other declarative outputs |
| **L3** | An optional code model for printers shared across plugins and languages | Language back ends |

The IR has a text form for people and tests, a JSON form with a published
schema, and a binary form for plugins and caching.

## Facts, not annotations

A plugin never reads an option. It asks a typed question, and kiln answers it
from the first place that has an answer.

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
the step that produced it, and the rule id.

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

For programs, `--error-format=json` prints the linter's own JSON and
`--error-format=sarif` what code scanning reads, both to stderr.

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

## Writing a plugin

A plugin is templates plus the facts it needs. The model, the template
function library, file naming, formatting, tests and error reporting come from
kiln.

<p align="center">
  <img src="docs/assets/plugin.svg" alt="How kiln and a plugin talk: describe, generate, return files." width="820">
</p>

```go
package main

import (
	"embed"

	"github.com/the-protobuf-project/kiln"
)

//go:embed target/cli/go/*.tpl
var cliGo embed.FS

func main() {
	kiln.Main(kiln.Plugin{
		Name: "cli",
		Targets: []kiln.Target{
			{Name: "cli", Lang: "go", Each: kiln.PerResource, Templates: cliGo, Data: commands},
		},
	})
}
```

```text
cli/
  plugin.go              kiln.Main: name, facts, targets
  facts.go               the facts this plugin derives
  target/
    cli/go/              command.go.tpl, root.go.tpl
    cli/rust/            add a folder to add a language
  testdata/              library.proto and golden output
```

Plugins run in process when they are written in Go and compiled into kiln, or
as a separate executable in any language. The same Go plugin also builds as a
`protoc-gen-*` binary, so `buf` and `protoc` users keep working.

## Repository layout

The compiler's stages are under `compiler/`. What sits beside it is for people
outside the compiler.

```text
cmd/kiln/            the command line
compiler/
  source/ diag/      files and positions; diagnostics and how they print
  frontend/proto/    .proto files to descriptors
  ir/                the API graph; ir/build makes it, ir/text prints and parses it
  fact/ aip/         typed facts; the standard AIP ones
  config/ overlay/   the optional kiln.yaml
  lint/              the AIP rules, kiln's own, and the edits that fix them
  fix/               applies fixes, checked
  driver/            runs the stages in order
plugin/protoc/       runs protoc-gen-* programs
internal/repocheck/  the rules below, as a test
```

Packages are layered, and a package imports only from layers below it. The order
is in `internal/repocheck/layers.go`. Still to come: `compiler/dialect`,
`lang` (one description per language) and the root package, which holds the few
names a plugin author needs.

Three rules are enforced by a test, not by review: no Go file is longer than
200 lines, no directory is more than three levels deep, and every exported
name has a doc comment.

## Roadmap

| | Delivers | You can run |
| --- | --- | --- |
| M1 | Sources, diagnostics, the API graph, the proto front end, text IR | `kiln --emit=ir` |
| M2 | Facts, the AIP catalogue, optional config, overlay | `kiln --explain` |
| M3 | Lint driver, the upstream AIP rules, native rules with fixes | `kiln --fix` |
| M4 | Plugin SDK, protoc shim, caches; http and streams migrated; the CLI generator | `kiln --emit=http,streams,cli` |
| M5 | Dialects; store, service and mcp migrated; breaking-change checks | `kiln --against` |
| M6 | Intents (Dart, Swift, Kotlin), embedded C and C++, Rust and TypeScript SDKs | `kiln lsp` |
| M7 | On-site deployment bundle, client SDKs, OpenAPI and GraphQL front ends | `kiln --emit=bundle` |

## License

Not yet chosen for this repository. The other repositories in The Protobuf
Project use Apache-2.0.
