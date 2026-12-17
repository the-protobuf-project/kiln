# Writing a plugin

kiln generates no code itself. A kiln plugin is an ordinary `protoc` plugin,
`protoc-gen-NAME`, so it also runs under `protoc` and `buf generate`. What
it gets from kiln is the API graph and the facts, so it need not work out from
descriptors what a resource or a standard method is.

The contract is `abi/proto/kiln/plugin/v1/plugin.proto` in the kiln
repository, under Apache-2.0. A plugin can have any licence. The full text is
`docs/plugins.md` there.

## Start one

```console
$ kiln plugin new docs --module=github.com/acme/protoc-gen-docs   # Go
$ kiln plugin new docs --lang=rust --module=github.com/acme/protoc-gen-docs
$ kiln plugin new docs --lang=c
$ cd protoc-gen-docs
$ kiln plugin test
ok    library
```

A new plugin builds and passes at once. Its test case `library` has a file in
proto2, proto3, edition 2023 and edition 2024.

| Go | Rust | C |
| --- | --- | --- |
| `main.go`: entry point, header | `src/main.rs` | `src/main.c` |
| `generate.go`, `templates/`: the generator | `src/generate.rs` | `src/generate.c`, `src/json.c` |
| `generate_test.go` | `src/tests.rs` | `tests/generate_test.c` |
| `go.mod` | `Cargo.toml` | `CMakeLists.txt`, `MODULE.bazel`, `BUILD.bazel` |

All get `testdata/library/`, `README.md` and `.github/workflows/ci.yaml`.

A kiln built from source has no version. Then pass `--abi=DIR`, the
`abi/go` or `abi/rust` of its checkout.

## Write the generator

Go (`github.com/the-protobuf-project/kiln/abi/go`):

```go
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
		_ = index // index[...].Facts["aip.read_only"]
		g.Write(f.Name+".md", []byte("..."))
	}
	return nil
})
```

Rust (crate `kiln-abi`):

```rust
use kiln_abi::plugin::{self, Gen, GenResult};

fn generate(g: &Gen) -> GenResult {
    let graph = g.ir()?;
    let facts = g.facts()?;
    let index = facts.index();
    for fd in g.files_to_generate() {
        let f = graph.file(fd.name()).ok_or("no graph of the file")?;
        // f.messages, f.services, index[...].facts["aip.read_only"]
        g.write(format!("{}.md", f.node.name), "...");
    }
    Ok(())
}

fn main() { plugin::run(generate); }
```

C (`kiln/abi.h`, library `kiln_abi`): `kiln_run`, `kiln_ir`,
`kiln_facts`, `kiln_file_to_generate_count`, `kiln_write`. The graph and
facts come as JSON bytes; a new C plugin gets a small JSON reader.

Rules for the generator:

- Read the graph and the facts, not raw options. A method's class, its
  resource and whether it reads are facts.
- Write the same bytes every run. Sort map keys. Do not write the time.
- Do not use spans, the `at` of facts, or comments of files that are only
  imported in the output. They are missing under `protoc` and `buf`, so the
  output would differ.
- Check `ir_format` and `facts_format`. Stop with an error on a format you
  do not know.
- Use the `naming` helpers for case changes and `header` for the file
  header, so all plugins agree.

## Test it

```text
testdata/
  NAME/        one case
    proto/     the protos; each is a file to generate
    params     the parameter string (optional)
    golden/    the files the plugin should write
```

```console
$ kiln plugin test            # build, run each case, compare with golden/
$ kiln plugin test --update   # rewrite golden/; review the diff
$ go test ./...               # the same cases as a Go test; -update rewrites
$ KILN_UPDATE=1 cargo test    # the same in Rust
```

`kiln plugin test` fails when the output differs from `golden/`, when two
runs differ (most often a map written in range order), or when the output
under `protoc` differs from the output under kiln. Never edit golden files by
hand; change the generator and run `--update`, then read the diff.

Add a case for each feature: a directory under `testdata/` with `proto/`,
optional `params`, and `golden/` written by `--update`.

## Editions

A plugin says which editions it supports in its response:
`FEATURE_SUPPORTS_EDITIONS`, `minimum_edition`, `maximum_edition`. The
helpers claim proto2 to 2024, and `FEATURE_PROTO3_OPTIONAL`. Narrow it with
`plugin.Options{MaximumEdition: ...}.Run` in Go or
`plugin::Options { maximum_edition: ..., ..Default::default() }.run` in Rust.
kiln refuses to run a plugin on a file outside its range, with
`kiln::generator-failed`. The graph gives each file's `syntax` and
`edition`. See [editions.md](editions.md).

## Under protoc and buf

Nothing is attached there. The helper writes the request's files as a
descriptor set and runs `kiln --emit=plugin-context` on it, in the working
directory, so `kiln.yaml` there applies. It finds kiln in `KILN`, or on
`PATH`. So users of `protoc` and `buf` must install kiln too. Say so in
the README.

```console
$ kiln --emit=docs=gen
$ protoc --docs_out=gen -I . api.proto
$ buf generate          # with plugin: docs in buf.gen.yaml
```

## Publish it

A plugin lives in its own repository and has its own releases. kiln has no
registry.

- Require the `abi/go` module, or the `kiln-abi` crate, of the same
  version as the kiln you test with. Bump them together.
- The CI that `kiln plugin new` writes installs kiln from `KILN_REF` and
  runs the tests and `kiln plugin test`. Pin `KILN_REF` to a release tag.
- Ship binaries named `protoc-gen-NAME` for each platform (GoReleaser for
  Go, `cargo-dist` or a release workflow for Rust), or `go install` for a
  Go plugin. Users put it on `PATH`.
- For Bazel users, a C plugin depends on `@tpp_kiln.abi//c:kiln_abi`; a Rust
  one on `@tpp_kiln.abi//rust:kiln_abi`. See [bazel.md](bazel.md).
- The README says: install kiln, then `kiln --emit=NAME=DIR`, or
  `protoc` and `buf` with kiln on `PATH`.
