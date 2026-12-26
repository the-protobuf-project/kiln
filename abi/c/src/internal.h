/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * What the files of the library share. Nothing here is part of the ABI.
 */
#ifndef KILN_ABI_INTERNAL_H
#define KILN_ABI_INTERNAL_H

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

#include "kiln/abi.h"
#include "upb/mem/arena.h"

/* kiln_buf is a growing string. After a failed allocation it stays failed,
 * and kiln_buf_finish returns NULL. */
typedef struct kiln_buf {
  char *data;
  size_t len, cap;
  bool failed;
} kiln_buf;

void kiln_buf_add(kiln_buf *b, const char *s, size_t n);
void kiln_buf_adds(kiln_buf *b, const char *s);
void kiln_buf_addc(kiln_buf *b, char c);
/* kiln_buf_finish returns the string, which the caller frees, or NULL. */
char *kiln_buf_finish(kiln_buf *b);

/* kiln_file_info is one file of the request. */
typedef struct kiln_file_info {
  const char *name;
  kiln_edition edition;
  const uint8_t *descriptor;
  size_t descriptor_len;
} kiln_file_info;

/* kiln_out_file is one file of the response. */
typedef struct kiln_out_file {
  char *name;
  char *content;
  size_t len;
} kiln_out_file;

/* kiln_context holds kiln's Context once loaded, in the plugin's arena. */
typedef struct kiln_context {
  const char *kiln_version;
  const uint8_t *ir, *facts;
  size_t ir_len, facts_len;
  size_t file_count;
  const char **file_paths;
  kiln_edition *file_editions;
  /* file_msgs are the Context's files, which say where each file's part of
   * ir and facts is; indexed is set when they do. */
  const struct kiln_plugin_v1_File *const *file_msgs;
  bool indexed;
} kiln_context;

struct kiln_plugin {
  upb_Arena *arena;
  bool read;
  const char *raw;
  size_t raw_len;
  const struct google_protobuf_compiler_CodeGeneratorRequest *request;
  const char *parameter;
  size_t parameter_len;
  size_t param_count;
  const char **param_keys, **param_values;
  size_t gen_count;
  const char **gen;
  size_t file_count;
  kiln_file_info *files;
  const char *compiler;
  /* sent is the Context that came with the request, or NULL. */
  const struct kiln_plugin_v1_Context *sent;
  bool loaded;
  kiln_status load_status;
  char *load_error;
  kiln_context context;
  /* The response. */
  kiln_edition min_edition, max_edition;
  bool no_editions;
  /* min_kiln is the oldest kiln the plugin works with, or NULL. */
  const char *min_kiln;
  bool keep_duplicates;
  kiln_out_file *out;
  size_t out_count, out_cap;
  char *failure, *write_error;
  /* The encoded response, made by kiln_response. */
  char *response;
  size_t response_len;
  char *last_error;
};

/* kiln_set_error records why a call failed and returns status. */
kiln_status kiln_set_error(kiln_plugin *p, kiln_status status, const char *fmt, ...)
#if defined(__GNUC__) || defined(__clang__)
    __attribute__((format(printf, 3, 4)))
#endif
    ;
/* kiln_ok clears the last error and returns KILN_OK. */
kiln_status kiln_ok(kiln_plugin *p);
/* kiln_check_minimum fails with KILN_ERR_OLD_KILN when kiln, the version of
 * a Context, is older than the plugin's minimum (version.c). */
kiln_status kiln_check_minimum(kiln_plugin *p, const char *kiln);

/* kiln_arena_str copies n bytes into the arena and adds a NUL. */
const char *kiln_arena_str(upb_Arena *a, const char *s, size_t n);
/* kiln_dup copies a NUL-terminated string with malloc. */
char *kiln_dup(const char *s);

/* kiln_request_index fills the lists of the plugin from its request. */
kiln_status kiln_request_index(kiln_plugin *p);
/* kiln_read_attachment finds the Context that came with the request. */
void kiln_read_attachment(kiln_plugin *p);
/* kiln_descriptor_set encodes the request's files as a
 * google.protobuf.FileDescriptorSet, for kiln. The caller frees it. */
uint8_t *kiln_descriptor_set(const kiln_plugin *p, size_t *len);
/* kiln_run_kiln has kiln make the Context of the request and returns it,
 * encoded, in *out (freed by the caller). */
kiln_status kiln_run_kiln(kiln_plugin *p, uint8_t **out, size_t *out_len);
/* kiln_read_all reads a whole stream into a malloc'd buffer. */
kiln_status kiln_read_fd(int fd, uint8_t **out, size_t *len);

#ifndef _WIN32
/* kiln_find_kiln returns, in *out, the kiln to run, which the caller
 * frees: the one KILN names, or kiln on PATH. */
kiln_status kiln_find_kiln(kiln_plugin *p, char **out);
/* kiln_failed records that kiln failed, with its wait status (-1 when it
 * did not start) and what it said. */
kiln_status kiln_failed(kiln_plugin *p, const char *kiln, int status, const char *said, size_t said_len);
/* kiln_run_files runs a kiln that cannot read stdin, on the descriptor set
 * written to a temporary file. */
kiln_status kiln_run_files(kiln_plugin *p, const char *kiln, const uint8_t *set, size_t set_len, uint8_t **out,
                           size_t *out_len);

/* kiln_cache is the cache entry of one key; see cache.c. */
typedef struct kiln_cache kiln_cache;
/* kiln_cache_open returns the entry for set as kiln makes it, or NULL when
 * the cache is off or the key cannot be known. */
kiln_cache *kiln_cache_open(const char *kiln, const uint8_t *set, size_t set_len);
/* kiln_cache_get returns the value of the entry in *out (freed by the
 * caller), or false. */
bool kiln_cache_get(kiln_cache *c, uint8_t **out, size_t *len);
void kiln_cache_put(kiln_cache *c, const uint8_t *value, size_t len);
void kiln_cache_drop(kiln_cache *c);
void kiln_cache_free(kiln_cache *c);
#endif

/* kiln_wire_varint reads a varint at *pos, below len, and moves past it. */
bool kiln_wire_varint(const uint8_t *data, size_t len, size_t *pos, uint64_t *v);
/* kiln_wire_field_end returns where the field at start ends, a group with
 * all it holds, and sets *number; 0 when it does not decode (wire.c). */
size_t kiln_wire_field_end(const uint8_t *data, size_t len, size_t start, uint32_t *number);

#endif
