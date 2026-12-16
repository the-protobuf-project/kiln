# The API graph as JSON

`kiln --emit=ir-json` writes the API graph: what the protos declare, with the
standard `google.api` options already decoded. It is meant for programs outside
kiln, such as a code generator.

```console
$ kiln --emit=ir-json=api.json --emit=facts=facts.json
```

The graph says what is written. What follows from it, such as whether a method
only reads, is in the [facts](facts.md). A node here and one there are the same
when they have the same kind, name and file.

Nothing is written when the protos have errors. Only the files you asked for are
included; `--deps` adds the ones they import.

## Shape

A member with `?` is left out when it is empty or `false`.

```ts
interface Document {
  version: "kiln.ir.v1";
  files: File[]; // a file comes after the ones it imports
}

/** What every declaration has. */
interface Node {
  name: string; // the full name, the type of a resource, or the path of a file
  file?: string; // the file it is written in, when that is not the one it is listed under
  comment?: string; // the comment before it, without its markers
  options?: Option[]; // the options that have no member of their own
  span?: Span; // the whole declaration
  name_span?: Span; // only its name
}

interface Option {
  name: string; // "deprecated", or the full name of an extension
  number: number; // its field number in the options message
  value: string; // the value as protobuf writes it, in base64; see below
  span?: Span;
}

/** A place in the file the node is in. The end is the place after the last character. */
interface Span {
  start: Position;
  end: Position;
}

interface Position {
  line: number; // from 1
  column: number; // from 1, in bytes
  offset: number; // from 0, in bytes
}

interface File extends Node {
  package?: string;
  syntax: string; // "proto2", "proto3", "editions", "openapi" or "graphql"
  edition?: string; // such as "2024", or the version of OpenAPI, such as "3.1"
  imports?: FileImport[];
  messages?: Message[];
  enums?: Enum[];
  services?: Service[];
  extensions?: Field[];
  resources?: Resource[]; // only those of google.api.resource_definition
}

interface FileImport {
  path: string;
  public?: boolean; // who imports this file sees that one too
  option?: boolean; // "import option": only for the options it declares
}

interface Message extends Node {
  local?: boolean; // other files cannot use it
  resource?: Resource; // its google.api.resource
  fields?: Field[];
  oneofs?: Oneof[];
  messages?: Message[]; // nested in it
  enums?: Enum[];
  extensions?: Field[]; // declared in it; they can extend any message
  extendable?: Numbers[]; // the field numbers left for extensions
  reserved?: Numbers[];
  reserved_names?: string[];
}

interface Oneof {
  name: string;
  synthetic?: boolean; // made by the compiler for an optional field of proto3
}

/** From first to last, both included. */
interface Numbers {
  first: number;
  last: number;
}

interface Field extends Node {
  extends?: string; // for an extension, the message it extends
  number: number;
  type: string; // a type of proto such as "int32", or "message" or "enum"
  type_name?: string; // which message or enum
  cardinality: string; // "singular", "optional", "repeated" or "map"
  map_key?: string; // the type of a map's keys; type is that of its values
  json_name?: string; // absent when its value is not under a key of its own
  oneof?: string; // the oneof it is in
  default?: string; // the default it declares, which can be ""
  behavior?: string[]; // google.api.field_behavior, such as "output_only"
  reference?: Reference; // google.api.resource_reference
  required?: boolean; // "required" of proto2, not field_behavior
  expanded?: boolean; // a list of numbers that is not packed
  delimited?: boolean; // a group
}

/** The field holds the name of a resource. One of the two is set. */
interface Reference {
  type?: string; // the type of that resource, or "*"
  child_type?: string; // the resource is a parent of this type
}

interface Enum extends Node {
  local?: boolean;
  closed?: boolean; // numbers that are none of its values are refused
  values?: EnumValue[];
  reserved?: Numbers[];
  reserved_names?: string[];
}

interface EnumValue extends Node {
  number: number;
  json_name?: string; // what it is in JSON, when that is not its name
}

interface Service extends Node {
  default_host?: string;
  oauth_scopes?: string[];
  methods?: Method[];
}

interface Method extends Node {
  input: string; // the name of the request message
  output: string;
  client_streaming?: boolean;
  server_streaming?: boolean;
  http?: HttpRule[]; // google.api.http, then its additional bindings
  signatures?: string[][]; // google.api.method_signature, as lists of fields
  long_running?: LongRunning; // google.longrunning.operation_info
}

interface HttpRule {
  verb: string; // "GET", or the kind of a custom pattern
  path: string; // such as "/v1/{name=shelves/*/books/*}"
  body?: string; // a field of the request, or "*" for all of it
  response_body?: string;
}

interface LongRunning {
  response_type?: string;
  metadata_type?: string;
}

/** A resource. Its name is its type, such as "library.acme.com/Book". */
interface Resource extends Node {
  patterns?: string[];
  singular?: string;
  plural?: string;
}
```

The graph of an OpenAPI document or a GraphQL schema has the same shape.
[openapi.md](openapi.md) and [graphql.md](graphql.md) say what becomes what,
where the numbers come from, and which fields have no `json_name`. There a file
can come before one it imports, when the two refer to each other.

A `map` is one field, and the entry message that protobuf makes for it is not
listed. A name can be that of a declaration in an imported file, which is in
`files` only with `--deps`.

## Options

kiln does not know the options of others, so it hands them over as they are. The
bytes of `value` depend on the type of the option:

| Type | Bytes |
| --- | --- |
| message | Its fields, so decode them as that message |
| `string`, `bytes` | The text or the bytes themselves |
| `bool`, `enum` and whole numbers | One varint |
| `float`, `double`, `fixed32` and the like | Four or eight bytes, the lowest first |

## Changes

Within `kiln.ir.v1`, members are only added, so ignore what you do not know.
Removing or changing one means a new version.
