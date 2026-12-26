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
  comment?: string; // the comment before it, without its markers; for a file, the one before its syntax or edition statement
  options?: Option[]; // the options that have no member of their own
  span?: Span; // the whole declaration
  name_span?: Span; // only its name
  source_name?: string; // the name as written in the source, only when it differs from the last part of name
  source_extensions?: SourceExtension[]; // the "x-" keys of the OpenAPI object it came from, in the order written
}

/** One "x-" key of an OpenAPI object. */
interface SourceExtension {
  name: string; // the key as written, such as "x-immutable"
  value: any; // its value as JSON, unchanged
  span?: Span;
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
  json_format?: "allow" | "legacy_best_effort"; // protobuf: features.json_format in the file; see below
  imports?: FileImport[];
  messages?: Message[];
  enums?: Enum[];
  services?: Service[];
  extensions?: Field[];
  resources?: Resource[]; // only those of google.api.resource_definition
  info?: Info; // OpenAPI: the info object, as written
  servers?: Server[]; // OpenAPI: all the servers, in order
  security_schemes?: SecurityScheme[]; // OpenAPI
  scalars?: Scalar[]; // GraphQL: the custom scalars
}

interface Info {
  title?: string;
  version?: string;
  summary?: string;
  description?: string;
  terms_of_service?: string;
  contact?: Contact;
  license?: License;
}

interface Contact {
  name?: string;
  url?: string;
  email?: string;
}

interface License {
  name?: string;
  identifier?: string;
  url?: string;
}

interface Server {
  url: string;
  description?: string;
  variables?: ServerVariable[];
}

interface ServerVariable {
  name: string;
  default?: string;
  enum?: string[];
  description?: string;
}

interface SecurityScheme {
  name: string;
  type: string; // "apiKey", "http", "oauth2", "openIdConnect" or "mutualTLS"
  description?: string;
  location?: string; // the "in" of OpenAPI: where an API key is sent
  parameter_name?: string; // the "name" of OpenAPI: the header, query or cookie of an API key
  scheme?: string; // such as "bearer"
  bearer_format?: string;
  open_id_connect_url?: string;
  flows?: OAuthFlow[];
}

interface OAuthFlow {
  flow: string; // the key as written, such as "clientCredentials"
  authorization_url?: string;
  token_url?: string;
  refresh_url?: string;
  scopes?: Scope[];
}

interface Scope {
  name: string;
  description?: string;
}

/** A custom scalar of GraphQL. Its name is the full name. */
interface Scalar extends Node {
  specified_by?: string; // the URL of its @specifiedBy directive
}

interface FileImport {
  path: string;
  public?: boolean; // who imports this file sees that one too
  option?: boolean; // "import option": only for the options it declares
}

interface Message extends Node {
  local?: boolean; // other files cannot use it
  json_format?: "allow" | "legacy_best_effort"; // set when it is not that of the file
  resource?: Resource; // its google.api.resource
  fields?: Field[];
  oneofs?: Oneof[];
  messages?: Message[]; // nested in it
  enums?: Enum[];
  extensions?: Field[]; // declared in it; they can extend any message
  extendable?: Numbers[]; // the field numbers left for extensions
  reserved?: Numbers[];
  reserved_names?: string[];
  synthetic?: boolean; // kiln made it for a request or a response: it is not in the source
  source_kind?: string; // GraphQL: "object", "interface", "input" or "union"
  implements?: string[]; // GraphQL: the names of the interfaces it implements
}

interface Oneof {
  name: string; // the short name, such as "shape"
  synthetic?: boolean; // made by the compiler for an optional field of proto3
  discriminator?: Discriminator; // OpenAPI
  comment?: string; // as for a Node
  options?: Option[]; // as for a Node: the options of the oneof, such as a custom one
  span?: Span;
  name_span?: Span;
}

/** Tells which member of a oneof a value is. */
interface Discriminator {
  property: string; // the property that tells
  mapping?: DiscriminatorMapping[];
}

interface DiscriminatorMapping {
  value: string; // a value of the property
  field: string; // the name of the field of the oneof that it selects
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
  unverified?: boolean; // strings that parsers do not check to be UTF-8; see below
  location?: string; // OpenAPI: where a parameter is, "path", "query", "header", "cookie" or "querystring"
  format?: string; // OpenAPI: the "format" as written, also when kiln maps it to a type
  nullable?: boolean; // OpenAPI: null is allowed
  scalar_name?: string; // GraphQL: the name of the custom scalar it is declared with
  arguments?: Field[]; // GraphQL: the arguments of a field below the root; see below
}

/** The field holds the name of a resource. One of the two is set. */
interface Reference {
  type?: string; // the type of that resource, or "*"
  child_type?: string; // the resource is a parent of this type
}

interface Enum extends Node {
  local?: boolean;
  closed?: boolean; // numbers that are none of its values are refused
  json_format?: "allow" | "legacy_best_effort"; // set when it is not that of the file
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
  http?: HttpRule[]; // google.api.http, then its additional bindings; see below for what is an error
  signatures?: string[][]; // google.api.method_signature, as lists of fields
  long_running?: LongRunning; // google.longrunning.operation_info
  source_path?: string; // OpenAPI: the path as written under "paths"
  tags?: string[]; // OpenAPI: all the tags of the operation, as written
  summary?: string; // OpenAPI: as written
  description?: string; // OpenAPI: as written
  security?: SecurityRequirement[]; // OpenAPI: the alternatives in effect; see below
  upgrade?: Upgrade; // OpenAPI: the 101 response of the operation; see below
}

