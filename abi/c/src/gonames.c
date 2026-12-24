/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * kiln_gonames_*: the Go names that protoc-gen-go writes, as abi/go/gonames
 * and the module gonames of kiln-abi give them.
 */
#include <stdarg.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include "gonames.h"
#include "internal.h"

const char *gn_printf(kiln_gonames *n, const char *fmt, ...) {
  va_list ap, again;
  va_start(ap, fmt);
  va_copy(again, ap);
  int len = vsnprintf(NULL, 0, fmt, ap);
  va_end(ap);
  char *out = len >= 0 ? upb_Arena_Malloc(n->arena, (size_t)len + 1) : NULL;
  if (out) vsnprintf(out, (size_t)len + 1, fmt, again);
  va_end(again);
  if (!out) n->oom = true;
  return out ? out : "";
}

bool gn_grow(kiln_gonames *n, void **arr, size_t *cap, size_t count, size_t size) {
  if (count < *cap) return true;
  size_t more = *cap ? *cap * 2 : 16;
  void *p = realloc(*arr, more * size);
  if (!p) return !(n->oom = true);
  *arr = p;
  *cap = more;
  return true;
}

const char *gn_pb_name(kiln_gonames *n, const char *s) {
  char *name = kiln_naming_go_pb_name(s);
  const char *out = name ? gn_printf(n, "%s", name) : (n->oom = true, "");
  kiln_free(name);
  return out;
}

const char *gn_view(kiln_gonames *n, upb_StringView v) {
  const char *s = kiln_arena_str(n->arena, v.data, v.size);
  if (!s) n->oom = true;
  return s ? s : "";
}

const char *gn_join(kiln_gonames *n, const char *scope, const char *name) {
  return scope[0] ? gn_printf(n, "%s.%s", scope, name) : name;
}

static fdp *by_name(fdp *const *files, size_t count, upb_StringView name) {
  for (size_t i = 0; i < count; i++) {
    upb_StringView f = google_protobuf_FileDescriptorProto_name(files[i]);
    if (f.size == name.size && (!f.size || memcmp(f.data, name.data, f.size) == 0)) return files[i];
  }
  return NULL;
}

/* add appends f to out after the files it imports, each once. */
static void add(kiln_gonames *n, fdp *f, fdp *const *files, size_t count, fdp **out, size_t *nout) {
  if (!f) return;
  for (size_t i = 0; i < *nout; i++) {
    if (out[i] == f) return;
  }
  out[(*nout)++] = f; /* marked as seen; moved after its imports below */
  size_t mark = *nout - 1, ndeps;
  const upb_StringView *deps = google_protobuf_FileDescriptorProto_dependency(f, &ndeps);
  for (size_t i = 0; i < ndeps; i++) add(n, by_name(files, count, deps[i]), files, count, out, nout);
  memmove(&out[mark], &out[mark + 1], (*nout - mark - 1) * sizeof *out);
  out[*nout - 1] = f;
}

fdp **gn_needed(kiln_gonames *n, const google_protobuf_compiler_CodeGeneratorRequest *req, size_t *nout) {
  size_t count, ngen;
  fdp *const *files = google_protobuf_compiler_CodeGeneratorRequest_proto_file(req, &count);
  const upb_StringView *gen = google_protobuf_compiler_CodeGeneratorRequest_file_to_generate(req, &ngen);
  fdp **needed = calloc(count ? count : 1, sizeof *needed);
  if (!needed) return (n->oom = true, NULL);
  /* With no file to generate, every file, in order; else each file to
   * generate after the files it imports. */
  for (size_t i = 0; i < (ngen ? ngen : count); i++) {
    if (ngen) {
      add(n, by_name(files, count, gen[i]), files, count, needed, nout);
    } else {
      needed[(*nout)++] = files[i];
    }
  }
  return needed;
}

static int by_key(const void *a, const void *b) {
  return strcmp(((const gn_entry *)a)->key, ((const gn_entry *)b)->key);
}

