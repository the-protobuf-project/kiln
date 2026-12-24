# kiln-abi

The contract between [kiln](https://github.com/the-protobuf-project/kiln) and
its plugins, and the helpers that a kiln plugin written in Rust uses. It gives a
Rust plugin what the Go module `github.com/the-protobuf-project/kiln/abi/go`
gives a Go plugin, and is tested to behave the same.

A kiln plugin is an ordinary `protoc` plugin, so kiln, `protoc` and
`buf generate` all run it. What it gets from kiln is the API graph and the
facts, so it need not work out from descriptors what a resource or a standard
method is.

```rust,no_run
use kiln_abi::plugin::{self, Gen, GenResult};

fn generate(g: &Gen) -> GenResult {
    let graph = g.ir()?; // attached by kiln, or made by running kiln
    let facts = g.facts()?;
    let index = facts.index();
    for fd in g.files_to_generate() {
        let f = graph.file(fd.name()).ok_or("no graph of the file")?;
        // f.messages, f.services, index[...].facts["aip.read_only"], ...
        g.write(format!("{}.txt", f.node.name), f.package.clone());
    }
    Ok(())
}

fn main() {
    plugin::run(generate);
}
```

| Module | What it holds |
| --- | --- |
| `plugin` | The entry point: `plugin::run` reads the request, gives a `Gen`, and writes the response |
| `irv1`, `factsv1` | `kiln.ir.v1` and `kiln.facts.v1` as serde types |
| `pluginv1`, `google` | The messages of kiln's `plugin.proto`, of `descriptor.proto` and of protoc's `plugin.proto` |
| `plugintest`, `golden` | Running a generator in a Rust test, on the request that kiln makes; golden files |
| `naming`, `header` | Identifiers and case, the header of a generated file |
| `gonames` | The Go names of protoc-gen-go: import paths, packages and identifiers |
| `httprule` | The path templates of `google.api.http`: parsing, matching, conflicts and order |

Under kiln the graph comes with the request. Under `protoc` or `buf` the
crate runs `kiln` on the request's descriptors to get the same graph, so kiln
must be installed there, or `KILN` must name it. The response says the plugin
supports editions, from proto2 to 2024 unless `plugin::Options` says
otherwise.

`kiln plugin new NAME --lang=rust` writes a plugin that uses this crate, with
test cases and CI. See [the plugin contract](https://github.com/the-protobuf-project/kiln/blob/main/docs/plugins.md).

The crate depends on `prost`, `serde` and `serde_json`, and never on kiln:
it runs the `kiln` program when it needs it. It is under the Apache License
2.0, so a plugin that uses it can have any licence.