/** The 101 response of an OpenAPI operation, which switches protocols. Input, output and streaming of the method do not change. */
interface Upgrade {
  protocol?: string; // in lower case, only when the document states it; see below
  description?: string; // the description of the response, as written
  headers?: ResponseHeader[]; // the headers of the response in document order, as written
  frame?: string; // the name of the message that the content schema is, when it is one in the graph
  frame_schema?: any; // else the content schema as written, as JSON
}

/** One header of a response, as written. */
interface ResponseHeader {
  name: string;
  description?: string;
  required?: boolean;
  deprecated?: boolean;
  schema?: any; // its schema as written, as JSON
}

/** All its schemes are needed together. One with no schemes means no authentication. */
interface SecurityRequirement {
  schemes?: SchemeUse[];
}

interface SchemeUse {
  name: string; // the name of a scheme in security_schemes
  scopes?: string[];
}

interface HttpRule {
  verb: string; // "GET", or the kind of a custom pattern
  path: string; // such as "/v1/{name=shelves/*/books/*}"
  body?: string; // a field of the request, or "*" for all of it
  response_body?: string;
  variables?: PathVariable[]; // what the path binds, in the order written
}

/** One variable of a path: {name=shelves/*} binds "name" to "shelves/*". */
interface PathVariable {
  field: string; // the request field, "book.name" for a nested one
  template: string; // as written after "=", and "*" when there is none
}

/** google.longrunning.operation_info. The types are as written: relative to the package of the method unless fully qualified. */
interface LongRunning {
  response_type?: string;
  metadata_type?: string;
  response_type_name?: string; // the full name of the message response_type resolves to; left out when none does
  metadata_type_name?: string; // the same for metadata_type
}

/** A resource. Its name is its type, such as "library.acme.com/Book". */
interface Resource extends Node {
  patterns?: string[];
  singular?: string;
  plural?: string;
  name_field?: string; // as written; left out when not set, and then the name field is "name"
  history?: string; // the enum name as written, such as "ORIGINALLY_SINGLE_PATTERN"
  style?: string[]; // the enum names as written, such as "DECLARATIVE_FRIENDLY"
}
```

kiln refuses a `google.api.http` binding that no server can serve as written,
with `kiln::ir-build::bad-option`, and writes no graph: a rule with no pattern
or an empty path, a path that does not parse, a path variable that names no
field of the request, passes through a field that is not a message or is
repeated, or binds a map, repeated or message field (a well-known type of
`google.protobuf` is allowed), a `body` or `response_body` that names no
field or a nested path, an `additional_bindings` inside an
`additional_bindings`, and two bindings of one service that match the same
requests with neither more specific. A `body` or `response_body` of any type
at the top level is allowed, as `google/api/http.proto` allows it, and so is
a streaming method; a plugin that cannot serve those refuses them itself.

The graph of an OpenAPI document or a GraphQL schema has the same shape.
[openapi.md](openapi.md) and [graphql.md](graphql.md) say what becomes what,
where the numbers come from, and which fields have no `json_name`. There a file
can come before one it imports, when the two refer to each other.

A `map` is one field, and the entry message that protobuf makes for it is not
listed. A name can be that of a declaration in an imported file, which is in
`files` only with `--deps`.

What an edition says with `features` is resolved, as it is for proto2 and
proto3: field presence is in `cardinality`, and `expanded`, `delimited`,
`closed` and `unverified` are the rest. A reader need not decode the raw
`features` option, walk the parents or know the defaults of an edition.
`unverified` is set for a string that parsers do not check to be UTF-8: every
string of proto2, and in an edition the ones under
`features.utf8_validation = NONE`, whether the field or its file says so. On
a `map` it is set when the keys or the values are strings.

`json_format` of a file is `features.json_format` as it holds there:
`legacy_best_effort` for every file of proto2 and proto3, where two fields
of a message may have one JSON name, and `allow` for an edition unless the
file says otherwise. A message or an enum has the member only when another
value holds for it than for its file, because it or a message around it says
so. So the value for a declaration is its own `json_format`, or else that of
its file.

## What the source says

A proto cannot say some of what an OpenAPI document or a GraphQL schema does.
These members are only there for such an input: a proto input never has any of
them, so its JSON is the same as before. They are in this JSON only, not in the
text form of `--emit=ir`.

- `source_name` is the name as written, such as an `operationId`, a tag, a
  schema or a property. It is set only when it differs from the last part of
  `name`. A message that kiln made has none.
- `source_extensions` keeps the `x-` keys of the OpenAPI object a node came
  from, in the order written. `value` is the JSON of the key, unchanged.
- `info`, `servers` and `security_schemes` of a file are those of the OpenAPI
  document. `location` is the `in` and `parameter_name` the `name` of
  OpenAPI; `flow` is the key as written.
- `security` of a method is the alternatives in effect: its own, else those of
  the document. An alternative with no schemes stays in the list, as `{}`.
- `upgrade` of a method is its `101` response, such as the switch to a
  WebSocket. `protocol` is set only when the document states it: the `Upgrade`
  header of the response (name in any case) has a schema with `const`, with
  one `enum` value, or with a `default`, and else a header named
  `Sec-WebSocket-Accept`, `Sec-WebSocket-Protocol` or
  `Sec-WebSocket-Extensions` says `websocket`. It is never read from a
  description. `frame` is the message that the content schema refers to, when
  that is one in the graph, and else `frame_schema` is the schema as written. No
  node is made for it. `headers` keep `Upgrade` too. The input, the output and
  the streaming of the method are as without it.
- `arguments` of a GraphQL field are fields too, but they are not among the
  fields of a message: they are written only here.

## Options

Every node has its options: a file, message, field, oneof, enum, enum value,
service, method and extension. kiln does not know the options of others, so it
hands them over as they are. The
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
