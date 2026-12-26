# The plugin contract

A kiln plugin is an ordinary protoc plugin: a program named `protoc-gen-NAME`
that reads a `google.protobuf.compiler.CodeGeneratorRequest` on stdin and
writes a `CodeGeneratorResponse` on stdout. The same program works under
`protoc`, `buf generate` and kiln:

```console
$ kiln --emit=NAME=gen
$ protoc --NAME_out=gen api.proto
$ buf generate
```

What kiln adds is what it already knows about the files: the
[API graph](ir.md) and the [facts](facts.md). A plugin reads them and need not
work out from descriptors what a resource or a standard method is. Those rules
live only in kiln.

The contract is [`abi/proto/kiln/plugin/v1/plugin.proto`](../abi/proto/kiln/plugin/v1/plugin.proto).
Everything under `abi/` is under the Apache License 2.0, so a plugin that uses
it can have any licence.

## Under kiln

kiln runs the plugins of `--emit` in the order given, and writes their files
once all have succeeded. A plugin can answer with an insertion point, as
under `protoc`: its content goes into the file of that name that a plugin
before it wrote into the same output directory, above the line that holds
`@@protoc_insertion_point(NAME)`, with that line's indentation.
protoc-gen-tonic does this with the file of protoc-gen-prost, so
`--emit=prost=out --emit=tonic=out` works as it does with `protoc`. When no
plugin before it wrote the file, or the file has no such point, the run fails
with `kiln::generator-failed` and says which. In `kiln plugin test` a plugin
can insert only into a file of its own.

kiln sends the usual request, as `protoc` would, and attaches a
`kiln.plugin.v1.Context` to it:

```proto
message Context {
  string kiln_version = 1;        // such as "0.4.0"
  string ir_format = 2;           // "kiln.ir.v1"
  bytes ir = 3;                   // the graph, as --emit=ir-json --deps writes it
  string facts_format = 4;        // "kiln.facts.v1"
  bytes facts = 5;                // the facts, as --emit=facts --deps writes them
  repeated File files = 6;        // the edition of each file
}

message File {
  string path = 1;
  google.protobuf.Edition edition = 2;  // EDITION_PROTO2, EDITION_PROTO3, EDITION_2023, ...
  Range ir = 3;                         // where the file's graph is in ir
  repeated Range facts = 4;             // where the facts of its nodes are in facts
}

message Range {
  uint64 offset = 1;
  uint64 length = 2;
}
```

The graph and the facts cover every file of the request's `proto_file`, not
only those of `file_to_generate`, so a plugin can follow a type into a file
that is only imported. A plugin that does not know a format named in
`ir_format` or `facts_format` should stop with an error and not guess.

Most plugins read only the files they generate, and the files they import are
most of the bytes: for two small API packages that import googleapis, 89% of
the graph. So each `File` says where its part is. `ir` is the bytes of the
file's object in the graph's `"files"`, which decode alone as a `File` of
`kiln.ir.v1`. Each range of `facts` holds whole objects of the facts'
`"nodes"`, with the commas between them, so `"[" + bytes + "]"` decodes as
the facts of the nodes declared in the file. The helpers decode a file at a
time this way (`IRFile` and `FactsFile` in Go, `ir_file` and `facts_file`
in Rust, `kiln_ir_file` and `kiln_facts_file` in C). A Context from a kiln
older than these fields has no ranges; the Go and Rust helpers then decode
the whole graph and facts and give the same result.

### Where the Context travels

The Context is field **536870911** of the request. That field is not part of
`CodeGeneratorRequest`, so a plugin that does not know kiln, such as
`protoc-gen-go`, skips it as an unknown field and writes what it always
writes. A test checks that `protoc-gen-go` writes the same code with the
Context as without it.

536870911 is the largest field number protobuf allows. Fields are added to
`CodeGeneratorRequest` from 1 upwards; it has five today, and the message has
no room for extensions. So no future field can take this number.

An encoded message is a list of fields, and two encoded messages one after the
other are one message. kiln writes the request and then a
`kiln.plugin.v1.Attachment`, which has only that field:

```proto
message Attachment {
  Context kiln_context = 536870911;
}
```

A plugin in any language decodes stdin twice: as a `CodeGeneratorRequest`,
and as an `Attachment`. When `kiln_context` is set, kiln runs the plugin.

## Under protoc and buf

Nothing is attached. A plugin that wants the graph runs kiln on the request's
descriptors:

1. Encode the request's `proto_file` as a `FileDescriptorSet`, with each
   file of `source_file_descriptors` in place of the one of the same name.
2. Run `kiln --emit=plugin-context -` in the working directory, so that
   `kiln.yaml` there applies as it does under kiln, with the set on stdin.
   kiln writes the Context to stdout and its problems to stderr.
3. Decode stdout as a `Context`.

No file is written. A kiln older than stdin input takes `-` for a proto
that is not there: it fails with `error[proto::input]` at `-` and writes
nothing to stdout. The helpers then write the set to a temporary file ending
in `.binpb`, run `kiln --emit=plugin-context=OUT IN.binpb` and read `OUT`,
as they did before.

