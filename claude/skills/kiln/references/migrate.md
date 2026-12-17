# Moving to kiln

Move one step at a time, and compare the output at each step. Keep the old tool
in CI until kiln's results are trusted.

## From protoc

| protoc | kiln |
| --- | --- |
| `protoc -I . -I deps --go_out=gen --go_opt=paths=source_relative a.proto` | `kiln -I deps --emit=go=gen -C go.paths=source_relative .` |
| `--NAME_out=DIR` | `--emit=NAME=DIR` |
| `--NAME_opt=K=V` | `-C NAME.K=V` |
| `--descriptor_set_out=F --include_imports` | `--emit=descriptors=F` |
| `-I` for `google/api` and `google/protobuf` | nothing; they are built in |

Then check that the generated code is the same:

```console
$ protoc ... --go_out=old ; kiln ... --emit=go=new ; diff -r old new
```

## From buf

| buf | kiln |
| --- | --- |
| `buf build` | `kiln` |
| `buf build -o img.binpb` | `kiln --emit=descriptors=img.binpb` |
| `buf lint` | `kiln` (AIP rules), `kiln -D warnings` to fail |
| `buf breaking --against .git#branch=main` | `kiln --against=main` |
| `buf generate` with `buf.gen.yaml` | `kiln --emit=NAME=DIR -C NAME.K=V`, one per plugin |
| `buf.yaml` `deps` | `buf export` the deps to a directory, then `-I` it |
| `buf.yaml` `lint.except`, `ignore` | nothing: fix the protos. Only `core::0215::foreign-type-reference` may be allowed |
| `buf.yaml` `breaking.ignore` | `against: accept:` entries in `kiln.yaml`, each with a node and a reason |

Steps:

1. Find the module roots: each `buf.yaml` (v1) or each `modules[].path` of
   a v2 `buf.yaml`. Each root is an `-I` and an input.
2. Export the deps that are not built in:
   `buf export buf.build/bufbuild/protovalidate -o third_party`. Then pass
   `-I third_party`. Do not pass it as an input, or it gets linted.
3. Run `kiln -I ROOT -I third_party ROOT` and read every problem. buf's
   STANDARD rules and Google's AIP rules differ: expect new warnings.
4. Run `kiln --fix`, then fix the rest by hand. Run `--fix=unsafe` only on
   an API that is not yet published, or together with `--against`.
5. Turn each `buf generate` plugin into `--emit=NAME=DIR`. A remote plugin
   (`buf.build/...`) must be installed locally as `protoc-gen-NAME`.
6. Compare the generated code with `diff -r`. It should be the same.
7. Replace `buf breaking` with `kiln --against` in CI. Turn each
   `breaking.ignore` into an accept entry, or drop it if the change has
   shipped.
8. Keep `buf.yaml` if `buf` still runs a plugin built on kiln: such a plugin
   runs kiln under `buf` too, so kiln must be on `PATH` there.

## From api-linter

kiln runs the same rules, unmodified. `api-linter --output-format=json` is
`kiln --error-format=json`. Every `(-- api-linter: RULE=disabled --)`
comment stops working, except for `core::0215::foreign-type-reference`.
kiln adds a note to each such problem. Fix each one; see [lint.md](lint.md).

## A layout that works

```text
proto/                 the protos, one root: acme/library/v1/*.proto
third_party/           exported deps, only for -I
kiln.yaml              next to where kiln runs
gen/                   generated code; never edited by hand
```

```console
$ kiln -I proto -I third_party proto --emit=go=gen -C go.paths=source_relative
```