kiln_status kiln_gonames_new(const uint8_t *request, size_t len, kiln_gonames **out, char **error) {
  if (error) *error = NULL;
  if ((!request && len) || !out) return KILN_ERR_INVALID_ARGUMENT;
  *out = NULL;
  kiln_gonames *n = calloc(1, sizeof *n);
  if (!n || !(n->arena = upb_Arena_New())) {
    free(n);
    return KILN_ERR_NO_MEMORY;
  }
  google_protobuf_compiler_CodeGeneratorRequest *req =
      google_protobuf_compiler_CodeGeneratorRequest_parse((const char *)request, len, n->arena);
  const char *refusal = NULL;
  if (!req) refusal = "the request is no CodeGeneratorRequest";
  if (req && gn_params(n, req, &refusal)) {
    gn_strip(n, request, len);
    size_t count;
    const google_protobuf_FileDescriptorProto *const *files =
        google_protobuf_compiler_CodeGeneratorRequest_proto_file(req, &count);
    for (size_t i = 0; i < count && !n->oom; i++) {
      const gn_file *f = gn_find_file(n, gn_view(n, google_protobuf_FileDescriptorProto_name(files[i])));
      if (f) gn_walk(n, files[i], f->import_path);
    }
    if (n->nentries) qsort(n->entries, n->nentries, sizeof *n->entries, by_key);
  }
  if (n->oom || refusal) {
    kiln_status s = n->oom ? KILN_ERR_NO_MEMORY : KILN_ERR_PARSE;
    if (error && !n->oom) *error = kiln_dup(refusal);
    kiln_gonames_free(n);
    return s;
  }
  *out = n;
  return KILN_OK;
}

void kiln_gonames_free(kiln_gonames *n) {
  if (!n) return;
  free(n->files);
  free(n->entries);
  free(n->modes);
  upb_Arena_Free(n->arena);
  free(n);
}

int kiln_gonames_file(const kiln_gonames *n, const char *path, const char **import_path, const char **package_name,
                      const char **filename_prefix, const char **descriptor) {
  const gn_file *f = n && path ? gn_find_file(n, path) : NULL;
  if (!f) return 0;
  if (import_path) *import_path = f->import_path;
  if (package_name) *package_name = f->package;
  if (filename_prefix) *filename_prefix = f->prefix;
  if (descriptor) *descriptor = f->descriptor;
  return 1;
}

kiln_status kiln_gonames_output(const kiln_gonames *n, const char *name, char **out) {
  if (!n || !name || !out) return KILN_ERR_INVALID_ARGUMENT;
  *out = NULL;
  size_t m = strlen(n->module);
  if (m && (strncmp(name, n->module, m) != 0 || name[m] != '/')) return KILN_ERR_INVALID_ARGUMENT;
  *out = kiln_dup(m ? name + m + 1 : name);
  return *out ? KILN_OK : KILN_ERR_NO_MEMORY;
}

static const gn_entry *lookup(const kiln_gonames *n, kiln_gonames_kind kind, const char *full_name) {
  static const char *const kinds[] = {"message", "enum", "value", "field", "oneof", "extension", "service", "method"};
  if (!n || !full_name || (unsigned)kind >= sizeof kinds / sizeof kinds[0] || !n->nentries) return NULL;
  size_t len = strlen(kinds[kind]) + 1 + strlen(full_name) + 1;
  char *key = malloc(len);
  if (!key) return NULL;
  snprintf(key, len, "%s %s", kinds[kind], full_name);
  gn_entry want = {.key = key};
  const gn_entry *e = bsearch(&want, n->entries, n->nentries, sizeof *n->entries, by_key);
  free(key);
  return e;
}

const char *kiln_gonames_name(const kiln_gonames *n, kiln_gonames_kind kind, const char *full_name, const char **ident,
                              const char **import_path) {
  const gn_entry *e = lookup(n, kind, full_name);
  if (ident) *ident = e ? e->ident : NULL;
  if (import_path) *import_path = e ? e->import_path : NULL;
  return e ? e->name : NULL;
}

const char *kiln_gonames_alias(const kiln_gonames *n, const char *value_full_name) {
  const gn_entry *e = lookup(n, KILN_GONAMES_VALUE, value_full_name);
  return e ? e->alias : NULL;
}