The Go, Rust and C helpers do this (see below). They find kiln in the `KILN`
environment variable, or else on `PATH`. kiln sets `KILN` to itself for the
plugins it runs, unless the caller set it, so a plugin that runs kiln under
`kiln --emit=NAME` finds the kiln that runs it, also when kiln is not on
`PATH`. When kiln is not installed, it fails with a
message that says how to install it. Running kiln does not put kiln's licence
on the plugin; importing kiln's Go packages would.

### What it costs, and the cache

Under protoc and buf, every run of the plugin runs kiln once more, which
compiles and lints the request's files again and makes the graph and the
facts. For two small API packages that import googleapis (29 files, a
descriptor set of 240 KB) that is about 35 ms, and `buf generate` with
`strategy: directory` runs the plugin once for each directory.
`kiln --emit=NAME=DIR` compiles once and sends the Context with the request,
so it has no such cost. `go run ./cmd/pluginbench` measures each way on
those packages (see `cmd/pluginbench`).

So the helpers keep each Context that kiln makes in a cache, and a run on the
same files reads it instead of running kiln:

- It is `kiln/plugin-context` in the user's cache directory: `~/Library/Caches`
  on macOS, `$XDG_CACHE_HOME` or `~/.cache` elsewhere.
  `KILN_PLUGIN_CACHE=DIR` keeps it in DIR, and `KILN_PLUGIN_CACHE=off` turns
  it off.
- An entry is kept under everything the Context depends on: the descriptor
  set, the kiln program (its path, size and time of change, so a new kiln
  misses), and the bytes of `kiln.yaml` in the working directory. The file is
  named by the FNV-1a hash of that key and holds the whole key, so an entry
  whose key differs is never used.
- An entry is written to a temporary file in the directory and renamed into
  place, so a reader, such as another plugin that `buf` runs at the same
  time, sees a whole entry or none. Each ends in a hash of its bytes; an entry
  that does not match it, or a Context that does not decode, is removed and
  kiln runs again.
- It holds at most 256 MiB. After a write, the entries used longest ago are
  removed until it fits, and so are temporary files older than an hour.
- A failure of the cache, such as a directory that cannot be written, is never
  an error of the plugin. A run where kiln fails is not kept.

The Go, Rust and C helpers read and write the same entries, byte for byte
(`abi/testdata/cache`), so plugins in all three share one cache.

### The lint store

Every run of kiln that compiles also lints, whatever it emits, and lint is
most of the time of a large API. kiln has no flag that skips it: a rule is
never turned off to save time. So that a tool that lints first and emits after
does not pay twice, kiln keeps the problems that the rules found, and a run
on the same files reports them again and does not run the rules again.

```console
$ kiln -D warnings                       # lints, and keeps what it found
$ kiln --emit=descriptors=api.binpb      # reports the same, runs no rule
$ kiln -D warnings --emit=descriptors=api.binpb   # lint and emit in one run
```

The last line is the one-call way. With `-D warnings` a run that reports a
problem fails, and then no file is written, as for any error.

- It is `kiln/lint` in the user's cache directory. `KILN_LINT_CACHE=DIR`
  keeps it in DIR, and `KILN_LINT_CACHE=off` turns it off. Off does not skip
  lint: the rules run on every call. The store is on by default.
- One entry holds one whole run, because a rule may read across files. It is
  kept under everything the problems depend on: the kiln program (its path,
  size and time of change, so a new kiln misses), the level of every rule after
  `kiln.yaml` and `-D` are applied, the bytes of `kiln.yaml`, the edition,
  the import paths and the files asked for, in order, and the path and text
  of every file that was read, which includes the imports and text that came
  on stdin. For a descriptor set it is the descriptors. The key is a SHA-256
  hash, and the entry holds it again, so an entry for another key is never used.
- What is kept is what the rules reported, before `-D warnings` makes warnings
  errors, so one entry serves a run with and without it. A hit reports the same
  problems in the same order, so the output of `--error-format=human`, `json`
  and `sarif` and the exit code are the same as without the store. Settings
  that cannot be used are checked on every run and never kept.
- An entry is written to a temporary file in the directory and renamed into
  place. Each ends in a hash of its bytes; an entry that does not match it, or
  does not decode, is removed and the rules run.
- It holds at most 256 MiB. After a write, the entries used longest ago are
  removed until it fits, and so are temporary files older than an hour.
- A failure of the store, such as a directory that cannot be written, is never
  an error. A run where a rule failed (`kiln::lint::rule-failed`) is not kept.
- The loop of `kiln --fix` does not use it, and `kiln lsp` keeps its results in
  memory.
  `--against` is not affected.

The graph is the same as under kiln, with two gaps, because a descriptor set
has no source text: there are no spans, and facts have no `at`. A plugin that
writes the same output under both does not use them for its output. Comments
are there for every file whose source code info the request has, and
`protoc` 37 and `buf` 1.76 send it for the files that are only imported
too.

