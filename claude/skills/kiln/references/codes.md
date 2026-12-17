# Diagnostic codes

Every problem kiln prints has a code in brackets, such as
`error[proto::syntax]`. Lint rules are in [lint.md](lint.md) and
[lint-rules.md](lint-rules.md); breaking changes in [breaking.md](breaking.md).
This file lists every other code. A test in kiln's repository fails when this
list and kiln differ.

An "internal" code is a bug in kiln, not in your input. Report it with the
smallest input that shows it.

## Protos: proto::

| Code | What it means | How to fix it |
| --- | --- | --- |
| `proto::input` | An input cannot be read, or lies outside every import path | Check the path. Compile a subtree with `-I ROOT` so its imports resolve |
| `proto::syntax` | Text that is not the proto language | Fix the line it points at |
| `proto::invalid` | The file parses but breaks a rule of one file, such as a duplicate field number | Fix the declaration it names |
| `proto::unresolved-import` | No import path has the imported file | Add `-I DIR` for the root that has it. `google/api`, `google/type`, `google/rpc`, `google/longrunning` and `google/protobuf` are built in |
| `proto::import` | The imported file exists but cannot be read | Check its permissions and encoding |
| `proto::import-cycle` | A file imports itself, directly or through others | Move the shared types to a file both can import |
| `proto::link` | An unknown type, a name defined twice, an option that does not exist or has a bad value | Fix the name, or import the file that defines it |
| `proto::no-syntax` | No `syntax` or `edition` line | Add `syntax = "proto3";` (Google's rules ask for proto3) or `edition = "2023";` |
| `proto::unused-import` | Nothing in the file uses an import | Delete the import |
| `proto::warning` | Any other warning of the proto compiler | Read the message; it says what to change |
| `proto::internal` | A failure inside the compiler | Report a bug |

## Descriptor sets: descriptors::

| Code | What it means | How to fix it |
| --- | --- | --- |
| `descriptors::read` | A `.binpb` or `.pb` input cannot be read | Check the path |
| `descriptors::decode` | The file is not a `FileDescriptorSet` | Make it with `kiln --emit=descriptors`, `buf build -o` or `protoc --descriptor_set_out` |
| `descriptors::conflict` | Two inputs hold different files with the same path | Pass one set, or make both from the same protos |
| `descriptors::missing-import` | A file imports one that no input holds | Make the set with its imports: `protoc --include_imports`; `buf build` and kiln include them |
| `descriptors::link` | The descriptors do not link | Make the set again from protos that compile |

## OpenAPI: openapi::

| Code | What it means | How to fix it |
| --- | --- | --- |
| `openapi::input` | A file cannot be read | Check the path |
| `openapi::syntax` | Not valid YAML or JSON | Fix the line it points at |
| `openapi::duplicate-key` | An object has a key twice | Keep one |
| `openapi::version` | Not OpenAPI 3.0 or 3.1, such as Swagger 2.0 | Convert it to OpenAPI 3 first |
| `openapi::invalid` | A part that is not what OpenAPI asks for | Fix it as the message says |
| `openapi::unresolved-ref` | A `$ref` to something that is not there | Fix the reference |
| `openapi::remote-ref` | A `$ref` to a URL; kiln fetches nothing | Save the file next to the document and refer to it |
| `openapi::cycle` | Something is defined as itself | Break the loop |
| `openapi::unsupported` | The graph cannot hold it as meant, such as a `oneOf` whose branches cannot be told apart | Add a `discriminator` or distinct required properties |
| `openapi::conflict` | The parts of an `allOf` disagree about a property | Make them agree |
| `openapi::dropped` | A note: something the graph has no place for, with how often | Nothing, unless you need it; it is not lost in silence |
| `openapi::renamed` | A note: a name was taken, so the graph uses another, such as `name_2` | Rename one of the two if the new name matters |

## GraphQL: graphql::

| Code | What it means | How to fix it |
| --- | --- | --- |
| `graphql::input` | A file cannot be read | Check the path |
| `graphql::syntax` | Text that is not GraphQL | Fix the line |
| `graphql::executable` | An operation or a fragment; kiln reads schemas, not queries | Move queries out of the schema files |
| `graphql::duplicate` | A name is defined twice | Rename or merge with `extend` |
| `graphql::undefined` | A type is used and defined nowhere | Define it, or pass the file that does |
| `graphql::invalid` | Breaks a rule of the spec, such as an input type as an output field | Fix the type |
| `graphql::unsupported` | The graph cannot hold it as meant, or a directive the schema does not define | Define the directive, or change the type |
| `graphql::dropped` | A note: something the graph has no place for | Nothing, unless you need it |
| `graphql::renamed` | A note: a name was taken, so the graph uses another | Rename one if it matters |

## Inputs and configuration

| Code | What it means | How to fix it |
| --- | --- | --- |
| `kiln::input::mixed` | Inputs for more than one front end in one run | Run kiln once for protos, once for OpenAPI, once for GraphQL |
| `kiln::config::read` | `kiln.yaml` cannot be read | Check the path and `--config` |
| `kiln::config::syntax` | `kiln.yaml` is not valid YAML | Fix the line |
| `kiln::config::unknown-key` | A key the file may not hold | Use the keys the message lists; see [config.md](config.md) |
| `kiln::config::bad-value` | A value of the wrong shape | Fix it as the message says |
| `kiln::lint::unknown-rule` | `kiln.yaml` or `-D` names no rule | Check the code with `kiln --print=lints` |
| `kiln::lint::unknown-level` | A level other than `allow`, `warn` or `deny` | Use one of the three |
| `kiln::lint::cannot-allow` | `allow` for a rule that must be followed | Remove the line and fix the proto. Only `core::0215::foreign-type-reference` may be allowed |
| `kiln::lint::no-reason` | A rule is allowed without a reason | Add `reason:` that says why the reference cannot be avoided |
| `kiln::lint::rule-failed` | A lint rule crashed instead of answering | Report a bug with the input |

## Facts and overlays

| Code | What it means | How to fix it |
| --- | --- | --- |
| `kiln::overlay::unknown-fact` | An overlay sets a key that does not exist | Check it with `kiln --print=fact-keys` |
| `kiln::overlay::no-match` | A warning: the selector matches no node the fact applies to | Fix the glob or the resource type, or delete the rule |
| `kiln::overlay::bad-value` | The value does not fit the fact's type | Use the type in [facts.md](facts.md) |
| `kiln::overlay-shadowed` | A note: a later rule replaces what an earlier one set | Delete the earlier rule if it is not meant |
| `kiln::fact-type` | An overlay sets a value of the wrong type | As for `kiln::overlay::bad-value` |
| `kiln::fact-cycle` | A derivation depends on itself | Report a bug |
| `kiln::fact-missing` | Nothing answers a required fact | Report a bug |
| `kiln::fact-kind` | A fact was asked about the wrong kind of node | Check `--explain=KEY@NODE`: the key must fit the node (a method key on a method) |

## Lint rules of kiln

`kiln::redundant-annotation`, `kiln::redundant-overlay` and
`kiln::sensitive-name` are lint rules; see [lint.md](lint.md).

## Breaking changes

`kiln::against::broken`, `kiln::against::empty`,
`kiln::against::unknown-break`, `kiln::against::unused-accept` and every
`kiln::breaking::` code are in [breaking.md](breaking.md).

## Plugins

| Code | What it means | How to fix it |
| --- | --- | --- |
| `kiln::generator-failed` | A `protoc-gen-NAME` failed, is not on `PATH`, or does not support a file's edition | Read the message. Install the plugin, fix its error, or pass only files in the editions it supports |

## Internal

These are bugs in kiln. Report them with the input.

| Code | What it means |
| --- | --- |
| `kiln::ir::duplicate-name` | Two nodes of the graph share a name |
| `kiln::ir::bad-ref` | A node points outside the graph, or at the wrong kind |
| `kiln::ir::bad-span` | A span is out of its file |
| `kiln::ir-build::unresolved` | The graph builder met a name the descriptors do not hold |
| `kiln::ir-build::duplicate` | A message, an enum or a resource type is declared twice in the module; the first is kept. Rename one if it is in your protos |
| `kiln::ir-build::bad-option` | An option's value cannot be read or held by the graph. Check the option in your proto first |
| `kiln::ir-build::internal` | A failure inside the builder |
| `kiln::ir-text::syntax` | The text form of the graph does not parse (tests and tools only) |
