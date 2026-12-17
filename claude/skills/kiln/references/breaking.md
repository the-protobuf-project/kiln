# Breaking changes

`kiln --against=REV` compares the inputs with an earlier version and reports
what stops working for clients. It covers clients generated from the protos
and clients that call the API as JSON over HTTP.

```console
$ kiln --against=main            # since where this branch left main
$ kiln --against=origin/main     # in CI, after a fetch
$ kiln --against=v1.4.0          # since a release tag
$ kiln --against=../old-protos   # a directory
$ kiln api.yaml --against=main   # an OpenAPI document; GraphQL works too
```

## What REV is

- A git revision. For a branch it is the merge base with yours, so what
  others merged since does not look removed. Uncommitted changes count.
- A directory of protos, or a document.

In CI the checkout must have the history: `fetch-depth: 0`, or fetch the base
branch. See [ci.md](ci.md).

## Reading a break

```text
error[kiln::breaking::renamed]: field title was renamed to heading
  --> acme/library/v1/library.proto:33:10
  ::: main:acme/library/v1/library.proto:33:3
   = help: if a break is meant, accept it under against: accept: in kiln.yaml; for this one, add {break: renamed, node: acme.library.v1.Book.title, reason: ""} and write the reason
```

A break is an error. In an alpha or beta package, such as `v1beta1`, it is a
warning. The help line gives the exact entry to accept it.

## The codes

| Code | What changed | Usual fix |
| --- | --- | --- |
| `kiln::breaking::removed` | A declaration is gone, or has another full name | Put it back. Mark it `deprecated = true` and remove it in the next major version |
| `kiln::breaking::renamed` | A field or enum value has a new name for the same number | Keep the old name. Add a new field if you need a new meaning |
| `kiln::breaking::renumbered` | A field or enum value has another number | Restore the number. Numbers are the wire format |
| `kiln::breaking::field-type` | A field holds something else | Add a new field with the new type; deprecate the old one |
| `kiln::breaking::field-json-name` | A field has another JSON name | Restore `json_name`, or the old name |
| `kiln::breaking::value-json-name` | An enum value is something else in JSON | Restore the value's name |
| `kiln::breaking::field-oneof` | A field moved into or out of a `oneof` | Move it back; add a new field instead |
| `kiln::breaking::field-behavior` | A request field that clients must now set, or may no longer set | Keep it `OPTIONAL`; make new requirements a new field or method |
| `kiln::breaking::field-required` | A field became `required` as in proto2 (or `LEGACY_REQUIRED`), or stopped being | Restore it. Never add `required` |
| `kiln::breaking::field-default` | A field has another default | Restore the default |
| `kiln::breaking::enum-closed` | An enum now refuses, or accepts, numbers that are not its values | Restore `enum_type` (open or closed) |
| `kiln::breaking::local` | A message or enum became local to its file (edition 2024) | Mark it `export` again |
| `kiln::breaking::method-type` | A method takes or returns something else | Add a new method |
| `kiln::breaking::method-http` | A method no longer answers an HTTP request it did | Restore the route; add new routes with `additional_bindings` |
| `kiln::breaking::method-signature` | A `method_signature` is gone | Restore it; add new signatures beside it |
| `kiln::breaking::resource-pattern` | A resource lost a name pattern | Restore the pattern; add new ones after it |

What is fine: moving a declaration to another file of its package, adding
fields, methods, values or patterns, changing comments, moving a file between
proto3 and an edition when nothing else changes. For OpenAPI and GraphQL,
field numbers come from names, so adding or reordering properties breaks
nothing.

## Fix it, or accept it

Fix it by default. Accept a break only when all of these are true:

- The change is meant, and the owner of the API agrees.
- No client depends on the old form, or every client is updated with it, or
  the package is not yet stable.
- You can write the reason in one sentence.

Accept it in `kiln.yaml`, and nowhere else:

```yaml
against:
  accept:
    - break: renamed                       # the code, without kiln::breaking::
      node: acme.library.v1.Book.title     # its full name in the earlier version
      reason: No client has read it since 2024.
```

The break then prints as a note with the reason, also with `-D warnings`.
An entry covers every break with its code and its node, and no other node:

- A removed message is one break. Its fields are not listed; name the message.
- A new required field breaks its message; name the message.
- A resource is named by its message, or by its type when it has none.

## Keeping the list short

An entry that accepts nothing is `kiln::against::unused-accept`, a warning.
`kiln --against=REV --fix=unsafe` deletes the entries that are certain to
be of no use. Entries are for the version you compare with: one of no use
against `main` may still be needed against an older release. Remove entries
after the release that contains the change.

## Other codes

| Code | What it means | How to fix it |
| --- | --- | --- |
| `kiln::against::broken` | The earlier version does not compile | Compare with a revision that compiled, or pass the same `-I` it needs |
| `kiln::against::empty` | The earlier version has none of these files | Check the revision and the paths; for a new API there is nothing to compare |
| `kiln::against::unknown-break` | An entry's `break` names no breaking change | Use a code from the table above |
| `kiln::against::unused-accept` | An entry accepts nothing | Delete it, or run `--fix=unsafe` |
