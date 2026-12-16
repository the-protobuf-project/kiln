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
}
```

The graph and the facts cover every file of the request's `proto_file`, not
only those of `file_to_generate`, so a plugin can follow a type into a file
that is only imported. A plugin that does not know a format named in
`ir_format` or `facts_format` should stop with an error and not guess.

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

1. Write the request's `proto_file` as a `FileDescriptorSet`, with each file
   of `source_file_descriptors` in place of the one of the same name, to a
   file ending in `.binpb`.
2. Run `kiln --emit=plugin-context=OUT IN.binpb` in the working directory, so
   that `kiln.yaml` there applies as it does under kiln.
3. Decode `OUT` as a `Context`.

The Go helper does this (see below). It finds kiln in the `KILN` environment
variable, or else on `PATH`. When kiln is not installed, it fails with a
message that says how to install it. Running kiln does not put kiln's licence
on the plugin; importing kiln's Go packages would.

The graph is the same as under kiln, with three gaps, because a descriptor set
has no source text: there are no spans, facts have no `at`, and the comments of
files that are only imported are missing, as `protoc` sends source code info
only for the files to generate. A plugin that writes the same output under
both does not use them for its output.

## Descriptor sets as input

Any file that ends in `.binpb` or `.pb` is read as an encoded
`FileDescriptorSet`, such as `kiln --emit=descriptors`, `buf build -o` and
`protoc --include_imports --descriptor_set_out` write:

```console
$ kiln api.binpb --emit=ir
```

Nothing is parsed. The descriptors become the same graph and facts as the
protos they were made from, and they are linted. A set must hold every file
that its files import. The files that no other file of the inputs imports are
the ones asked for; the rest are only imported. There is no source text, so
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

The Go helper claims both, and the editions from proto2 to 2024 unless the
plugin says otherwise. So a plugin built on it runs on edition files under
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

It never imports the rest of kiln; a test of the repository holds it to that.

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
`plugin.Options{MaximumEdition: ...}.Run` narrows the editions.

## Versions

Within `kiln.plugin.v1`, fields are only added. The graph and the facts have
versions of their own, in `ir_format` and `facts_format`. A change that is not
an addition makes a new version, `kiln.plugin.v2` or `kiln.ir.v2`, with a
new Go package beside the old one.

## Regenerating the Go code

The Go code of `plugin.proto` is generated with the `protoc-gen-go` of the
version that `abi/go/go.mod` requires, so it matches the runtime that plugins
get. CI checks that it is current. From `abi/go`:

```console
$ go build -o /tmp/protoc-gen-go google.golang.org/protobuf/cmd/protoc-gen-go
$ protoc -I ../proto --plugin=protoc-gen-go=/tmp/protoc-gen-go --go_out=. \
    --go_opt=module=github.com/the-protobuf-project/kiln/abi/go kiln/plugin/v1/plugin.proto
```
