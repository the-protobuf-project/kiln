/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * kiln/abi.h: the C interface of kiln's plugin contract.
 *
 * A kiln plugin is an ordinary protoc plugin, a program named protoc-gen-NAME
 * that reads a CodeGeneratorRequest on stdin and writes a
 * CodeGeneratorResponse on stdout. This library reads the request, gives the
 * files to generate, the parameters, the editions, the raw descriptors, and
 * kiln's API graph (kiln.ir.v1) and facts (kiln.facts.v1) as JSON; it
 * collects the files the plugin writes and writes the response.
 * docs/plugins.md in kiln's repository describes the contract.
 *
 * The JSON is handed over as bytes. The library has no JSON parser: use the
 * one your project already uses.
 *
 * Stability. Within major version 1 of this header, functions and enum
 * values are only added; none is removed or changed, so a program built
 * against 1.x runs with any later 1.y library. Every symbol starts with
 * kiln_ or KILN_. No struct layout is part of the interface: a kiln_plugin,
 * kiln_header or kiln_naming_set is an opaque handle, made and freed only by
 * this library. Check kiln_abi_version() at run time when you need a
 * function added after 1.0.
 *
 * Ownership. A pointer that a function returns is owned by the handle it
 * came from, and stays valid until that handle is freed, unless the
 * function says "the caller frees it with kiln_free". Strings are UTF-8 and
 * end in a NUL byte; where a length is given, it does not count the NUL.
 * Input pointers are only read during the call, and copied when kept.
 *
 * Errors. Functions that can fail return a kiln_status. When one is not
 * KILN_OK, kiln_last_error(handle) says why, in English, until the next
 * call on the handle.
 *
 * Threads. A handle may be used by one thread at a time. Different handles
 * are independent.
 */
#ifndef KILN_ABI_H
#define KILN_ABI_H

#include <stddef.h>
#include <stdint.h>

/* KILN_API marks the functions the library exports. Define KILN_ABI_SHARED
 * when you link the shared library on Windows. */
#if defined(_WIN32) || defined(__CYGWIN__)
#if defined(KILN_ABI_BUILDING_SHARED)
#define KILN_API __declspec(dllexport)
#elif defined(KILN_ABI_SHARED)
#define KILN_API __declspec(dllimport)
#else
#define KILN_API
#endif
#elif defined(__GNUC__) || defined(__clang__)
#define KILN_API __attribute__((visibility("default")))
#else
#define KILN_API
#endif

/* The version of this header: major, minor and patch, and the three as one
 * number, 10000 * major + 100 * minor + patch. */
#define KILN_ABI_VERSION_MAJOR 1
#define KILN_ABI_VERSION_MINOR 3
#define KILN_ABI_VERSION_PATCH 0
#define KILN_ABI_VERSION \
  (KILN_ABI_VERSION_MAJOR * 10000 + KILN_ABI_VERSION_MINOR * 100 + KILN_ABI_VERSION_PATCH)

