# GraphQL schemas

`kiln` reads GraphQL schemas, written in the type system definition language of
the [October 2021 spec](https://spec.graphql.org/October2021/), and makes of
them the same API graph that protos become. So facts, lint rules of kiln's own,
`--explain`, `--emit=ir`, `--emit=ir-json`, `--emit=facts` and `--against`
work on them as on protos.

```console
$ kiln schema.graphql                  # check: what the graph cannot hold, and lint
$ kiln schema.graphql --emit=ir        # see what kiln understood
$ kiln *.graphqls --against=main       # what this change breaks
```

A file whose name ends in `.graphql`, `.graphqls` or `.gql` is read as GraphQL.
All the files of one run are one schema: a type can be defined in one file and
extended in another, in any order. A directory still means the protos in it,
and protos, OpenAPI documents and GraphQL schemas cannot be compiled in one run.

kiln reads schemas, not queries. An operation or a fragment in a file is an
error.

## Introspection results

The introspection query is how a tool gets the schema of a running server, and
it saves the answer as JSON. kiln reads that answer as the schema it
describes, with no need to print it as text first:

```console
$ kiln schema.json                     # the same graph as the schema in text
```

A file whose name ends in `.json` and whose top level has `__schema`, or has
`data` with `__schema`, is read as GraphQL. Any other `.json` file is still an
OpenAPI document. kiln looks at the file, as far as it must to tell, and never
fetches anything: getting the result from a server is for you to do.

What the result says becomes what the same schema in text says, and spans point
into the JSON. A description is the comment. `isDeprecated` and
`deprecationReason` are `@deprecated`, where the reason that the spec gives when
there is none, "No longer supported", is no reason. `specifiedByURL` is
`@specifiedBy`, and `defaultValue`, which is a string in the syntax of values, is
the default. The scalars of the spec and the types that start with `__` are
left out, as are the directives of the spec. The other directives are defined,
and so reported as dropped. A result does not say where a directive is used, so
kiln cannot know it, apart from `@deprecated`. A result that is not what the
spec says, such as a type without a kind, is an error that points at it.
JSON that is no introspection result is one too.

## What kiln does not do

kiln never fetches anything. For a GraphQL endpoint, save its schema as SDL to
a file and pass that; a URL as an input is an error (`kiln::input::remote`).

Google's lint rules and `protoc` plugins read protobuf descriptors, which a
schema does not have. Their rules do not run on it, and `--emit=descriptors`,
`--emit=NAME=DIR` and `--fix` are errors. kiln's own lint rules, which read the
graph, do run.

kiln checks what the spec demands of names, types, directives and defaults,
but not yet three of its rules: that a type has every field of the interfaces
it implements, and implements their interfaces too; that input types do not
demand each other in a circle that no value can close; and that a directive
does not use itself in its own arguments. It takes two things of later drafts
of the spec, which real schemas use: `@deprecated` on arguments and fields of
input types, and escapes such as `\u{1F600}`.

## What becomes what

| GraphQL | The API graph |
| --- | --- |
| A file | A file. Its name is its path from the directory of the inputs, or from the first `-I` it is in |
| The directory of the inputs, or the first `-I` | The package, in lower_snake_case; `graphql` when its name has no letter or digit |
| The description of `schema` | The comment of the file it is in |
| An object type, an interface, an input type | A message of the same name. `--emit=ir-json` has `source_kind` (`object`, `interface` or `input`), and `implements`, the full names of the interfaces of an object type or an interface |
| A union | A message with a `oneof`, of one field for each member; see below. Its `source_kind` is `union` |
| An enum | A closed enum. A value is `ENUM_VALUE`, and what it is in JSON is kept |
| A field, or a field of an input type | A field, whose JSON name is the name in the schema |
| Non-null, `!` | `field_behavior` REQUIRED; of an argument or an input field with a default, nothing, since a client need not send it |
| A list | A repeated field; see below |
| `Int`, `Float`, `String`, `Boolean` | `int32`, `double`, `string`, `bool` |
| `ID`, and every custom scalar | `string`. The URL of `@specifiedBy` is a sentence of the comment of each field of the scalar. `--emit=ir-json` has the scalar in `scalars` of its file, with the URL as `specified_by`, and `scalar_name` on each field, request field and argument that is declared with it |
| A default of a scalar or an enum | The default of the field |
| `@deprecated` | The option `deprecated`. Its reason is a paragraph of the comment, which starts with `Deprecated:` |
| A description | The comment |
| The root types of `query`, `mutation` and `subscription` | A service each: `Query` becomes `QueryService` |
| A field of a root type | A method, named in UpperCamelCase: `createUser` is `CreateUser` |
| Its arguments | The fields of its request message, `CreateUserRequest`, which is made also when there are none |
| Its type, when it is an object type, an interface or a union | The output |
| Any other type: a list, a scalar, an enum | A message `CreateUserResponse` whose one field, named as the field of the root type, holds it |
| An argument of a field that is not at the root | A field in `arguments` of the field in `--emit=ir-json`, with its type, `!`, default and comment. It is not a field of the message: the text form, the facts and lint do not see it. Its number comes from its name, as for the other fields. A list of lists is written as one list of the innermost item, and makes no message |
| A field of `subscription` | A method whose output streams from the server |

The root types are `Query`, `Mutation` and `Subscription`, or those that
`schema` names. `extend schema` without a definition, as a subgraph of Apollo
Federation 2 starts, extends the schema of those three, and a root it names
takes the place of the one of that name. A root type is no message of its own unless a field holds it,
as the payloads of Relay's mutations often do. A method has no HTTP rule, since
a schema says nothing of paths.

Field names are in lower_snake_case and type names in UpperCamelCase, as in
protos and as for OpenAPI. Two names that become the same, such as `userName`
and `user_name`, are told apart by a number, `user_name_2`, and
`graphql::renamed` says so. So does a request or a response that would take
the name of a type, such as a type `ProductRequest` next to the field
`product`: the request is then `ProductRequest_2`.

`--emit=ir-json` keeps the names as the schema has them. This is true of a custom scalar and of an argument too. A service has the
name of the root type as `source_name`, a method the root field. A message, an
enum, a value and a field have the name of the type, value, field or argument
as `source_name`. It is set only when it is not the last part of the name. The
request and the response that kiln makes have `synthetic: true` and no
`source_name`.

### Lists and null

A list is a repeated field, and a repeated field cannot hold null: `[String]`
and `[String!]` are the same in the graph, and the null that the first can
hold is reported as dropped. A list of lists, such as `[[Float!]]`, is a
repeated field of a message nested in the one around it, named after the
field, whose one field `items` is the inner list; one more level nests one
more message. That field has no JSON name: its value is not under a key, but
stands where the message does.

A method always returns a message, also where the schema allows null.

### Unions

A union is a message with a `oneof` named after the union, with a field for
each member, named after the member's type: `union SearchResult = User |
Product` holds `user` or `product`. Such a field has no JSON name, as in a
response the object stands where the union does, told apart by its
`__typename`.

### What the facts say

A query only reads, as the spec says, and so does a subscription. Their
methods have the option `idempotency_level = NO_SIDE_EFFECTS`, which is how
protobuf says that, and the facts `aip.read_only` and `aip.idempotent` read
it. A mutation has no such option, and is neither, unless its name and its
shape are those of a standard method of the AIPs, which a schema seldom has.
No HTTP rule is made up to say any of this.

## Numbers

A schema has no field numbers, and the graph needs them. They come from names,
as [for OpenAPI](openapi.md#numbers): the number of a field is the FNV-1a hash
of its name, modulo 2^29 - 1, plus one, avoiding 19000 to 19999, and so is that
of a value of an enum. When two names of one message get the same number, the
later name in the alphabet takes the next free one.

So adding, removing or reordering fields changes no other number, and
`--against` reports only what really changed. Renaming a field is a new
number, which is what it is for a client: the old key is gone.

## Breaking changes

`--against` works as for protos and OpenAPI: with a git revision, the files are
read as they were in that commit, and with a directory, the files of the same
names in it. A file can also be given. The old schema is compared under the
package of the new one, since the directory is no part of what a client uses.
A schema has no version, so a breaking change is always an error.

## What is dropped

The graph has no place for some of what a schema says: null in a list,
defaults that are null, lists or objects, directives other than the spec's
own, and a list of lists in an argument of a field below the root, which is
written as one list. Each is reported once as `graphql::dropped`, with the number of places it is in, so nothing is lost in
silence. A directive that the schema uses and does not define, as a schema of
Apollo Federation often uses `@key`, is a warning: kiln cannot tell what it
means.

The interfaces that a type implements, the arguments of a field below the root
and the names of custom scalars are not dropped: `--emit=ir-json` has them, as
the table above says, and the text form does not.

| Code | Severity | Meaning |
| --- | --- | --- |
| `graphql::input` | error | A file that cannot be read |
| `graphql::syntax` | error | Text that is no GraphQL, or a file that defines nothing |
| `graphql::executable` | error | An operation or a fragment, which belong to queries |
| `graphql::duplicate` | error | A name that is defined twice |
| `graphql::undefined` | error | A type that is used and defined nowhere |
| `graphql::invalid` | error | A schema that breaks a rule of the spec |
| `graphql::unsupported` | warning | A directive that the schema does not define |
| `graphql::dropped` | note | Something the graph has no place for |
| `graphql::renamed` | note | A name that was taken |

Every node of the graph points at the exact text of the schema it comes from:
a type and a field at their names, and a method at the field of its root type.
