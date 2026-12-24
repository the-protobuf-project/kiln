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
| `aip.resource` | method | The resource it operates on, or `null`. For a custom method it is the one its request's name field refers to, or else the one whose pattern its HTTP path binds to that field |
| `aip.read_only` | method | Whether it changes nothing |
| `aip.idempotent` | method | Whether calling it twice is the same as calling it once |
| `aip.destructive` | method | Whether it removes data |
| `aip.stored` | message | Whether it is a resource |
| `aip.primary_key` | message | The field that holds its name, or `null` |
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
| `aip.parent` | resource | The resource that owns it, or `null` |
| `aip.error_domain` | service | The domain of its errors, or `""` |
| `aip.description` | any | The comment, or `""` |
| `aip.summary` | any | The first sentence of the comment, or `""` |

In `aip.bounds`, `length` (characters), `bytes` and `items` are
`{min?: number, max?: number}`. `value` is for numbers and is
`{min?: string, max?: string, min_open?: true, max_open?: true}`: decimal text,
so that no 64-bit number loses digits, and `open` means that the bound itself is
not allowed. `each` holds the bounds of every element of a list. A member that
is absent means no bound, and `{}` none at all.

## Changes

Within `kiln.facts.v1`, keys and members are only added, so ignore what you do
not know. Removing or changing one means a new version. An answer can still
change when a rule gets better. `--edition` keeps the rules of an earlier year.