Under kiln, the built-in files (`google/api`, `google/type`, `google/rpc`,
`google/longrunning`, `google/protobuf`, `buf/validate`) are in the request
without source code info, and the graph has no comments for them. With
`--builtin-comments`, or `builtins: comments: true` in `kiln.yaml`, they have
both, as files from an `-I` directory do. Under `protoc` those files come
from its include directory with their comments, so this is where the
comments of the two can differ: a plugin that writes the comment of
`google.protobuf.Duration` writes it under `protoc`, and under kiln only with
`--builtin-comments`.

## Descriptor sets as input

Any file that ends in `.binpb` or `.pb` is read as an encoded
`FileDescriptorSet`, such as `kiln --emit=descriptors`, `buf build -o` and
`protoc --include_imports --descriptor_set_out` write. The input `-` is one
read from stdin, once; a problem in it names `<stdin>`:

```console
$ kiln api.binpb --emit=ir
$ buf build -o - | kiln - --emit=ir
```

Nothing is parsed. The descriptors become the same graph and facts as the
protos they were made from, and they are linted. A set must hold every file
that its files import. The files that no other file of the inputs imports are
the ones asked for, and so is every file in the package of one of them; the
rest, such as `google/api`, are only imported. There is no source text, so
the graph has no spans, a problem names only its file, and `--fix` refuses to
run.

## Editions

A plugin says which editions it understands in its response:
`supported_features` with `FEATURE_SUPPORTS_EDITIONS`, and
`minimum_edition` and `maximum_edition`. kiln reads them as `protoc` does.
When a file to generate is in an edition outside the range, kiln writes nothing
and says which file, which edition, and what the plugin supports:

```text
error[kiln::generator-failed]: protoc-gen-NAME supports the editions from EDITION_PROTO2 to EDITION_2023, and api.proto is in EDITION_2024
```

A plugin that does not claim editions support cannot run on a file in an
edition, and one that does not claim `FEATURE_PROTO3_OPTIONAL` cannot run on a
file with a proto3 `optional` field.

The Go, Rust and C helpers claim both, and the editions from proto2 to 2024
unless the plugin says otherwise. So a plugin built on it runs on edition files under
`protoc` and `buf` too. The Context says the edition of each file, and so does
the graph (`syntax` and `edition` of a file), so a plugin can choose by edition
without reading descriptors.

`plugin.proto` itself is written in edition 2023. It moves to edition 2024 once
a stable release of `google.golang.org/protobuf` generates code for it; today
only a release candidate does, and every plugin would then need that candidate.

## Writing a plugin in Go

The Go module `github.com/the-protobuf-project/kiln/abi/go` has:

| Package | What it holds |
| --- | --- |
| `plugin` | The entry point: `plugin.Run` reads the request, gives a `Gen`, and writes the response |
| `irv1` | The Go types of `kiln.ir.v1`, which kiln itself writes the graph with |
| `factsv1` | The Go types of `kiln.facts.v1`, which kiln itself writes the facts with |
| `pluginv1` | The Go code of `plugin.proto` |
| `plugintest` | Runs a generator in a Go test, on the request that kiln makes |
| `golden` | Compares output with golden files in a Go test, and rewrites them with `-update` |
| `naming`, `header`, `templates` | Identifiers and case, the header of a generated file, embedded templates |
| `gonames` | The Go names of protoc-gen-go: import paths, packages and identifiers |
| `httprule` | The path templates of `google.api.http`: parsing, matching, conflicts and order |
| `scaffold` | The files that `kiln plugin new` writes |

The Context that kiln sends covers the files kiln saw. A plugin that adds
files to its request, such as those of a reference image, gets their graph
and facts from `plugin.NewGen(req)`: a `Gen` for the changed request, which
has kiln make a Context from its files, as under `protoc`. A plugin that
hands its request to another program sends `plugin.StripContext(req)`, the
request as `protoc` sends it, with no Context and every other field.

It never imports the rest of kiln; a test of the repository holds it to that.
Its `go.mod` asks for Go 1.27, where it decodes the graph and the facts with
`encoding/json/v2`, which is about twice as fast as `encoding/json` for them.
Where the toolchain has no `encoding/json/v2` it decodes with
`encoding/json`, with the same result: under `GOEXPERIMENT=nojsonv2`, and
under Bazel with an older Go SDK. Bazel does not read `go.mod` for the SDK:
it takes the one the root module declares, or the default of rules_go, so
`@tpp_kiln.abi//go/...` builds with either.

```go
package main

import "github.com/the-protobuf-project/kiln/abi/go/plugin"

func main() {
	plugin.Run(func(g *plugin.Gen) error {
		graph, err := g.IR() // attached by kiln, or made by running kiln
		if err != nil {
			return err
		}
		facts, err := g.Facts()
		if err != nil {
			return err
		}
		index := facts.Index()
		for _, fd := range g.Generate {
			f := graph.File(fd.Path())
			// f.Messages, f.Services, index[...].Facts["aip.read_only"], ...
			g.Write(f.Name+".txt", []byte("..."))
		}
		return nil
	})
}
```

