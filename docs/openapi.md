# OpenAPI documents

`kiln` reads OpenAPI 3.0, 3.1 and 3.2 documents, in YAML or in JSON, and makes of
them the same API graph that protos become. So facts, lint rules of kiln's own,
`--explain`, `--emit=ir`, `--emit=ir-json`, `--emit=facts` and `--against`
work on them as on protos.

```console
$ kiln api.yaml                    # check: what the graph cannot hold, and lint
$ kiln api.json --emit=ir          # see what kiln understood
$ kiln api.yaml --against=main     # what this change breaks
```

A file whose name ends in `.yaml`, `.yml` or `.json` is read as an OpenAPI
document. A directory still means the protos in it, so a build of protos does
not change. Protos and documents cannot be compiled in one run.

A Swagger 2.0 document is read too; see [Swagger 2.0](#swagger-20). What 3.2
adds is in [OpenAPI 3.2](#openapi-32).

## What kiln does not do

Google's lint rules and `protoc` plugins read protobuf descriptors, which a
document does not have. Their rules do not run on it, and `--emit=descriptors`,
`--emit=NAME=DIR` and `--fix` are errors. kiln's own lint rules, which read the
graph, do run.

kiln never fetches anything. A `$ref` to a URL is an error; save the file next
to the document and refer to that. A URL as an input is an error too
(`kiln::input::remote`): save the document to a file and pass that.

## What becomes what

| OpenAPI | The API graph |
| --- | --- |
| A document | A file. Its name is its path from the directory of the inputs, or from the first `-I` it is in |
| `info.title` and `info.version` | The package; see below |
| `info.description` | The comment of the file |
| `info`, all of it | `info` of the file, as written: title, version, summary, description, termsOfService, contact and license |
| A schema of `components` that is an object | A message of the same name, in UpperCamelCase |
| An object written inline | A message nested in the one around it, named after its property |
| `enum` or `const` of strings | A closed enum. A value is `ENUM_VALUE`, and what it is in JSON is kept |
| `allOf` | One message with the properties of every part |
| `oneOf`, `anyOf` | A message with a `oneof`, when every branch can be told apart; see below |
| `type: array` | A repeated field |
| `additionalProperties` with a schema | A map from string. A schema with properties as well gets a field `additional_properties` |
| `required` | `field_behavior` REQUIRED; of a property that is also `readOnly`, only OUTPUT_ONLY, since a client does not send it |
| `readOnly`, `writeOnly` | OUTPUT_ONLY, INPUT_ONLY |
| `deprecated` | The option `deprecated` |
| `default` | The default of the field |
| `minLength`, `maximum`, `minItems` and the like | The option `buf.validate.field`, which is where the fact `aip.bounds` looks |
| `format: password` | The option `debug_redact` |
| `format` of a property or a parameter, also one that kiln maps to a type | `format` of the field, as written. For a list it is the format of its items |
| `nullable: true`, or `null` among the types or as a branch | `nullable` of the field |
| `discriminator` of a `oneOf` or `anyOf` that becomes a `oneof` | `discriminator` of the oneof: the property, and for each branch the value that selects it (the key of the mapping, else the name of its schema) and its field |
| `description`, or else `title` | The comment |
| The first tag of an operation | A service: `pets` becomes `PetsService`. Without a tag it is `DefaultService` |
| Every tag of an operation | `tags` of the method, as written |
| A tag in `tags` | The comment of its service |
| An operation | A method, named after its `operationId`, or else after its verb and path: `GET /users/{id}` is `GetUsersById` |
| Its `summary` and `description` | The comment of the method, and `summary` and `description` of the method, as written |
| Path, query, header and cookie parameters | Fields of the method's request message, `ListPetsRequest`; `location` of the field says which |
| A parameter `in: querystring` (3.2) | A field for each property of its object schema, with `location` `querystring`; see [OpenAPI 3.2](#openapi-32) |
| The request body | The field `body` of the request, and `body: "body"` of the HTTP rule |
| The verb and the path | The HTTP rule. The path of the first server comes first, with its variables at their defaults, and a variable of the path is called as its field |
| The first response from 200 to 299, else `default` | The output. When its body is not an object, the output is a message `ListPetsResponse` whose field `body` is the body |
| No body in that response | `google.protobuf.Empty` |
| The `101` response of an operation | `upgrade` of the method: its description, headers, the protocol it states and the frame. The output and the streaming do not change; `openapi::kept` says so |
| The host of the first server, with its variables at their defaults | The default host of the services |
| `servers` of the document | `servers` of the file, all of them as written |
| `components.securitySchemes` | `security_schemes` of the file |
| `security` of an operation, else of the document | `security` of the method |
| `x-` keys | `source_extensions`, see below |

Field names are in lower_snake_case and type names in UpperCamelCase, as in
protos, so that rules that know `create_time` also know `createTime`. The name
in the document is the field's JSON name. Two names that become the same are
told apart by a number, `name_2`, and `openapi::renamed` says so. A request
or a response that would take the name of a schema is called
`CreatePetHttpRequest` instead.

`--emit=ir-json` keeps the names as the document has them. A method has
`source_name`, the `operationId`, and `source_path`, the path as written under
`paths`, before the server and before variables are renamed. A service has the
first tag as `source_name`. A message, an enum, a value and a field have the
name of the schema, value, property or parameter as `source_name`. It is set
only when it is not the last part of the name. The request and the response
that kiln makes have `synthetic: true` and no `source_name`.

The rest of `--emit=ir-json` is also kept as the document has it, and is not in
the text form:

- A field made of a parameter has `location`: `path`, `query`, `header` or
  `cookie`. The field for a `{name}` in a path that is no parameter is `path`.
- The file has `servers`: each `url` as written, with its `description` and
  `variables` (`default`, `enum`, `description`). The HTTP rule and the default
  host still use the first server at the defaults of its variables. Servers of
  a path or an operation are not in the file: only the first one counts, and
  the others are reported.
- The file has `security_schemes`: the `type`, `description`, `in` as
  `location`, `name` as `parameter_name`, `scheme`, `bearerFormat`,
  `openIdConnectUrl`, and each OAuth flow under the key it is written with
  (`clientCredentials`) with its URLs and scopes.
- A method has `security`, the alternatives in effect: those of the operation,
  or else those of the document. `security: []` on an operation means none, so
  it has no `security`. An alternative `{}` stays in the list as `{}`; it
  means that no authentication is also fine.
- A method has `tags`, every tag as written. The first still picks the service.

#### The `x-` keys

The `x-` keys of an object are `source_extensions` of the node it makes, in the
order written: `name`, `value` and `span`. They are on the file (the document),
a service (its entry in `tags`), a method (the operation), a message or an enum
(the schema it is declared from, with its `$ref` followed) and a field (the
property, or the parameter). An inline `enum` property gives them to the field
and to its enum. Those of an object that makes no node, such as a path, a
response, a body, an item schema or a schema that stands for another, are
reported as dropped.

The `value` is compact JSON. It is the value as it is in JSON documents. In
YAML, text is a string (so `yes` is `"yes"` and `'true'` is `"true"`), `true`
and `false` are themselves, an empty value is `null`, and a number is as written
when JSON allows it, else the decimal that it stands for (`0x1F` is `31`, `.5` is
`0.5`, `1_000` is `1000`); one with no decimal, such as `.inf`, is a string. A
list and an object keep their order, and an alias is what it stands for.

### Types

| Schema | Type |
| --- | --- |
| `string` | `string`; with `format: date-time`, `google.protobuf.Timestamp`; with `format: byte` or `binary`, or `contentEncoding: base64`, `bytes` |
| `integer` | `int64`; `int32`, `uint32`, `uint64` by its `format` |
| `number` | `double`; `float` by its `format` |
| `boolean` | `bool` |
| `object` without properties | `google.protobuf.Struct`, or a map with `additionalProperties` |
| No type, or every type | `google.protobuf.Value` |
| Several types, such as `[string, integer]` | A message with a `oneof` of one field for each |

A field that holds one value always has presence: a key that is not in the JSON
differs from one that is zero. A list of lists, and a list or a map in a map or a
`oneof`, is put in a message whose one field `items` holds it.

### The package

The package is the title in lower_snake_case and the part of the version that
says what is compatible. "Pet Store" in version `1.4.2` is `pet_store.v1`, in
`2.0.0-beta.1` it is `pet_store.v2beta1`, and in `2024-06-20` it is
`pet_store.v20240620`. A version without a number in front is left out. Only
letters and digits of ASCII are kept: others separate words. A title without
any is replaced by the name of the file.

A file that a `$ref` leads to and that is no document of its own, because it
has no key `openapi`, is a file of the same package. Files can refer to each
other, and a schema can hold itself.

### oneOf and anyOf

A branch that is only `null` is left out. When nothing else is left, the schema
is that branch. When all branches are strings of an enum, it is one enum.

Otherwise the schema is a message with a `oneof` of a field for each branch,
named after the schema it refers to, its title, the value that tells it apart,
or its type. Such a field has no JSON name: its value is not under a key, but
stands where the message does.

A value shows which branch it is when the branches have other types of JSON, or
there is a `discriminator`, or a property that one demands has fixed values that
the other does not allow. A `discriminator` is kept; see above. In a `oneOf`, where only one branch may fit, it is
also enough that one demands a property that the other does not have. When two
branches cannot be told apart, `openapi::unsupported` says so and the graph
has `google.protobuf.Value`, or only the properties beside the union.

### allOf

The properties of every part are taken together, and so is what they require.
When two parts have the same property, its value must fit both; when no value
can, `openapi::conflict` says so and the later one is kept. A schema that is an
`allOf` of one part, and says nothing else, stands for that part.

## Swagger 2.0

A document with `"swagger": "2.0"` is read as the OpenAPI 3.0 document it
would be written as, and then as any other. Its file has the edition `2.0`, and
the names in its graph are those of the same API converted by hand, so
`--against` finds no change across such a move. Everything that is said about
the document points into the 2.0 text, and names its keys.

| Swagger 2.0 | Read as |
| --- | --- |
| `definitions` | `components` schemas |
| `parameters`, `responses` of the document | the same of `components`; one in the body is a request body |
| `$ref` to `#/definitions`, `#/parameters`, `#/responses` | the same `$ref` to where they now are, also in another file |
| A parameter `in: body` | The request body, with the media types of `consumes` |
| Parameters `in: formData` | The request body: an object with a property for each, multipart when one is a file, else urlencoded |
| `type: file` | A string with the format `binary` |
| A parameter of a path, query or header | A parameter with its keys under `schema` |
| `collectionFormat` | `style` and `explode`; `tsv` has none and is dropped |
| `consumes`, `produces` of the document and of an operation | The media types of the bodies; without them, `application/json` |
| A `schema` of a response | Its content, in the media types of `produces` |
| `host`, `basePath`, `schemes` | The servers of the file, one for each scheme in order, so `https://HOST/BASEPATH`. With a host and no scheme it is `https`; with no host, only the base path is the server |
| `securityDefinitions` | `components` security schemes: `basic` is `http` with the scheme `basic`; the `flow` of `oauth2` is one of `flows`, with its URLs and scopes (`application` is `clientCredentials`, `accessCode` is `authorizationCode`) |
| A `discriminator` that is a name | A discriminator with that `propertyName` |
| `x-` keys and the others that 3.0 has too | As they are |

A file that a 2.0 document refers to, and that is no document, is read the same
way when it has only `definitions`, `parameters` and `responses` at its top. A
`$ref` to something that is not there is reported with the 2.0 pointer, such as
`/definitions/Pet`, when it is in the same file. The schemes of one operation
are dropped.

The graph of a 2.0 document has the same members as that of the 3.0 document
it is read as: `servers`, `security_schemes`, `security` of the methods,
`location` of the fields, `format`, `source_extensions` and `info`. Only the
edition and the spans differ.

## OpenAPI 3.2

A document with `openapi: 3.2.0` (or any `3.2.x`) has the edition `3.2`. A
document that uses nothing that 3.2 adds gives the same graph as the same
document written as 3.1.

A parameter `in: querystring` holds the whole query string, in `content`. The
content must be `application/x-www-form-urlencoded` with an object schema (a
`$ref` to one, or an `allOf` of objects, will do). Each property of it is a
field of the request message, as a parameter `in: query` would be, with the
`location` `querystring` in the ir-json. A property in `required` is
`REQUIRED`; its description, format and default are kept as for any property.

```yaml
parameters:
  - name: filter
    in: querystring
    content:
      application/x-www-form-urlencoded:
        schema:
          type: object
          required: [q]
          properties:
            q: {type: string}
            limit: {type: integer}
```

These are errors, and each one names the parameter:

- an operation that has a parameter `in: query` and one `in: querystring`
  (3.2 allows only one of the two), or two in the querystring;
- content that is not `application/x-www-form-urlencoded`, a `schema` in
  place of `content`, a content with no schema, or a schema that is no object
  or has no properties.

A property that is an object, or a map, is not a query parameter: it is dropped
with a note. A list of scalars is a repeated field.

A document of 3.0 or 3.1 is reported as it always was, also when it uses
what only 3.2 has: `in: querystring` is a parameter that is in none of the
places, and every key below is an unknown key, or a key that is not followed,
as before. What else 3.2 adds, and kiln has no place for, is reported as
`openapi::dropped` in a document of 3.2, at the key and once for each kind, and
is never a version error:

| 3.2 | What kiln does |
| --- | --- |
| `query` of a path (the QUERY method) | Dropped, with its operation |
| `additionalOperations` of a path | Dropped, with the operations |
| `itemSchema`, `itemEncoding`, `prefixEncoding` and `encoding` of a media type | Dropped; a media type with only `itemSchema` has no schema |
| `summary`, `parent` and `kind` of a tag | Dropped, as `summary` is in 3.0 and 3.1; the comment of the service is the `description`, or else the `summary` |
| `name` of a server | Dropped; the `url` is kept as ever |
| `$self` of the document | Dropped; a `$ref` is read relative to the file |
| `style: cookie` of a parameter | Dropped, as every `style` is |
| `deprecated` and `oauth2MetadataUrl` of a security scheme | Dropped |
| the flow `deviceAuthorization` | Dropped; the other flows are kept |
| `defaultMapping` of a discriminator | Dropped |
| `dataValue` and `serializedValue` of an example, `nodeType` of an XML object | Dropped, as are all examples and `xml` |

A media type that is a `$ref` to `components.mediaTypes` is followed in a
document of 3.2, and not in one of 3.0 or 3.1.

## Numbers

OpenAPI has no field numbers, and the graph needs them. The order in the
document would give others to what follows a property that is added. So a
number comes from the name alone: it is the FNV-1a hash of the field's name,
modulo 2^29 - 1, plus one, avoiding 19000 to 19999. The same holds for the
values of an enum. When two names of one message get the same number, which
happens about once in some hundred million pairs, the later name in the
alphabet takes the next free one.

So adding, removing or reordering properties changes no other number, and
`--against` reports only what really changed. Renaming a property is a new
number. For a client of JSON that is what it is: the old key is gone and a new
one is there, so it is reported as removed. Nobody sends these numbers; they are
only how the graph tells fields apart.

## Breaking changes

`--against` works as for protos: with a git revision, the document is read as it
was in that commit, and with a directory, the file of the same name in it. A
file can also be given. The old document is compared under the package of the
new one, since the title and the version are no part of what a client uses, and
a new title should not look like an API that is gone. Whether a change only
warns is decided by the old version, as for protos: in `1.0.0-beta` it does.

## What is dropped

The graph has no place for some of what a document says, such as `examples`,
responses that are errors or are 1xx other than `101`, headers of responses that are not a `101`, `x-`
extensions of objects that make no node. A `format`, `nullable` or `null` of a schema that is no property and no parameter, such as the value of a map, has no place either, and an entry of a `discriminator` mapping that names no branch. This holds for each use: a `format` that a field has in one place and a map value, a nested list item or a union of several branches has not, is reported. So is a `discriminator` that no `oneof` has. Each is reported once
as `openapi::dropped`, with the number of
places it is in, so nothing is lost in silence.

| Code | Severity | Meaning |
| --- | --- | --- |
| `openapi::input` | error | A file that cannot be read |
| `openapi::syntax` | error | A file that is no YAML or JSON |
| `openapi::duplicate-key` | error | An object with a key twice |
| `openapi::version` | error | A version other than Swagger 2.0, OpenAPI 3.0, 3.1 and 3.2, or no OpenAPI document |
| `openapi::invalid` | error | A part that is not what OpenAPI asks for |
| `openapi::unresolved-ref` | error | A `$ref` to something that is not there |
| `openapi::remote-ref` | error | A `$ref` to a URL |
| `openapi::cycle` | error | A schema that is defined as itself |
| `openapi::unsupported` | warning | Something the graph holds otherwise than it is meant |
| `openapi::conflict` | warning | Parts of an `allOf` that disagree |
| `openapi::dropped` | note | Something the graph has no place for |
| `openapi::renamed` | note | A name that was taken |
| `openapi::kept` | note | Something kept in a member of its own, such as a `101` response |

Every node of the graph points at the exact text of the document it comes from,
in YAML as in JSON.