#ifdef __cplusplus
extern "C" {
#endif

/* kiln_status is what a function that can fail returns. */
typedef enum kiln_status {
  KILN_OK = 0,
  KILN_ERR_INVALID_ARGUMENT = 1, /* a NULL handle, an index out of range, ... */
  KILN_ERR_NO_MEMORY = 2,        /* an allocation failed */
  KILN_ERR_IO = 3,               /* reading stdin or writing stdout failed */
  KILN_ERR_PARSE = 4,            /* the bytes are no request, or no Context */
  KILN_ERR_STATE = 5,            /* called out of order, such as before a read */
  KILN_ERR_NO_KILN = 6,          /* the plugin needs kiln, and it is not installed */
  KILN_ERR_KILN_FAILED = 7,      /* kiln ran, and failed or wrote no Context */
  KILN_ERR_FORMAT = 8,           /* kiln sent a graph or facts in a format this library does not know */
  KILN_ERR_UNSUPPORTED = 9,      /* not possible on this platform */
  KILN_ERR_NO_MATCH = 10,        /* a path does not match a route; added in 1.2 */
  KILN_ERR_OLD_KILN = 11         /* kiln is older than the plugin's minimum; added in 1.3 */
} kiln_status;

/* kiln_edition has the values of google.protobuf.Edition. */
typedef enum kiln_edition {
  KILN_EDITION_UNKNOWN = 0,
  KILN_EDITION_PROTO2 = 998,
  KILN_EDITION_PROTO3 = 999,
  KILN_EDITION_2023 = 1000,
  KILN_EDITION_2024 = 1001,
  KILN_EDITION_MAX = 0x7FFFFFFF
} kiln_edition;

/* kiln_header_field names a part of a generated file's header; see
 * kiln_header_set. */
typedef enum kiln_header_field {
  KILN_HEADER_TOOL = 0,           /* the plugin's name, such as "protoc-gen-docs" */
  KILN_HEADER_PROJECT = 1,        /* the last line, such as "docs - https://..." */
  KILN_HEADER_PLUGIN_VERSION = 2, /* the plugin's version */
  KILN_HEADER_COMPILER = 3,       /* such as "kiln v0.4.0"; see kiln_compiler */
  KILN_HEADER_PROTOC_VERSION = 4, /* protoc's version, used when COMPILER is empty */
  KILN_HEADER_SOURCE = 5,         /* the proto file or files the output comes from */
  KILN_HEADER_DATABASE = 6,       /* a database name */
  KILN_HEADER_SCHEMA_LABEL = 7,   /* "schema" (the default) or "schemas" */
  KILN_HEADER_SCHEMA = 8          /* a schema name, or a list of them */
} kiln_header_field;

/* kiln_plugin is one run of a plugin: the request it read and the response
 * it writes. */
typedef struct kiln_plugin kiln_plugin;

/* kiln_header is the header of a generated file, as abi/go/header writes it. */
typedef struct kiln_header kiln_header;

/* kiln_naming_set is a set of names already taken; see kiln_naming_unique. */
typedef struct kiln_naming_set kiln_naming_set;

/* kiln_gonames is the Go names that protoc-gen-go writes for one request;
 * see kiln_gonames_new. Added in 1.2. */
typedef struct kiln_gonames kiln_gonames;

/* kiln_gonames_kind names what kiln_gonames_name looks up. */
typedef enum kiln_gonames_kind {
  KILN_GONAMES_MESSAGE = 0,   /* the Go type: "Book", "Book_Chapter" */
  KILN_GONAMES_ENUM = 1,      /* the Go type, named as a message is */
  KILN_GONAMES_VALUE = 2,     /* the constant of an enum value: "Color_COLOR_RED" */
  KILN_GONAMES_FIELD = 3,     /* the struct field, and as ident its oneof wrapper */
  KILN_GONAMES_ONEOF = 4,     /* the struct field, and as ident its interface */
  KILN_GONAMES_EXTENSION = 5, /* the Go name, and as ident its variable: "E_Hint" */
  KILN_GONAMES_SERVICE = 6,   /* the Go name of a service */
  KILN_GONAMES_METHOD = 7     /* the Go name of a method */
} kiln_gonames_kind;

/* kiln_route is a path template of google.api.http, compiled for matching;
 * see kiln_route_parse. Added in 1.2. */
typedef struct kiln_route kiln_route;

/* kiln_route_segment is the kind of one segment of a compiled route. */
typedef enum kiln_route_segment {
  KILN_ROUTE_LITERAL = 0, /* a fixed path component */
  KILN_ROUTE_SINGLE = 1,  /* "*": one path component */
  KILN_ROUTE_MULTI = 2    /* "**": zero or more, only last */
} kiln_route_segment;

/* kiln_route_pair is two routes of a set, by index, and a path that both
 * match; see kiln_routes_conflicts. */
typedef struct kiln_route_pair {
  size_t first, second;
  char *example;
} kiln_route_pair;

/* kiln_generate_fn is the plugin's code for kiln_run. It returns 0 when it
 * succeeds; any other value fails the run, with the message given to
 * kiln_fail or else a generic one. */
typedef int (*kiln_generate_fn)(kiln_plugin *plugin, void *user_data);

/* ---- Versions ---- */

/* kiln_abi_version returns KILN_ABI_VERSION of the library that runs, which
 * may be newer than the header the program was built with. */
KILN_API uint32_t kiln_abi_version(void);

/* kiln_free frees a string or buffer that a kiln_ function says the caller
 * frees. NULL is fine. */
KILN_API void kiln_free(void *ptr);

/* kiln_status_name returns the name of a status, such as "KILN_ERR_PARSE".
 * The string is static. */
KILN_API const char *kiln_status_name(kiln_status status);

/* ---- The run ---- */

/* kiln_run reads the request from stdin, calls generate, and writes the
 * response to stdout. It returns the exit status for main: 0, or 1 when
 * stdin or stdout fail, after printing why to stderr. A failure of generate
 * goes into the response, where protoc, buf and kiln report it. */
KILN_API int kiln_run(kiln_generate_fn generate, void *user_data);

/* kiln_plugin_new makes an empty plugin into *out. Free it with
 * kiln_plugin_free. */
KILN_API kiln_status kiln_plugin_new(kiln_plugin **out);

/* kiln_plugin_free frees the plugin and everything it returned. NULL is
 * fine. */
KILN_API void kiln_plugin_free(kiln_plugin *plugin);

/* kiln_last_error returns why the last call on the plugin failed, or "".
 * NULL gives "". */
KILN_API const char *kiln_last_error(const kiln_plugin *plugin);

/* kiln_plugin_read reads an encoded request, as kiln, protoc or buf send it,
 * from len bytes at data, which it copies. A plugin reads once. */
KILN_API kiln_status kiln_plugin_read(kiln_plugin *plugin, const uint8_t *data, size_t len);

/* kiln_plugin_read_stdin reads the request from stdin. */
KILN_API kiln_status kiln_plugin_read_stdin(kiln_plugin *plugin);

/* kiln_strip_context returns, in *out and *out_len, the request of len
 * bytes at data without kiln's Context, and with every other field as it
 * is: the request as protoc sends it. A plugin that hands its request to
 * another program sends this. A plugin that changed its request, such as by
 * adding files, reads this into a new plugin with kiln_plugin_read: that
 * plugin then has kiln make a Context for every file of it, when first
 * asked (abi/go's NewGen). On Windows, where the library cannot yet run
 * kiln, that plugin's kiln_ir and kiln_facts are KILN_ERR_UNSUPPORTED. Free
 * *out with kiln_free. Added in 1.2. */
KILN_API kiln_status kiln_strip_context(const uint8_t *data, size_t len, uint8_t **out, size_t *out_len);

/* ---- The request ---- */

/* kiln_request_raw returns the request as it came, *len bytes. */
KILN_API const uint8_t *kiln_request_raw(const kiln_plugin *plugin, size_t *len);

/* kiln_parameter returns the parameter string, such as "a=1,b". It is "" when
 * there is none. len may be NULL. */
KILN_API const char *kiln_parameter(const kiln_plugin *plugin, size_t *len);

/* kiln_param returns the value of key in the parameter, split at commas
 * into KEY=VALUE pairs with spaces trimmed; a pair with no "=" has the
 * value "", and a key given twice keeps its last value. It returns NULL
 * when key is not there. */
KILN_API const char *kiln_param(const kiln_plugin *plugin, const char *key);

/* kiln_param_count returns the number of distinct keys in the parameter. */
KILN_API size_t kiln_param_count(const kiln_plugin *plugin);

/* kiln_param_key and kiln_param_value return the key and value at index,
 * in the order each key first appears, or NULL when index is out of range. */
KILN_API const char *kiln_param_key(const kiln_plugin *plugin, size_t index);
KILN_API const char *kiln_param_value(const kiln_plugin *plugin, size_t index);

/* kiln_file_to_generate_count returns how many files the plugin is asked to
 * generate code for, and kiln_file_to_generate the path of one, in the
 * request's order, or NULL when index is out of range. */
KILN_API size_t kiln_file_to_generate_count(const kiln_plugin *plugin);
KILN_API const char *kiln_file_to_generate(const kiln_plugin *plugin, size_t index);

/* kiln_file_count returns how many files the request holds (its
 * proto_file): the files to generate and everything they import, a file
 * after the ones it imports. */
KILN_API size_t kiln_file_count(const kiln_plugin *plugin);

/* kiln_file_name returns the path of the file at index, or NULL. */
KILN_API const char *kiln_file_name(const kiln_plugin *plugin, size_t index);

/* kiln_file_index returns the index of the file at path, or -1. */
KILN_API ptrdiff_t kiln_file_index(const kiln_plugin *plugin, const char *path);

/* kiln_file_descriptor returns the file at index as an encoded
 * google.protobuf.FileDescriptorProto, *len bytes, or NULL. When the
 * request has source_file_descriptors, the file to generate is taken from
 * there, with the options kept only in source. */
KILN_API const uint8_t *kiln_file_descriptor(const kiln_plugin *plugin, size_t index, size_t *len);

/* kiln_edition_of returns the edition of the file at path: proto2 and proto3
 * are KILN_EDITION_PROTO2 and KILN_EDITION_PROTO3. It is KILN_EDITION_UNKNOWN
 * for a file the request does not hold. */
KILN_API kiln_edition kiln_edition_of(const kiln_plugin *plugin, const char *path);

/* kiln_edition_name returns the name of an edition, such as "EDITION_2023".
 * The string is static. */
KILN_API const char *kiln_edition_name(kiln_edition edition);

/* kiln_compiler returns the program that runs the plugin and its version,
 * for the header of a generated file: "kiln v0.4.0" under kiln, "protoc
 * v6.31.1" under protoc or buf when the request says, and "" when it does
 * not. It never runs kiln. */
KILN_API const char *kiln_compiler(const kiln_plugin *plugin);

/* ---- kiln's Context: the API graph and the facts ---- */

/* kiln_attached reports whether the request came with kiln's Context, that
 * is, whether kiln runs the plugin: 1 or 0. */
KILN_API int kiln_attached(const kiln_plugin *plugin);

/* kiln_context_load gets kiln's Context: the one kiln attached, or, under
 * protoc and buf, the one that the kiln program makes from the request's
 * descriptors. That program is the one the KILN environment variable names,
 * or else kiln on PATH. The Context it makes is kept in a cache, which the
 * KILN_PLUGIN_CACHE environment variable places or turns off ("off"), as
 * the Go and Rust helpers do. It runs once; later calls return the same
 * result. The functions below call it, so a plugin need not. */
KILN_API kiln_status kiln_context_load(kiln_plugin *plugin);

/* kiln_ir returns the API graph, as the JSON of kiln.ir.v1 that
 * "kiln --emit=ir-json --deps" writes, in *data and *len. */
KILN_API kiln_status kiln_ir(kiln_plugin *plugin, const uint8_t **data, size_t *len);

/* kiln_facts returns the facts, as the JSON of kiln.facts.v1 that
 * "kiln --emit=facts --deps" writes, in *data and *len. */
KILN_API kiln_status kiln_facts(kiln_plugin *plugin, const uint8_t **data, size_t *len);

/* kiln_ir_file returns the graph of the file at path, the JSON object of a
 * File of kiln.ir.v1 as kiln_ir holds it, in *data and *len, so a plugin
 * parses only the files it reads; NULL and 0 when the Context has no such
 * file. A Context from an older kiln does not say where each file is: then
 * it returns KILN_ERR_UNSUPPORTED, and the plugin reads kiln_ir whole.
 * Added in 1.1. */
KILN_API kiln_status kiln_ir_file(kiln_plugin *plugin, const char *path, const uint8_t **data, size_t *len);

/* kiln_facts_file returns the facts of the nodes declared in the file at
 * path, as a JSON document of kiln.facts.v1 that holds only them, in the
 * order of kiln_facts, in *data and *len; a document with no nodes when the
 * Context has no such file. Like kiln_ir_file, it returns
 * KILN_ERR_UNSUPPORTED for a Context from an older kiln. Added in 1.1. */
KILN_API kiln_status kiln_facts_file(kiln_plugin *plugin, const char *path, const uint8_t **data, size_t *len);

/* kiln_context_kiln_version returns the version of kiln that made the
 * Context, such as "0.4.0", into *version. */
KILN_API kiln_status kiln_context_kiln_version(kiln_plugin *plugin, const char **version);

/* kiln_context_file_count returns, in *count, how many files the Context
 * names; kiln_context_file returns the path and edition of one. */
KILN_API kiln_status kiln_context_file_count(kiln_plugin *plugin, size_t *count);
KILN_API kiln_status kiln_context_file(kiln_plugin *plugin, size_t index, const char **path,
                                       kiln_edition *edition);

/* ---- The response ---- */

/* kiln_set_editions sets the editions the plugin supports, both included.
 * KILN_EDITION_UNKNOWN keeps the default: proto2 to 2024. */
KILN_API kiln_status kiln_set_editions(kiln_plugin *plugin, kiln_edition minimum, kiln_edition maximum);

/* kiln_set_no_editions says the plugin supports no editions at all. The
 * response then has neither FEATURE_SUPPORTS_EDITIONS nor a range, as that
 * of a plugin written before editions, and protoc, buf and kiln refuse a
 * file of an edition in their words for that. Added in 1.2. */
KILN_API kiln_status kiln_set_no_editions(kiln_plugin *plugin);

/* kiln_set_minimum_kiln sets the oldest kiln the plugin works with, such as
 * "0.4.5": the first kiln that sends every member of the graph and facts it
 * reads. Members added to kiln.ir.v1 and kiln.facts.v1 keep the format, so
 * an older kiln sends the format the plugin reads without them. Call it
 * before the Context is loaded. The Context of an older kiln then fails to
 * load, and kiln_ir, kiln_facts and the others return KILN_ERR_OLD_KILN,
 * with both versions in kiln_last_error. A Context with no version, as
 * kiln plugin test makes, passes, and so does one from a kiln built from a
 * checkout, whose version is 0.0.0 with a pre-release ("0.0.0-dev"). NULL or "" checks nothing; a
 * minimum that is no version is KILN_ERR_INVALID_ARGUMENT. The string is
 * copied. Options.MinimumKiln in abi/go. Added in 1.3. */
KILN_API kiln_status kiln_set_minimum_kiln(kiln_plugin *plugin, const char *minimum);

/* kiln_set_keep_duplicates hands back every file that the plugin writes
 * under a name it wrote before, and leaves the name to the host, as a plugin
 * made with protogen does: protoc fails the run, buf warns and keeps the
 * first. Without it, a name written twice fails the run in the plugin's
 * words. Options.KeepDuplicates in abi/go. Added in 1.3. */
KILN_API kiln_status kiln_set_keep_duplicates(kiln_plugin *plugin);

/* kiln_check_kiln is the check of kiln_set_minimum_kiln, for a plugin that
 * reads a Context itself: KILN_ERR_OLD_KILN when kiln, a version that kiln
 * sent, is older than minimum, KILN_ERR_INVALID_ARGUMENT when minimum is no
 * version, and KILN_OK otherwise, also for a kiln version that is NULL,
 * empty or no version. plugin.CheckKiln in abi/go. Added in 1.3. */
KILN_API kiln_status kiln_check_kiln(const char *kiln, const char *minimum);

/* kiln_write adds a file to the response: name, relative to the output
 * directory with forward slashes, and len bytes of content. Both are
 * copied. Writing one name twice fails the run, unless
 * kiln_set_keep_duplicates says to leave it to the host. */
KILN_API kiln_status kiln_write(kiln_plugin *plugin, const char *name, const uint8_t *content, size_t len);

/* kiln_fail fails the run with message, which protoc, buf and kiln print.
 * The first message counts. */
KILN_API kiln_status kiln_fail(kiln_plugin *plugin, const char *message);

/* kiln_response encodes the response into *data and *len: the error, if
 * the run failed, or else the files. */
KILN_API kiln_status kiln_response(kiln_plugin *plugin, const uint8_t **data, size_t *len);

/* kiln_response_write_stdout writes the response to stdout. */
KILN_API kiln_status kiln_response_write_stdout(kiln_plugin *plugin);

/* ---- Headers of generated files ---- */

/* kiln_header_new returns an empty header, or NULL when out of memory. Free
 * it with kiln_header_free. */
KILN_API kiln_header *kiln_header_new(void);

/* kiln_header_free frees a header. NULL is fine. */
KILN_API void kiln_header_free(kiln_header *header);

/* kiln_header_set sets a part of the header to value, which is copied; NULL
 * or "" leaves the part out. TOOL starts as "protoc-gen-unknown". A line
 * break in PROJECT or COMPILER becomes a space. */
KILN_API kiln_status kiln_header_set(kiln_header *header, kiln_header_field field, const char *value);

/* kiln_header_add_note adds a line, written before the project line. */
KILN_API kiln_status kiln_header_add_note(kiln_header *header, const char *note);

/* kiln_header_render returns the header with each line after prefix: "//"
 * for C, Go or Rust, "--" for SQL, "#" for YAML. It has no final newline,
 * and is byte for byte what abi/go/header writes. The caller frees it with
 * kiln_free. NULL when out of memory. */
KILN_API char *kiln_header_render(const kiln_header *header, const char *prefix);

/* ---- Names ----
 *
 * These are abi/go/naming in C, with the same results for ASCII names; other
 * bytes are copied as they are. Each returns a new string that the caller
 * frees with kiln_free, or NULL when s is NULL or memory runs out. */

/* kiln_naming_go_name turns snake_case into Go PascalCase with Go's
 * acronyms: "author_id" is "AuthorID". */
KILN_API char *kiln_naming_go_name(const char *s);

/* kiln_naming_camel turns snake_case into camelCase: "author_id" is
 * "authorID". */
KILN_API char *kiln_naming_camel(const char *s);

/* kiln_naming_lower_first lowers the first letter: "BookAuthor" is
 * "bookAuthor". */
KILN_API char *kiln_naming_lower_first(const char *s);

/* kiln_naming_snake turns PascalCase or camelCase into snake_case:
 * "HTTPServer" is "http_server". */
KILN_API char *kiln_naming_snake(const char *s);

/* kiln_naming_upper_snake turns a name into SCREAMING_SNAKE_CASE:
 * "focusTime" is "FOCUS_TIME". */
KILN_API char *kiln_naming_upper_snake(const char *s);

/* kiln_naming_go_package turns a name into a Go package name:
 * "bookstore_v1" is "bookstorev1". */
KILN_API char *kiln_naming_go_package(const char *s);

/* kiln_naming_ident puts "_" before s when it does not start with a letter
 * or "_": "9S" is "_9S", "" is "_". */
KILN_API char *kiln_naming_ident(const char *s);

/* kiln_naming_plural returns the English plural of a snake_case noun:
 * "cancellation_policy" is "cancellation_policies". */
KILN_API char *kiln_naming_plural(const char *s);

/* kiln_naming_snake_plural is kiln_naming_plural of kiln_naming_snake:
 * "BookAuthor" is "book_authors". */
KILN_API char *kiln_naming_snake_plural(const char *s);

/* kiln_naming_go_doc turns a description into Go comment lines, each
 * "\t// " and a line; "" for a blank description. */
KILN_API char *kiln_naming_go_doc(const char *s);

/* kiln_naming_rust_ident returns s as a Rust identifier: "type" is
 * "r#type", "self" is "self_". */
KILN_API char *kiln_naming_rust_ident(const char *s);

/* kiln_naming_go_pb_name returns the Go name that protoc-gen-go writes,
 * without acronyms: "author_id" is "AuthorId", "Book.Inner" is
 * "Book_Inner". gonames.CamelCase in abi/go. Added in 1.2. */
KILN_API char *kiln_naming_go_pb_name(const char *s);

/* kiln_naming_go_keyword, kiln_naming_rust_keyword and
 * kiln_naming_ts_keyword return 1 when s is a keyword of Go, of Rust 2024,
 * or of TypeScript and strict JavaScript, and 0 when not. */
KILN_API int kiln_naming_go_keyword(const char *s);
KILN_API int kiln_naming_rust_keyword(const char *s);
KILN_API int kiln_naming_ts_keyword(const char *s);

/* kiln_naming_set_new returns an empty set of names, or NULL when out of
 * memory. Free it with kiln_naming_set_free. */
KILN_API kiln_naming_set *kiln_naming_set_new(void);

/* kiln_naming_set_free frees a set. NULL is fine. */
KILN_API void kiln_naming_set_free(kiln_naming_set *set);

/* kiln_naming_unique returns base, or base with the smallest number from 2
 * up that is not in used ("name2"), and adds it to used. */
KILN_API char *kiln_naming_unique(kiln_naming_set *used, const char *base);

/* kiln_naming_go_file turns a type name into a Go file name: "VenueKind"
 * is "venue_kind.go". When the last word is one Go reads as a build
 * constraint, guard is added ("foo_windows_enum.go"); the name is made
 * unique in used. */
KILN_API char *kiln_naming_go_file(const char *name, const char *guard, kiln_naming_set *used);

/* ---- Path templates of google.api.http ----
 *
 * The same as abi/go/httprule and the module httprule of kiln-abi, held to
 * the same answers by abi/testdata/httprule.json. Added in 1.2. */

/* kiln_route_parse parses and compiles a path template into *out, which
 * kiln_route_free frees. A template that does not parse is KILN_ERR_PARSE,
 * with the byte offset of what is wrong in *error_pos and a message, with
 * the template and a caret, in *error, which kiln_free frees. error_pos and
 * error may be NULL. Besides the grammar it holds that "**" is last, that a
 * variable holds no variable, and that no field is captured twice. */
KILN_API kiln_status kiln_route_parse(const char *tmpl, kiln_route **out, size_t *error_pos, char **error);

/* kiln_route_free frees a route. NULL is fine. */
KILN_API void kiln_route_free(kiln_route *route);

/* kiln_route_template returns the template as written, kiln_route_string
 * its source form ("{name}" for "{name=*}"; free it with kiln_free), and
 * kiln_route_verb the custom verb without its colon, or "". */
KILN_API const char *kiln_route_template(const kiln_route *route);
KILN_API char *kiln_route_string(const kiln_route *route);
KILN_API const char *kiln_route_verb(const kiln_route *route);

/* kiln_route_segment_count and kiln_route_segment_at give the segments to
 * match, variables expanded; *literal is set for a literal. */
KILN_API size_t kiln_route_segment_count(const kiln_route *route);
KILN_API kiln_route_segment kiln_route_segment_at(const kiln_route *route, size_t index, const char **literal);

/* kiln_route_capture_count and kiln_route_capture give where each variable
 * is: its field path, dotted, is returned, and it captures segments *start
 * up to *end, or to the end of the path when *end is -1. */
KILN_API size_t kiln_route_capture_count(const kiln_route *route);
KILN_API const char *kiln_route_capture(const kiln_route *route, size_t index, size_t *start, ptrdiff_t *end);

/* kiln_route_set_method sets the HTTP method, such as "GET", and
 * kiln_route_set_source where the route comes from, which messages and the
 * order of kiln_routes_sort use. Routes of other methods never overlap.
 * Both are "" until set, and both are copied. */
KILN_API kiln_status kiln_route_set_method(kiln_route *route, const char *method);
KILN_API kiln_status kiln_route_set_source(kiln_route *route, const char *source);
KILN_API const char *kiln_route_method(const kiln_route *route);
KILN_API const char *kiln_route_source(const kiln_route *route);

/* kiln_route_match matches the count segments of a path, split on "/" and
 * still percent-encoded, and the custom verb, "" or NULL for none. values
 * has a slot for each capture, which gets its value: as written, or
 * percent-decoded but for %2F when decode is nonzero. Free each with
 * kiln_free. lengths, which may be NULL, gets the length of each value,
 * which a decoded %00 makes longer than strlen says. A path that does not
 * match is KILN_ERR_NO_MATCH, and a value that does not decode is
 * KILN_ERR_PARSE, with the capture in *bad_capture (bad_capture may be
 * NULL). Whatever the result, a slot that gets no value is NULL. */
KILN_API kiln_status kiln_route_match(const kiln_route *route, const char *const *segs, size_t count, const char *verb,
                                      int decode, char **values, size_t *lengths, size_t *bad_capture);

/* kiln_decode_segment percent-decodes one segment into *out, which kiln_free
 * frees, and its length into *out_len, which may be NULL; %00 decodes to a
 * NUL byte inside it. %2F stays as written. A bad escape, or bytes that are
 * not UTF-8, are KILN_ERR_PARSE. */
KILN_API kiln_status kiln_decode_segment(const char *segment, char **out, size_t *out_len);

/* kiln_route_overlaps returns 1 when one request could match both routes,
 * and 0 when not. kiln_route_compare returns -1 when a is the more
 * specific, 1 when b is, and 0 when neither: the first position where they
 * differ decides, a literal before "*", before the end of the route, before
 * "**"; then a custom verb goes first. */
KILN_API int kiln_route_overlaps(const kiln_route *a, const kiln_route *b);
KILN_API int kiln_route_compare(const kiln_route *a, const kiln_route *b);

/* kiln_routes_conflicts lists the pairs of routes that overlap with
 * nothing to decide between them, and kiln_routes_shadowed those that
 * overlap where one wins, which is first. Free *pairs with
 * kiln_route_pairs_free. */
KILN_API kiln_status kiln_routes_conflicts(kiln_route *const *routes, size_t n, kiln_route_pair **pairs, size_t *count);
KILN_API kiln_status kiln_routes_shadowed(kiln_route *const *routes, size_t n, kiln_route_pair **pairs, size_t *count);
KILN_API void kiln_route_pairs_free(kiln_route_pair *pairs, size_t count);

/* kiln_routes_sort sorts routes the more specific first, the order to
 * match in, and routes that compare equal by their source. */
KILN_API void kiln_routes_sort(kiln_route **routes, size_t n);

/* ---- The Go names of protoc-gen-go ----
 *
 * The same as abi/go/gonames and the module gonames of kiln-abi, held to the
 * names of protoc-gen-go v1.36 by abi/testdata/gonames. Added in 1.2. */

/* kiln_gonames_new reads the parameter and the files of an encoded request,
 * such as kiln_request_raw gives, into *out, which kiln_gonames_free frees.
 * It reads what protoc-gen-go reads: go_package, and the parameters
 * M<file>=<import path>[;<package>], module= and paths=. Where
 * protoc-gen-go refuses, it is KILN_ERR_PARSE with protoc-gen-go's words in
 * *error, which kiln_free frees; error may be NULL. */
KILN_API kiln_status kiln_gonames_new(const uint8_t *request, size_t len, kiln_gonames **out, char **error);

/* kiln_gonames_free frees the names. NULL is fine. */
KILN_API void kiln_gonames_free(kiln_gonames *names);

/* kiln_gonames_file returns 1 and what protoc-gen-go decides for the file at
 * path: the import path and the name of its Go package, the name of its
 * generated files without ".pb.go", and the variable of its descriptor,
 * such as "File_library_v1_book_proto", in that package. It returns 0 for a
 * file that is neither generated nor imported by one. Any out argument may
 * be NULL; the strings live as long as names. */
KILN_API int kiln_gonames_file(const kiln_gonames *names, const char *path, const char **import_path,
                               const char **package_name, const char **filename_prefix, const char **descriptor);

/* kiln_gonames_output returns in *out, which kiln_free frees, the name to
 * write a generated file under: with module=, the module and a slash taken
 * off. A name outside the module is KILN_ERR_INVALID_ARGUMENT. */
KILN_API kiln_status kiln_gonames_output(const kiln_gonames *names, const char *name, char **out);

/* kiln_gonames_name returns the Go name of what full_name declares, or NULL:
 * a message, enum, extension or service by its full protobuf name, and an
 * enum value, field, oneof or method by the full name of what holds it, a
 * dot, and its own name ("library.v1.Book.author_id"). *ident gets the type
 * or variable made for it, which is the name itself where there is none,
 * and *import_path its package. ident and import_path may be NULL. */
KILN_API const char *kiln_gonames_name(const kiln_gonames *names, kiln_gonames_kind kind, const char *full_name,
                                       const char **ident, const char **import_path);

/* kiln_gonames_alias returns the second constant that protoc-gen-go writes
 * for an enum value under STRIP_ENUM_PREFIX_GENERATE_BOTH, or NULL. */
KILN_API const char *kiln_gonames_alias(const kiln_gonames *names, const char *value_full_name);

/* kiln_gonames_sanitized returns s as protoc-gen-go makes a package name of
 * it: "my-pkg" is "my_pkg" and "go" is "_go". Free it with kiln_free. */
KILN_API char *kiln_gonames_sanitized(const char *s);

#ifdef __cplusplus
}
#endif

#endif /* KILN_ABI_H */
