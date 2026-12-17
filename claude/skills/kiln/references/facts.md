# Facts

A fact is a typed answer about one node of the API graph, such as "this method
only reads". kiln answers it from the first place that has one:

1. an **overlay** in `kiln.yaml`;
2. an **annotation** in the proto, such as `field_behavior`;
3. a value **derived** from the API's shape by the AIP rules;
4. the **default**.

Most answers come from step 3, so most custom options can go.

```console
$ kiln --print=fact-keys
$ kiln --explain=aip.read_only@acme.library.v1.LibraryService.GetBook
aip.read_only of method acme.library.v1.LibraryService.GetBook
  value   true
  from    derived, rule aip/read-only-from-class
  reads   aip.method_class of acme.library.v1.LibraryService.GetBook
$ kiln --emit=facts=facts.json      # all of them, as kiln.facts.v1 JSON
```

`NODE` is a full name, a resource type such as `library.acme.com/Book`, or
the path of a file.

## Keys

| Key | Of a | Value |
| --- | --- | --- |
| `aip.classification` | method | `{class, verb?, message?, resource?}`: the next three in one |
| `aip.method_class` | method | `get`, `list`, `create`, `update`, `delete`, `undelete`, `batch_get`, `batch_create`, `batch_update`, `batch_delete` or `custom` |
| `aip.custom_verb` | method | The verb, such as `archive`, or `""` |
| `aip.resource` | method | The resource it works on, or `null` |
| `aip.read_only` | method | It changes nothing |
| `aip.idempotent` | method | Calling it twice is the same as once |
| `aip.destructive` | method | It removes data |
| `aip.stored` | message | It is a resource |
| `aip.primary_key` | message | The field that holds its name, or `null` |
| `aip.timestamps` | message | Which of `create_time`, `update_time`, `delete_time`, `expire_time` it has |
| `aip.soft_delete` | message | Deleting it only marks it deleted |
| `aip.holds_sensitive` | message | A field in it, at any depth, is sensitive |
| `aip.required` | field | The caller must set it |
| `aip.output_only` | field | Only the service sets it |
| `aip.immutable` | field | It cannot change later |
| `aip.references` | field | The resource whose name it holds, or `null` |
| `aip.bounds` | field | `{length?, bytes?, items?, value?, each?}` from `buf.validate` rules |
| `aip.sensitive` | field | It must not be logged (`debug_redact`) |
| `aip.parent` | resource | The resource that owns it, or `null` |
| `aip.error_domain` | service | The domain of its errors, or `""` |
| `aip.description` | any | The comment, or `""` |
| `aip.summary` | any | The first sentence of the comment, or `""` |

The full format is `docs/facts.md` in the kiln repository. Within
`kiln.facts.v1`, keys and members are only added.

## Using facts in design

- Before you add an option, run `--explain` on the key it would set. If the
  value is already derived, do not add it. kiln warns with
  `kiln::redundant-annotation` when an option repeats a derived value.
- When a fact is wrong, the shape is usually wrong. A `GetBook` that is not
  `read_only` is not a standard Get. Fix the shape first.
- Use an overlay only for protos you do not own, or a fact no annotation can
  say. See [config.md](config.md).
- Plugins read facts instead of options. See [plugins.md](plugins.md).
