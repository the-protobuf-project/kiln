/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Reading the request: parameters, files, editions, descriptors.
 */
#include <stdio.h>
#include <string.h>

#include "google/protobuf/compiler/plugin.upb.h"
#include "google/protobuf/descriptor.upb.h"
#include "internal.h"

typedef google_protobuf_FileDescriptorProto fdp;

/* edition_of returns the edition of a file, as abi/go's Gen.Edition does. */
static kiln_edition edition_of(const fdp *f) {
  upb_StringView syntax = google_protobuf_FileDescriptorProto_syntax(f);
  if (syntax.size == 0 || (syntax.size == 6 && memcmp(syntax.data, "proto2", 6) == 0)) return KILN_EDITION_PROTO2;
  if (syntax.size == 6 && memcmp(syntax.data, "proto3", 6) == 0) return KILN_EDITION_PROTO3;
  return (kiln_edition)google_protobuf_FileDescriptorProto_edition(f);
}

static bool same(upb_StringView a, upb_StringView b) {
  return a.size == b.size && (a.size == 0 || memcmp(a.data, b.data, a.size) == 0);
}

static bool is_space(char c) { return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f'; }

/* add_param adds one KEY=VALUE pair, or sets the value of a key seen
 * before. */
static kiln_status add_param(kiln_plugin *p, const char *s, size_t n, size_t *cap) {
  while (n && is_space(*s)) s++, n--;
  while (n && is_space(s[n - 1])) n--;
  if (!n) return KILN_OK;
  const char *eq = memchr(s, '=', n);
  size_t klen = eq ? (size_t)(eq - s) : n;
  const char *key = kiln_arena_str(p->arena, s, klen);
  const char *value = eq ? kiln_arena_str(p->arena, eq + 1, n - klen - 1) : "";
  if (!key || !value) return KILN_ERR_NO_MEMORY;
  for (size_t i = 0; i < p->param_count; i++) {
    if (strcmp(p->param_keys[i], key) == 0) {
      p->param_values[i] = value;
      return KILN_OK;
    }
  }
  if (p->param_count == *cap) {
    size_t c = *cap ? *cap * 2 : 8;
    const char **keys = upb_Arena_Malloc(p->arena, c * sizeof(char *));
    const char **values = upb_Arena_Malloc(p->arena, c * sizeof(char *));
    if (!keys || !values) return KILN_ERR_NO_MEMORY;
    if (p->param_count) {
      memcpy(keys, p->param_keys, p->param_count * sizeof(char *));
      memcpy(values, p->param_values, p->param_count * sizeof(char *));
    }
    p->param_keys = keys;
    p->param_values = values;
    *cap = c;
  }
  p->param_keys[p->param_count] = key;
  p->param_values[p->param_count++] = value;
  return KILN_OK;
}

static kiln_status index_params(kiln_plugin *p) {
  upb_StringView param = google_protobuf_compiler_CodeGeneratorRequest_parameter(p->request);
  p->parameter = kiln_arena_str(p->arena, param.data, param.size);
  p->parameter_len = param.size;
  if (!p->parameter) return KILN_ERR_NO_MEMORY;
  size_t cap = 0, start = 0;
  for (size_t i = 0; param.size && i <= param.size; i++) {
    if (i == param.size || param.data[i] == ',') {
      if (add_param(p, param.data + start, i - start, &cap) != KILN_OK) return KILN_ERR_NO_MEMORY;
      start = i + 1;
    }
  }
  return KILN_OK;
}

/* index_compiler sets the compiler line, as abi/go's Gen.Compiler does. */
static kiln_status index_compiler(kiln_plugin *p) {
  p->compiler = "";
  if (!google_protobuf_compiler_CodeGeneratorRequest_has_compiler_version(p->request)) return KILN_OK;
  const google_protobuf_compiler_Version *v = google_protobuf_compiler_CodeGeneratorRequest_compiler_version(p->request);
  upb_StringView suffix = google_protobuf_compiler_Version_suffix(v);
  char line[96];
  int n = snprintf(line, sizeof line, "protoc v%d.%d.%d", (int)google_protobuf_compiler_Version_major(v),
                   (int)google_protobuf_compiler_Version_minor(v), (int)google_protobuf_compiler_Version_patch(v));
  kiln_buf b = {0};
  kiln_buf_add(&b, line, (size_t)n);
  if (suffix.size) {
    kiln_buf_addc(&b, '-');
    kiln_buf_add(&b, suffix.data, suffix.size);
  }
  char *s = kiln_buf_finish(&b);
  p->compiler = s ? kiln_arena_str(p->arena, s, strlen(s)) : NULL;
  kiln_free(s);
  return p->compiler ? KILN_OK : KILN_ERR_NO_MEMORY;
}

static kiln_status index_files(kiln_plugin *p) {
  size_t n, ns;
  const fdp *const *files = google_protobuf_compiler_CodeGeneratorRequest_proto_file(p->request, &n);
  const fdp *const *source = google_protobuf_compiler_CodeGeneratorRequest_source_file_descriptors(p->request, &ns);
  p->files = upb_Arena_Malloc(p->arena, (n ? n : 1) * sizeof(kiln_file_info));
  if (!p->files) return KILN_ERR_NO_MEMORY;
  for (size_t i = 0; i < n; i++) {
    const fdp *f = files[i];
    upb_StringView name = google_protobuf_FileDescriptorProto_name(f);
    for (size_t j = 0; j < ns; j++) {
      if (same(google_protobuf_FileDescriptorProto_name(source[j]), name)) f = source[j];
    }
    kiln_file_info *info = &p->files[i];
    info->name = kiln_arena_str(p->arena, name.data, name.size);
    info->edition = edition_of(files[i]);
    info->descriptor = (const uint8_t *)google_protobuf_FileDescriptorProto_serialize_ex(
        f, kUpb_EncodeOption_Deterministic, p->arena, &info->descriptor_len);
    if (!info->name || !info->descriptor) return KILN_ERR_NO_MEMORY;
  }
  p->file_count = n;
  return KILN_OK;
}

kiln_status kiln_request_index(kiln_plugin *p) {
  if (index_params(p) != KILN_OK || index_compiler(p) != KILN_OK || index_files(p) != KILN_OK) {
    return kiln_set_error(p, KILN_ERR_NO_MEMORY, "out of memory");
  }
  size_t n;
  const upb_StringView *gen = google_protobuf_compiler_CodeGeneratorRequest_file_to_generate(p->request, &n);
  p->gen = upb_Arena_Malloc(p->arena, (n ? n : 1) * sizeof(char *));
  if (!p->gen) return kiln_set_error(p, KILN_ERR_NO_MEMORY, "out of memory");
  for (size_t i = 0; i < n; i++) {
    p->gen[i] = kiln_arena_str(p->arena, gen[i].data, gen[i].size);
    if (!p->gen[i]) return kiln_set_error(p, KILN_ERR_NO_MEMORY, "out of memory");
    if (kiln_file_index(p, p->gen[i]) < 0) {
      return kiln_set_error(p, KILN_ERR_PARSE, "the request asks for %s, which it does not hold", p->gen[i]);
    }
  }
  p->gen_count = n;
  return KILN_OK;
}

uint8_t *kiln_descriptor_set(const kiln_plugin *p, size_t *len) {
  kiln_buf b = {0};
  for (size_t i = 0; i < p->file_count; i++) {
    /* Field 1 of FileDescriptorSet, length-delimited: the tag, the length
     * as a varint, the bytes. */
    char head[11];
    size_t n = 0, v = p->files[i].descriptor_len;
    head[n++] = 0x0a;
    do {
      head[n++] = (char)((v & 0x7f) | (v > 0x7f ? 0x80 : 0));
      v >>= 7;
    } while (v);
    kiln_buf_add(&b, head, n);
    kiln_buf_add(&b, (const char *)p->files[i].descriptor, p->files[i].descriptor_len);
  }
  *len = b.len;
  return (uint8_t *)kiln_buf_finish(&b);
}