`Gen` also has the request, the linked descriptors (`Files`, `Generate`),
the parameters (`Param`, `Params`), the edition of a file (`Edition`), and
whether kiln attached the Context (`Attached`). The graph and the facts are
read only when asked for, so a plugin that does not ask needs no kiln.
`IRFile` and `FactsFile` decode one file's graph and facts alone, from the
ranges of the Context, which costs a fraction of `IR` and `Facts` when the
files to generate import much more than they are; `kiln plugin new` writes a
generator that uses them. What they and `IR` and `Facts` return may share
memory, so a plugin does not change it.
`plugin.Options{MaximumEdition: ...}.Run` narrows the editions, and
`plugin.Options{NoEditions: true}` says the plugin supports none: the
response then has neither `FEATURE_SUPPORTS_EDITIONS` nor a range, as that
of a plugin written before editions, and `protoc` and kiln refuse a file of
an edition in their words for such a plugin.

`plugin.Options{MinimumKiln: "0.5.0"}` says which kiln the plugin needs: the
first one that sends every member of the graph and facts it reads. kiln adds
members to `kiln.ir.v1` and `kiln.facts.v1` without changing the format, so
an older kiln sends the format the plugin reads, without them, and the
plugin would read them as empty. With `MinimumKiln` set, the Context of an
older kiln is an error that names both versions and how to install a newer
kiln, from `Context`, `IR`, `Facts` and the others. A Context with no
version, as `kiln plugin test` makes, passes, and so does one from a kiln
built from a checkout, whose version is `0.0.0-dev`. `Options.NewGen` checks it too, and
`plugin.CheckKiln(version, minimum)` is the check alone. The version that
added each member is in the release notes.

A plugin that writes one name twice fails the run in its own words. A plugin
ported from protogen, which hands both files back and leaves the name to the
host (`protoc` fails the run, buf warns and keeps the first), sets
`plugin.Options{KeepDuplicates: true}` to keep that behaviour.

`Options.Serve` is `Run` on other streams. An error of the generator goes
into the response's `error` and `Serve` returns nil, so a test that calls it
decodes the response to see a failure; `plugintest` does that for you.

## Writing a plugin in Rust

The crate `kiln-abi`, in `abi/rust`, gives a Rust plugin the same as `abi/go`
gives a Go plugin. Its modules are `plugin`, `irv1`, `factsv1`, `pluginv1`
(with `google`, the messages of `descriptor.proto` and of protoc's
`plugin.proto`), `plugintest`, `golden`, `naming`, `gonames`, `httprule`
and `header`.

```rust
use kiln_abi::plugin::{self, Gen, GenResult};

fn generate(g: &Gen) -> GenResult {
    let graph = g.ir()?; // attached by kiln, or made by running kiln
    let facts = g.facts()?;
    let index = facts.index();
    for fd in g.files_to_generate() {
        let f = graph.file(fd.name()).ok_or("no graph of the file")?;
        // f.messages, f.services, index[...].facts["aip.read_only"], ...
        g.write(format!("{}.txt", f.node.name), "...");
    }
    Ok(())
}

fn main() {
    plugin::run(generate);
}
```

