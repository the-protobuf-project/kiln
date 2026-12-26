# The facts format

`kiln --emit=facts` writes what kiln worked out about an API as JSON. It is
meant for programs outside kiln: a code generator, a client, a script. They get
the answers and need not read an option or know an AIP.

```console
$ kiln --emit=facts=facts.json
```

As with every output, nothing is written when the protos have errors. Only the
files you asked for are included; `--deps` adds the ones they import.

The built-in files, such as `google/api/http.proto`, have no comments unless you
ask for them with `--builtin-comments` or `builtins: comments: true` in
`kiln.yaml`. Then their nodes, which `--deps` adds, can get `aip.description` and
`aip.summary`. The facts of your own nodes do not change.

## Shape

```ts
interface Facts {
  version: "kiln.facts.v1";
  nodes: Node[];
}

/** Says which declaration is meant. */
interface Name {
  kind: "file" | "message" | "field" | "enum" | "value" | "service" | "method" | "resource" | "extension";
  name: string; // the full name, the type of a resource, or the path of a file
  file: string; // the proto it is declared in, as it is imported
}

interface Node extends Name {
  facts: { [key: string]: Fact };
}

interface Fact {
  value: unknown; // see the table of keys
  source: "default" | "derived" | "annotation" | "overlay";
  rule?: string; // the rule that derived the value
  at?: { file: string; line: number; column: number }; // where it is written
}
```

```json
{
  "kind": "method",
  "name": "acme.library.v1.LibraryService.GetBook",
  "file": "acme/library/v1/library.proto",
  "facts": {
    "aip.read_only": {
      "value": true,
      "source": "derived",
      "rule": "aip/read-only-from-class"
    }
  }
}
```

`name` alone finds a node, except for a resource: several files can declare the
same type, as each version of an API does. Then `file` tells them apart.

Every key that applies to a node is present, also when the answer is the
default. A value that is a declaration is a `Name`, or `null` when there is
none. It can name a declaration of an imported file, which is in `nodes` only
with `--deps`.

## Keys

| Key | Of a | Value |
| --- | --- | --- |
| `aip.classification` | method | `{class, verb?, message?, resource?}`: the three facts below it and the resource message, in one |
| `aip.method_class` | method | `"get"`, `"list"`, `"create"`, `"update"`, `"delete"`, `"undelete"`, `"batch_get"`, `"batch_create"`, `"batch_update"`, `"batch_delete"` or `"custom"` |
| `aip.custom_verb` | method | The verb, such as `"archive"`, or `""` |
| `aip.resource` | method | The resource it operates on, or `null`. For a custom method it is the one its request's name field refers to, or else the one whose pattern its HTTP path binds to that field, or else the one the `child_type` of its request's `parent` field names |
| `aip.pagination` | method | `null`, or the fields that page it: `{page_size, page_token, skip?, next_page_token, items?}`, see below |
| `aip.read_only` | method | Whether it changes nothing. A custom method served with GET or HEAD, both safe in HTTP, is read-only |
| `aip.idempotent` | method | Whether calling it twice is the same as calling it once: a read-only method, and one served with GET, HEAD, PUT or DELETE |
| `aip.destructive` | method | Whether it removes data |
| `aip.stored` | message | Whether it is a resource |
| `aip.primary_key` | message | The field that holds its name, or `null`: the field that the resource's `name_field` names, else the one marked `IDENTIFIER`, else the string field `name` |
| `aip.timestamps` | message | A list of `"create_time"`, `"update_time"`, `"delete_time"` and `"expire_time"` |
| `aip.soft_delete` | message | Whether deleting it only marks it deleted |
| `aip.holds_sensitive` | message | Whether a field in it, at any depth, is sensitive |
| `aip.required` | field | Whether the caller must set it: by `field_behavior`, or `required` in proto2 |
| `aip.wire_required` | field | Whether the wire format demands it: `required` in proto2, or `LEGACY_REQUIRED` in an edition. With `aip.required` and not this, it is the API's contract only (`field_behavior = REQUIRED`) |
| `aip.output_only` | field | Whether only the service sets it |
| `aip.immutable` | field | Whether it cannot change later |
| `aip.references` | field | The resource whose name it holds, or `null` |
| `aip.bounds` | field | `{length?, bytes?, items?, value?, each?}`, see below |
| `aip.sensitive` | field | Whether it must not be logged |
| `aip.parent` | resource | The resource that owns it, or `null`. It is found by the shape of the pattern; see below. For a resource with several patterns it is the parent of the first pattern that has one: the first of `aip.parents` |
| `aip.parents` | resource | Every resource that owns it: the parent of each of its patterns, in the order written, each once. `[]` for none |
| `aip.error_domain` | service | The domain of its errors, or `""` |
| `aip.description` | any | The comment, or `""` |
| `aip.summary` | any | The first sentence of the comment, or `""` |

In `aip.bounds`, `length` (characters), `bytes` and `items` are
`{min?: number, max?: number}`. `value` is for numbers and is
`{min?: string, max?: string, min_open?: true, max_open?: true}`: decimal text,
so that no 64-bit number loses digits, and `open` means that the bound itself is
not allowed. `each` holds the bounds of every element of a list. A member that
is absent means no bound, and `{}` none at all.

`aip.method_class` names a standard method only when the method has its
whole shape, and is `"custom"` otherwise. A List (AIP-132) is a method
`ListBooks(ListBooksRequest) returns (ListBooksResponse)`, served with GET
if it has an HTTP rule, whose response has a repeated message field, and
which has all three paging fields: `page_size` and `page_token` in the
request and `next_page_token` in the response. A method named and bound as a
List without them is `"custom"` with `aip.custom_verb` `"list"`, which is
how to tell it from a real custom method; `aip.classification` still gives
its message and resource. Lint goes by the name of the method, so it calls
the same method a List and reports the missing fields
(`core::0158::request-page-size-field` and its neighbours).

The parent of a resource is the resource with a pattern of the shape of the
child's pattern less its last collection: the same literals, and variables
in the same places. The names of the variables do not have to agree, so
`shelves/{shelf_id}` owns `shelves/{shelf}/books/{book}`. When several
resources have such a pattern, which AIP-123 does not allow, those that name
the variables as the child does go first, then the one whose package is
nearest to the child's, then the one declared first.

`aip.pagination` is `null` for a method that is not paged (AIP-158). A method
is paged when its request has an `int32` field `page_size` and a `string`
field `page_token`, and its response a `string` field `next_page_token`: a
standard List, and a custom method such as a search alike. The value then
names those three fields, `skip` when the request has an `int32` field of
that name, and `items`, the first repeated field of the response. Each is a
field as elsewhere in the facts: `{kind, name, file}`.

## Changes

Within `kiln.facts.v1`, keys and members are only added, so ignore what you do
not know. Removing or changing one means a new version. An answer can still
change when a rule gets better. `--edition` keeps the rules of an earlier year.
