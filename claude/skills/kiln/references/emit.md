# Outputs

`--emit=KIND` writes to stdout; `--emit=KIND=FILE` to a file. Repeat
`--emit`, or join with commas. Nothing is written when the input has an
error.

| Kind | What it is | Inputs |
| --- | --- | --- |
| `ir` | The API graph as text, for people and tests | any |
| `ir-json` | The API graph as JSON, format `kiln.ir.v1` (`docs/ir.md`) | any |
| `facts` | Every fact as JSON, format `kiln.facts.v1` (`docs/facts.md`) | any |
| `descriptors` | An encoded `FileDescriptorSet`, with imports, like `buf build -o` | protos, descriptor sets |
| `plugin-context` | The encoded `kiln.plugin.v1.Context` kiln attaches for plugins | protos, descriptor sets |
| `plugin-request` | The whole `CodeGeneratorRequest` with the Context, every input as a file to generate, for a plugin's tests | protos, descriptor sets |
| `NAME=DIR` | Run `protoc-gen-NAME` and write its files under `DIR` | protos, descriptor sets |

`--deps` adds the imported files to `ir`, `ir-json` and `facts`.

```console
$ kiln --emit=ir                                   # see what kiln understood
$ kiln --emit=ir-json=api.json --emit=facts=facts.json
$ kiln --emit=descriptors=api.binpb
$ kiln --emit=go=gen -C go.paths=source_relative   # protoc-gen-go
$ kiln --emit=docs=out -C docs.format=md           # your plugin, with a parameter
```

## Running plugins

`--emit=NAME=DIR` runs any `protoc` plugin. `-C NAME.KEY=VALUE` is a
parameter, as `--NAME_opt=KEY=VALUE` is for `protoc`. kiln sends the
request `protoc` would, plus the API graph and the facts in a field plugins
that do not know kiln skip. A plugin runs only when the protos have no errors,
and files are written only when every plugin succeeded.

The output is the same bytes on every run, as long as the plugin is
deterministic. `kiln plugin test` checks that for your own plugins.