It behaves as the Go module does, error messages included, and tests hold
the two to that: they share the cases in `abi/testdata` (naming, headers,
kiln's output in `kiln.ir.v1` and `kiln.facts.v1`), and the Rust code reads
the request that the Go code encodes and writes the same response, byte for
byte. `Gen` has `request`, `files`, `files_to_generate`, `param`,
`params`, `edition`, `compiler` and `attached`, and `ir_file` and
`facts_file`, which decode one file as `IRFile` and `FactsFile` do in Go.
A `File` of `pluginv1` built in Rust code needs `..Default::default()`, as
the message grows fields within v1;
`plugin::Options { maximum_edition: ..., ..Default::default() }.run` narrows
the editions, and `no_editions: true` says the plugin supports none, as
`NoEditions` does in Go, `minimum_kiln: "0.5.0"` is `MinimumKiln` and
`keep_duplicates: true` is `KeepDuplicates`.
`plugin::new_gen(req)`, `Options::new_gen`, `plugin::strip_context(req)` and
`plugin::check_kiln` are `NewGen`, `Options.NewGen`, `StripContext` and
`CheckKiln`.

The messages are prost types. The crate depends on `prost`, `serde` and
`serde_json` only, and re-exports `prost`. It has no template engine: Rust's
`write!` into a `String` does what the Go templates do, with no dependency.

Why prost: of the Rust code generators for protobuf, none reads edition 2023
correctly and is ready to use. `prost-build` refuses `syntax = "editions"`;
`protobuf-codegen` (rust-protobuf 3) reads it but ignores features, so a field
with implicit presence becomes an `Option`; Google's own Rust protobuf gets
editions right but needs a C kernel built by `cc` and a `protoc` of exactly
its version, and is not at 1.0. So `descriptor.proto` and protoc's
`plugin.proto`, which are proto2, are generated by `prost-build` and checked
in (`abi/rust/src/pb`), and the few messages of `kiln.plugin.v1` are written
by hand with prost's derive, following the edition 2023 rules: a field with
implicit presence is a plain value, one with explicit presence an `Option`.
The shared tests prove the encoding is the same as Go's.

## Writing a plugin in C

`abi/c` is the contract as a C library, `kiln_abi`, with one header,
[`kiln/abi.h`](../abi/c/include/kiln/abi.h). It works from C11 and C++, and
does what `abi/go/plugin` does: it reads the request, gives the files to
generate, the parameters, the edition of each file and the raw descriptors,
and collects the files the plugin writes into the response. Under `protoc` or
`buf` it runs kiln to get the Context, as the Go helper does, and says the
same when that fails. It also has the header of a generated file and the
naming helpers of `abi/go`, which give the same bytes; both are tested on the
same vectors, in `abi/testdata`.

```c
#include "kiln/abi.h"

static int generate(kiln_plugin *p, void *user_data) {
  const uint8_t *graph;
  size_t len;
  if (kiln_ir(p, &graph, &len) != KILN_OK) return 1; /* the reason is in the response */
  for (size_t i = 0; i < kiln_file_to_generate_count(p); i++) {
    /* read the graph with your JSON parser, then: */
    kiln_write(p, "out.txt", (const uint8_t *)"...", 3);
  }
  return 0;
}

int main(void) { return kiln_run(generate, NULL); }
```

The graph and the facts come as JSON bytes, as kiln wrote them. The library
has no JSON parser, so a plugin uses the one its project already has; a new
plugin gets a small one, `src/json.c`. The descriptors come as serialized
`FileDescriptorProto`s, for any protobuf runtime to parse. `kiln_ir_file`
and `kiln_facts_file` (since 1.1) give one file's part as JSON of the same
formats; as the library cannot cut JSON without the ranges, they return
`KILN_ERR_UNSUPPORTED` for a Context of a kiln older than them, where the
plugin reads `kiln_ir` and `kiln_facts` instead.

Since 1.2 the library has the rest of what the Go module and the crate give
a plugin, in their behaviour and their words: `kiln_set_no_editions` is
`NoEditions`, `kiln_strip_context` is `StripContext` (a plugin that adds
files makes a new `kiln_plugin` from the changed request, as `NewGen`
does), `kiln_naming_go_pb_name` is the case of protoc-gen-go, and
`kiln_route_*` and `kiln_gonames_*` are `httprule` and `gonames` (see
below). Only the Go and Rust test helpers, `plugintest` and `golden`, have
no C form: a C plugin is tested as a program, with `kiln plugin test` and
its golden files.

Since 1.3, `kiln_set_minimum_kiln` is `MinimumKiln`: the Context of an
older kiln fails to load with `KILN_ERR_OLD_KILN` and the words of Go in
`kiln_last_error`. `kiln_check_kiln` is `CheckKiln`, and
`kiln_set_keep_duplicates` is `KeepDuplicates`.

The promise of the ABI, in the header: within major version 1, functions and
enum values are only added, never removed or changed, so a plugin built
against 1.x runs with any later 1.y library. No struct is part of the
interface; the handles are opaque. Every symbol starts with `kiln_` or
`KILN_`, and the shared library exports nothing else. `KILN_ABI_VERSION` is
the version of the header and `kiln_abi_version()` that of the library. A
pointer that a function returns belongs to its handle, unless the function
says the caller frees it with `kiln_free`. A function that fails returns a
`kiln_status`, and `kiln_last_error` says why.

It is built on upb, protobuf's C runtime, at the version of protobuf that
kiln uses (37.0):

- With Bazel: `bazel_dep(name = "tpp_kiln.abi", version = ...)` and
  `deps = ["@tpp_kiln.abi//c:kiln_abi"]`. `//c:kiln_abi_headers` is the
  header alone, and `//c:kiln_abi_shared` the shared library.
- With CMake: `add_subdirectory` or `FetchContent` of `abi/c` (the release's
  `kiln-abi-X.Y.Z.tar.gz`, `SOURCE_SUBDIR c`), then link `kiln_abi`. It uses
  an installed protobuf 37.0 when it finds one, or else builds upb from
  protobuf's source; `-DKILN_ABI_UPB=SYSTEM` or `FETCH` chooses. It installs
  a static and a shared library, the header and `kiln_abi.pc` for
  pkg-config.

On Windows the library cannot yet run kiln itself (and is not yet tested
there): under
`protoc` there, `kiln_ir` and `kiln_facts` return `KILN_ERR_UNSUPPORTED`.
Under kiln they work everywhere, but for a plugin made from a request that
`kiln_strip_context` stripped, which has no Context to read: there it is
`KILN_ERR_UNSUPPORTED` on Windows too.

## Starting a plugin

`kiln plugin new NAME [DIR]` writes a plugin `protoc-gen-NAME` into `DIR`
(by default `protoc-gen-NAME`): in Go, with `--lang=rust` in Rust, or with
`--lang=c` in C. For Go
it runs `go mod tidy` there. It builds and passes `kiln plugin test` at
once:

```console
$ kiln plugin new docs --module=github.com/acme/protoc-gen-docs
$ cd protoc-gen-docs
$ kiln plugin test
ok    library
```

```text
main.go            the entry point; sets up the header of generated files
generate.go        an example generator: a text file for each proto
templates/         its layout, as text/template files
generate_test.go   runs each test case as a Go test
testdata/library/  the test case: proto/, params and golden/
go.mod, README.md, .github/workflows/ci.yaml, .gitignore, .gitattributes
```

A Rust plugin has the same test case, and:

```text
src/main.rs        the entry point; sets up the header of generated files
src/generate.rs    an example generator: a text file for each proto
src/tests.rs       runs each test case as a Rust test
Cargo.toml, README.md, .github/workflows/ci.yaml, .gitignore, .gitattributes
```

The case `library` has a proto2 file, a proto3 file, an edition 2023 file and
an edition 2024 file, so a new plugin is tested on each from the start.

The header names the plugin with `header.SetTool` and gives the module as
its last line with `header.SetProject`, in an `init` function, so that it is
the same in a Go test, where the program is the test binary.

The line under `versions:` that names the compiler comes from
`Gen.Compiler`: `kiln v0.4.0` when kiln runs the plugin, and
`protoc v6.31.1` when `protoc` or `buf` runs it, as `protoc-gen-go` writes
it. kiln leaves the request's `compiler_version` empty, because plugins print
it as the version of `protoc`; its own version is the Context's
`kiln_version`. The requests of `kiln plugin test` and `plugintest` name no
version, so in golden files the line is `protoc (unknown)` under kiln and
`protoc` alike, and it does not change with kiln's version.

A plugin that hands its request on to `protoc-gen-go`, or to
`compiler/protogen`, gets that program's header: `protoc (unknown)` under
kiln and under buf, which leave `compiler_version` empty too, and
`protoc v7.37.0` under `protoc`. kiln names no version to put there, because
any would claim a `protoc` that did not run. For output that is the same
under every driver, clear the field before handing the request on, which
gives `(unknown)` everywhere; to match `protoc`, set it to the version of
the `protoc` your project pins.

A C plugin has the same test case, on the C library:

```text
src/main.c, src/generate.c   the entry point and an example generator
src/json.c                   a small JSON reader, for the graph and the facts
tests/generate_test.c        a test of the generator
testdata/library/            the same test case as a Go plugin's
CMakeLists.txt               fetches the C library of kiln's release
MODULE.bazel, BUILD.bazel    the same with Bazel, on tpp_kiln.abi
README.md, .github/workflows/ci.yaml, .bazelversion, .gitignore, .gitattributes
```

With `--abi=DIR`, the CMake and Bazel files use the `abi` of that checkout
instead of the release.

The files come from the `scaffold` package of `abi/go`, so they are under the
Apache License, and the plugin can have any licence. The plugin requires the
`abi/go` or the `kiln-abi` crate of the same version as kiln. A kiln built
from source has no version: give it `--abi=DIR`, the `abi/go` or `abi/rust`
directory of its checkout. `go.mod` then gets a `replace` directive to it,
and `Cargo.toml` a path dependency.

## Routing by google.api.http

The graph gives each HTTP rule as a verb, a path and the variables of the
path. A plugin that builds a route table needs more: whether two paths can
match the same request, and which of them wins. The package `httprule` of
`abi/go` answers that, so plugins need not each carry a copy and drift:

```go
t, err := httprule.Parse(rule.Path) // a *SyntaxError names the position
if err != nil {
	return err
}
route, err := httprule.Compile(t) // segments and captures, ready to match
if err != nil {
	return err
}
route.HTTPMethod, route.Source = rule.Verb, method.Name
routes = append(routes, route)
// ... and after the last rule:
for _, c := range httprule.Conflicts(routes) {
	return c // two routes match c.Example, and neither is more specific
}
httprule.SortBySpecificity(routes) // the order every runtime matches in
```

| Function | Gives |
| --- | --- |
| `Parse`, `Compile`, `MustCompile` | A template as segments (literal, `*`, `**`, variable, `:verb`), then as a route |
| `Overlaps`, `Compare` | Whether two routes can match one request, and which is more specific |
| `Conflicts`, `Shadowed` | The pairs that cannot be told apart, and the routes that an earlier one always wins over |
| `SortBySpecificity` | The order to match in |
| `Route.Match`, `DecodeSegment` | The captures of a path, percent-decoded, but for `%2F`, which stays as written |
| `Route.MatchPath` | The captures of a path as written, not decoded |

Under `protoc` and buf kiln's lint does not run, so the plugin is the one
place that can refuse a conflict.

The crate `kiln-abi` has the same in its module `httprule` (`parse`,
`compile`, `Route::match_decoded` and `match_path`, `overlaps`,
`compare`, `conflicts`, `shadowed`, `sort_by_specificity`,
`decode_segment`), and the C library since 1.2 as `kiln_route_parse`,
`kiln_route_match`, `kiln_route_overlaps`, `kiln_route_compare`,
`kiln_routes_conflicts`, `kiln_routes_shadowed`, `kiln_routes_sort` and
`kiln_decode_segment`. The three give the same answers, refusals included:
their tests read the cases of `abi/testdata/httprule.json`, which the Go
code writes (`go test ./httprule -update` in `abi/go`).

## Naming what protoc-gen-go writes

A Go plugin whose output uses the types of protoc-gen-go needs its exact
names. The package `gonames` of `abi/go` gives them, so the plugin need not
link `google.golang.org/protobuf/compiler/protogen` for that:

```go
names, err := gonames.New(g.Request)
if err != nil {
	return err
}
file, _ := names.File(fd.Path()) // ImportPath, PackageName, FilenamePrefix
book := names.Message(md)        // {"example.com/library/v1", "Book"}
field := names.Field(fd)         // "AuthorId"; the getter is "Get" + field
```

`New` reads what protoc-gen-go reads: the `go_package` option of each file,
and the parameters `M<file>=<import path>[;<package>]`, `module=` and
`paths=`. It skips every other parameter. It fails where protoc-gen-go
fails, and with its words, so a plugin that moves from protogen keeps its
error output: a file with no Go import path, an import path with neither a
dot nor a slash, two package names for one import path, a bad value of
`paths`, `annotate_code`, `default_api_level` or `apilevelM<file>`, and
`module=` with `paths=source_relative`. `refusals.json` in
`abi/testdata/gonames` has those texts, from protogen.

| Method | Gives |
| --- | --- |
| `File` | The import path, the package name, the name of the generated file without `.pb.go`, and the descriptor variable |
| `Output` | The name to write a file under, with `module=` taken off |
| `Message`, `Enum` | The Go type, also when nested: `Book_Chapter` |
| `EnumValue`, `EnumValueAlias` | The constant, also under `features.(pb.go).strip_enum_prefix` |
| `Field`, `Oneof` | The struct field, with the underscore of a clash: `Reset_` |
| `OneofWrapper`, `OneofInterface` | The types of a oneof: `Book_Isbn`, `isBook_Kind` |
| `Extension` | The variable: `E_Hint` |
| `Service`, `Method` | The Go name: `LibraryService`, `GetBook` |

`gonames.CamelCase` is the case of protoc-gen-go (`AuthorId`);
`naming.GoName` writes Go's acronyms (`AuthorID`) and is for names that are
the plugin's own. The names are those of protoc-gen-go v1.36: a test compares
each with protogen's, on the request in `abi/testdata/gonames`
(`request.binpb`, and `names.json` with the name of everything in it).

The crate `kiln-abi` has the same in its module `gonames`, tested on the
same names. What is declared is named by its full protobuf name there:
`Names::new(g.raw())?`, then `names.message("library.v1.Book")` and
`names.field("library.v1.Book", "author_id")`. `naming::go_pb_name` is the
case of protoc-gen-go, and `naming::go_name` the one with acronyms.

The C library has it since 1.2: `kiln_gonames_new(kiln_request_raw(...))`,
then `kiln_gonames_file`, `kiln_gonames_output`, and
`kiln_gonames_name(names, KILN_GONAMES_FIELD, "library.v1.Book.author_id",
&wrapper, &import_path)`, which gives a name with the type or variable made
for it; `kiln_gonames_alias` gives the second constant of
`STRIP_ENUM_PREFIX_GENERATE_BOTH`. Its test reads the same `names.json`
and `refusals.json`.

## Testing a plugin

`kiln plugin test [DIR]` builds the plugin in `DIR` (by default `.`) and
runs it on each test case in `DIR/testdata`. It builds with the first that
`DIR` has: a `go.mod` (the go command), a `Cargo.toml` (`cargo build`), a
`CMakeLists.txt` with `add_executable(protoc-gen-NAME ...)` (CMake), a
`BUILD.bazel` with a `cc_binary` named `protoc-gen-NAME` (Bazel). A
directory with none of them is a package of a Go module, built with go:

```text
testdata/
  NAME/        one case
    proto/     the protos; each is a file to generate
    imports/   protos that those import, and that are not generated (optional)
    params     the parameter string, such as "comments=true" (optional)
    golden/    the files the plugin should write
```

For each case it compiles the protos as `kiln --emit=NAME=DIR` would, with
`DIR/kiln.yaml` when there is one, and runs the plugin in `DIR`. A proto in
`proto/` can be a symbolic link to a directory, so that two cases with
different `params` share their protos; links below it are followed too. A
case with no `.proto` file fails, and says so. A proto in
`imports/` is found by its path below that directory, as with
`-I proto -I imports`. It is in the request's `proto_file` when a proto of the
case imports it, and never in `file_to_generate`. Use it for a type that the
plugin reaches through a file it must not write code for. It fails
when:

- the output differs from `golden/`: a file differs, is missing, or is new;
- a second run writes something else, which is most often a map written in
  range order;
- the output under `protoc` differs from the output under kiln.

With `--update` it rewrites `golden/` from the output instead, and still checks
the other two. It prints `ok` or `FAIL` for each case, with the first line
that differs in each file, and exits with 1 when a case fails.

### Under protoc, what can differ

For the `protoc` run, kiln sends the same request with no Context, and the
plugin runs kiln itself, the one `KILN` names or else the running kiln. It
then reads the graph and the facts from descriptors, and two things are
missing, as they are under `protoc` and `buf`: spans, and the `at` of facts.

kiln compares the two outputs whole. A plugin that writes one of the two
writes other code under `protoc` than under kiln, which its users would not
expect; so the test fails, and says why. Use spans and `at` for messages, not
for output.

## Testing in Go

The package `plugintest` gives a Go test the request that kiln sends, by
running `kiln --emit=plugin-request` (it does not import kiln). The test that
`kiln plugin new` writes reads the same cases:

```go
func TestCases(t *testing.T) {
	for _, c := range plugintest.Cases(t, "testdata") {
		t.Run(c.Name, func(t *testing.T) {
			req := plugintest.Request(t, c.Protos, c.Param, c.Imports)
			got := plugintest.Generate(t, options, req, generate)
			golden.Check(t, c.Golden, got)
			golden.Same(t, got, plugintest.Generate(t, options, req, generate))
		})
	}
}
```

`go test -update` rewrites the golden files. `plugintest.Detach` takes the
Context off a request, as `protoc` sends it. kiln must be installed, or `KILN`
must name it.

`kiln --emit=plugin-request=FILE` writes the encoded request with the Context
after it, as kiln sends it to a plugin, with every input as a file to generate
and no parameter.

## Testing in Rust

The modules `plugintest` and `golden` of `kiln-abi` do the same for a Rust
test, and the test that `kiln plugin new --lang=rust` writes reads the same
cases:

```rust
#[test]
fn cases() {
    crate::setup();
    for c in plugintest::cases("testdata") {
        let req = plugintest::request_with(&c.protos, &c.param, &c.imports);
        let got = plugintest::generate(&crate::options(), &req, crate::generate::generate);
        golden::check(&c.golden, &got);
        golden::same(&got, &plugintest::generate(&crate::options(), &req, crate::generate::generate));
    }
}
```

`KILN_UPDATE=1 cargo test` rewrites the golden files. A failure panics, as
`assert!` does.

## Versions

Within `kiln.plugin.v1`, fields are only added. The graph and the facts have
versions of their own, in `ir_format` and `facts_format`. A change that is not
an addition makes a new version, `kiln.plugin.v2` or `kiln.ir.v2`, with a
new Go package beside the old one.

`abi/go` is a Go module of its own in kiln's repository, so its versions are
tags with its directory in front. kiln `v0.4.0` is tagged together with
`abi/go/v0.4.0`, on the same commit (the release workflow adds that tag when
`v0.4.0` is pushed), and a plugin that kiln 0.4.0 writes
requires `github.com/the-protobuf-project/kiln/abi/go v0.4.0`. Without that
tag, `go mod tidy` in a new plugin fails. A change to `abi/go` that is not an
addition needs a new major version, whose module path ends in `/v2`.

The crate `kiln-abi` has the same version as kiln: kiln 0.4.0 goes with
`kiln-abi = "0.4.0"` on crates.io. A change to it that is not an addition
needs a new major version, as Cargo reads versions.

With Bazel, the same release is the module `tpp_kiln.abi` at `0.4.0` in the
Bazel Central Registry: `bazel_dep(name = "tpp_kiln.abi", version = "0.4.0")`.
It holds `abi/`, so it has the proto, the Go packages, the Rust crate
(`@tpp_kiln.abi//rust:kiln_abi`) and the C library
(`@tpp_kiln.abi//c:kiln_abi`); Bazel builds kiln
with the copy beside it, through `local_path_override`.

kiln's own `go.mod` points to `./abi/go` with a `replace` directive, so kiln
is always built with the `abi/go` beside it. The go command refuses
`go install ...@VERSION` for a module with a `replace` directive, so kiln is
installed from a checkout or a release binary, as the CI of a new plugin does.

## Regenerating the Go and Rust code

The Go code of `plugin.proto` is generated with the `protoc-gen-go` of the
version that `abi/go/go.mod` requires, so it matches the runtime that plugins
get. CI checks that it is current. From `abi/go`:

```console
$ go build -o /tmp/protoc-gen-go google.golang.org/protobuf/cmd/protoc-gen-go
$ protoc -I ../proto --plugin=protoc-gen-go=/tmp/protoc-gen-go --go_out=. \
    --go_opt=module=github.com/the-protobuf-project/kiln/abi/go kiln/plugin/v1/plugin.proto
```

The Rust code of `descriptor.proto` and protoc's `plugin.proto`, in
`abi/rust/src/pb`, is generated by `prost-build` from the files that come with
`protoc` 37.0, the version of the protobuf Bazel module. CI checks that it is
current. From `abi/rust/tools/gen`, with that `protoc` on `PATH`:

```console
$ cargo run --locked
```
