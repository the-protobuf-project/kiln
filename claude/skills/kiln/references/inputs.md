# Inputs other than protos

One run takes one kind of input. Mixing them is `kiln::input::mixed`.

| Input | Files | Lint | `--fix` | Plugins, `descriptors` |
| --- | --- | --- | --- | --- |
| Protos | a directory, `.proto` | Google's and kiln's | yes | yes |
| Descriptor sets | `.binpb`, `.pb` | Google's and kiln's | no (no source text) | yes |
| OpenAPI 3.0, 3.1 | `.yaml`, `.yml`, `.json` | kiln's only | no | no |
| GraphQL schema | `.graphql`, `.graphqls`, `.gql` | kiln's only | no | no |

Facts, `--explain`, `--emit=ir`, `--emit=ir-json`, `--emit=facts` and
`--against` work on all of them. A directory always means protos.

## OpenAPI

```console
$ kiln api.yaml                      # what the graph cannot hold, and lint
$ kiln api.yaml --emit=ir            # what kiln understood
$ kiln api.yaml --against=main       # what this change breaks
```

- Swagger 2.0 is `openapi::version`: convert it to OpenAPI 3 first.
- kiln fetches nothing: a `$ref` to a URL is `openapi::remote-ref`. Save the
  file next to the document.
- Schemas become messages, each operation's first tag a service
  (`pets` becomes `PetsService`), operations methods. Field numbers come
  from names, so adding or reordering properties breaks nothing.
- What the graph has no place for is `openapi::dropped`, a note, never
  silence.

The mapping in full is `docs/openapi.md` in the kiln repository.

## GraphQL

```console
$ kiln schema.graphql --emit=facts
$ kiln schema/*.graphqls --against=main
```

- All files of one run are one schema; `extend` works across files.
- kiln reads schemas, not queries: an operation is `graphql::executable`.
- Object types, interfaces and inputs become messages, unions a message with a
  `oneof`, each field of `Query`, `Mutation` and `Subscription` a method
  (`QueryService` and so on). A query reads, a mutation does not, and the
  facts say so.

The mapping in full is `docs/graphql.md` in the kiln repository.

## Descriptor sets

```console
$ buf build -o api.binpb && kiln api.binpb
$ protoc --include_imports --descriptor_set_out=api.binpb -I . api.proto && kiln api.binpb
$ kiln --emit=descriptors=api.binpb     # kiln writes them too
```

A set must hold every file its files import. The files that no other input
imports are the ones checked, with every file of their packages. There is no
source text, so problems name only the file, the graph has no spans, and
`--fix` refuses to run.
