# Lint

Lint is a pass of the compiler. The rules are Google's
[API linter](https://linter.aip.dev/rules), unmodified, plus a few of kiln's
own. They run on protos and descriptor sets. On OpenAPI and GraphQL input only
kiln's own rules run, because Google's rules need descriptors.

```console
$ kiln                         # report
$ kiln --fix                   # apply the safe fixes
$ kiln -D warnings             # every problem is an error
$ kiln --print=lints           # every rule and its default level
$ kiln --explain=core::0131::request-name-field
```

[lint-rules.md](lint-rules.md) lists every rule with its docs link.

## Reading a problem

```text
warning[core::0131::method-signature]: Get methods should include `(google.api.method_signature) = "name"`
  --> acme/library/v1/library.proto:12:7
   = help: see https://linter.aip.dev/131/method-signature
help: add the annotation (maybe-incorrect)
```

The code in brackets is the rule. The `help:` block is the fix kiln offers,
with how safe it is.

## Levels

Every rule is `warn` by default. A warning does not fail the build. Make it an
error with `-D RULE`, `-D core::0131` (a group), `-D warnings` (all), or
`deny` in `kiln.yaml`.

## The one exception

**Never turn a rule off. Fix the proto.** kiln enforces this:

- A comment `(-- api-linter: RULE=disabled --)` has no effect for any rule
  but one. kiln adds the note "the comment that disables this rule has no
  effect".
- `allow` in `kiln.yaml` is an error for any rule but one.

The one rule is `core::0215::foreign-type-reference`: a field uses a message
of another proto package. Before you allow it, show that it cannot be avoided:

1. Use a common type instead: `google.type.*`, `google.protobuf.*`,
   `google.rpc.*`, `google.api.*`, `google.longrunning.*`. They do not
   trigger the rule.
2. Move the type into the package that uses it.
3. Refer to the other resource by name: a `string` field with
   `(google.api.resource_reference)`, as AIP-122 asks.
4. Only then allow it, as narrowly as possible, on that field:

```proto
// Where the shop is.
// (-- api-linter: core::0215::foreign-type-reference=disabled
//     aip.dev/not-precedent: The geo team owns Location. --)
geo.v1.Location location = 4;
```

Or for a whole tree, in `kiln.yaml`, with a reason:

```yaml
lint:
  core::0215::foreign-type-reference:
    level: allow
    reason: Location belongs to the geo team's API.
```

Say in your summary which reference you allowed and why the other ways did not
work.

## Fixes

| Applicability | Meaning | Applied by |
| --- | --- | --- |
| machine-applicable | No name in the API or the generated code changes | `kiln --fix` |
| maybe-incorrect | Right for the rule, but changes a name or a type someone may use | `kiln --fix=unsafe`, or a quick fix in the editor |
| has-placeholders | A person must write part of it, such as a comment | The editor, as a template; you write it |

kiln applies fixes in memory, compiles and lints again, and writes files only
when nothing got worse. A fix that made something worse is taken back, and
kiln prints `not fixed: CODE at PLACE, because ...`. On a published API, a
maybe-incorrect fix can be a breaking change: run `kiln --against=main`
after `--fix=unsafe`.

## kiln's own rules

| Rule | What it means | Fix |
| --- | --- | --- |
| `kiln::redundant-annotation` | An option says what kiln derives anyway | Delete the option. `kiln --explain=KEY@NODE` shows the derived value |
| `kiln::redundant-overlay` | A line of `kiln.yaml` says what kiln derives, or what an option already says | Delete the line |
| `kiln::sensitive-name` | A field is named like a secret (password, token, key...) but is not marked | Add `[debug_redact = true]` to the field, so the fact `aip.sensitive` is true |

## Fixing common rules

Read the rule's page before you change anything:
`https://linter.aip.dev/AIP/RULE`, and the AIP at
`https://google.aip.dev/AIP`. Then:

- `core::0192::has-comments`: write a real comment over every message,
  field, enum, value, service and method. The comment becomes the fact
  `aip.description`.
- `core::0191::*` (file options such as `java_package`): add the options
  the fix suggests. They are maybe-incorrect because they change generated
  code paths.
- `core::0123::*` (resources): add `(google.api.resource)` with `type`,
  `pattern`, `singular` and `plural`; the name field is `string name = 1`
  with `IDENTIFIER`.
- `core::0131`-`core::0135` (standard methods): match the request and
  response shapes of the AIP: `name` or `parent`, the HTTP binding, the
  `method_signature`.
- `core::0121::resource-must-support-list` and `-get`: add the method.
- `core::0140::*` (names): rename to lower_snake_case and the AIP-140
  words. A rename of a published field is a break; see
  [breaking.md](breaking.md).
- `core::0203::*` (field behavior): add `REQUIRED`, `OUTPUT_ONLY`,
  `IMMUTABLE`, `IDENTIFIER` or `OPTIONAL` as the AIP says.
- `core::0158::*` (pagination): `page_size`, `page_token` and
  `next_page_token`.

Use Google's types instead of your own: `google.protobuf.Timestamp` and
`Duration` for time, `google.type.Date`, `Money`, `LatLng`,
`PostalAddress` and the rest for what they model, `google.protobuf.FieldMask`
for updates, `google.longrunning.Operation` for long work.

## For programs

`--error-format=json` prints the api-linter's JSON. `--error-format=sarif`
prints SARIF 2.1.0, for GitHub code scanning. Both go to stderr.
