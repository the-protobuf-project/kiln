/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * The response: editions, files, the error, and writing it.
 */
#include <errno.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#ifdef _WIN32
#include <fcntl.h>
#include <io.h>
#endif

#include "google/protobuf/compiler/plugin.upb.h"
#include "internal.h"

/* FEATURE_PROTO3_OPTIONAL, and FEATURE_SUPPORTS_EDITIONS */
#define PROTO3_OPTIONAL 1
#define SUPPORTS_EDITIONS 2

kiln_status kiln_set_editions(kiln_plugin *p, kiln_edition minimum, kiln_edition maximum) {
  if (!p) return KILN_ERR_INVALID_ARGUMENT;
  p->min_edition = minimum;
  p->max_edition = maximum;
  return kiln_ok(p);
}

kiln_status kiln_set_no_editions(kiln_plugin *p) {
  if (!p) return KILN_ERR_INVALID_ARGUMENT;
  p->no_editions = true;
  return kiln_ok(p);
}

kiln_status kiln_set_keep_duplicates(kiln_plugin *p) {
  if (!p) return KILN_ERR_INVALID_ARGUMENT;
  p->keep_duplicates = true;
  return kiln_ok(p);
}

kiln_status kiln_fail(kiln_plugin *p, const char *message) {
  if (!p || !message) return kiln_set_error(p, KILN_ERR_INVALID_ARGUMENT, "kiln_fail: no plugin or no message");
  if (!p->failure && !(p->failure = kiln_dup(message))) return kiln_set_error(p, KILN_ERR_NO_MEMORY, "out of memory");
  return kiln_ok(p);
}

kiln_status kiln_write(kiln_plugin *p, const char *name, const uint8_t *content, size_t len) {
  if (!p || !name || (!content && len)) {
    return kiln_set_error(p, KILN_ERR_INVALID_ARGUMENT, "kiln_write: no plugin, name or content");
  }
  for (size_t i = 0; i < p->out_count; i++) {
    if (!p->keep_duplicates && strcmp(p->out[i].name, name) == 0 && !p->write_error) {
      kiln_buf b = {0};
      kiln_buf_adds(&b, "the plugin wrote ");
      kiln_buf_adds(&b, name);
      kiln_buf_adds(&b, " twice");
      p->write_error = kiln_buf_finish(&b);
    }
  }
  if (p->out_count == p->out_cap) {
    size_t cap = p->out_cap ? p->out_cap * 2 : 16;
    kiln_out_file *out = realloc(p->out, cap * sizeof(*out));
    if (!out) return kiln_set_error(p, KILN_ERR_NO_MEMORY, "out of memory");
    p->out = out;
    p->out_cap = cap;
  }
  kiln_out_file *f = &p->out[p->out_count];
  f->name = kiln_dup(name);
  f->content = malloc(len ? len : 1);
  if (!f->name || !f->content) {
    free(f->name);
    free(f->content);
    return kiln_set_error(p, KILN_ERR_NO_MEMORY, "out of memory");
  }
  if (len) memcpy(f->content, content, len);
  f->len = len;
  p->out_count++;
  return kiln_ok(p);
}

static upb_StringView view(const char *s, size_t n) { return upb_StringView_FromDataAndSize(s, n); }

kiln_status kiln_response(kiln_plugin *p, const uint8_t **data, size_t *len) {
  if (!p || !data || !len) return kiln_set_error(p, KILN_ERR_INVALID_ARGUMENT, "kiln_response: no place for the result");
  upb_Arena *a = upb_Arena_New();
  if (!a) return kiln_set_error(p, KILN_ERR_NO_MEMORY, "out of memory");
  google_protobuf_compiler_CodeGeneratorResponse *r = google_protobuf_compiler_CodeGeneratorResponse_new(a);
  /* As in abi/go: the plugin's own failure first, then a file written
   * twice. */
  const char *failure = p->failure ? p->failure : p->write_error;
  kiln_status s = KILN_OK;
  if (!r) s = KILN_ERR_NO_MEMORY;
  if (s == KILN_OK) {
    google_protobuf_compiler_CodeGeneratorResponse_set_supported_features(
        r, p->no_editions ? PROTO3_OPTIONAL : PROTO3_OPTIONAL | SUPPORTS_EDITIONS);
    if (!p->no_editions) {
      google_protobuf_compiler_CodeGeneratorResponse_set_minimum_edition(r, p->min_edition ? p->min_edition : KILN_EDITION_PROTO2);
      google_protobuf_compiler_CodeGeneratorResponse_set_maximum_edition(r, p->max_edition ? p->max_edition : KILN_EDITION_2024);
    }
    if (failure) google_protobuf_compiler_CodeGeneratorResponse_set_error(r, view(failure, strlen(failure)));
    for (size_t i = 0; !failure && i < p->out_count && s == KILN_OK; i++) {
      google_protobuf_compiler_CodeGeneratorResponse_File *f = google_protobuf_compiler_CodeGeneratorResponse_add_file(r, a);
      if (!f) {
        s = KILN_ERR_NO_MEMORY;
        break;
      }
      google_protobuf_compiler_CodeGeneratorResponse_File_set_name(f, view(p->out[i].name, strlen(p->out[i].name)));
      google_protobuf_compiler_CodeGeneratorResponse_File_set_content(f, view(p->out[i].content, p->out[i].len));
    }
  }
  size_t n = 0;
  char *bytes = s == KILN_OK ? google_protobuf_compiler_CodeGeneratorResponse_serialize(r, a, &n) : NULL;
  free(p->response);
  p->response = bytes ? malloc(n ? n : 1) : NULL;
  if (p->response) memcpy(p->response, bytes, n);
  upb_Arena_Free(a);
  if (!p->response) return kiln_set_error(p, KILN_ERR_NO_MEMORY, "out of memory");
  p->response_len = n;
  *data = (const uint8_t *)p->response;
  *len = n;
  return kiln_ok(p);
}

kiln_status kiln_response_write_stdout(kiln_plugin *p) {
  const uint8_t *data;
  size_t len;
  kiln_status s = kiln_response(p, &data, &len);
  if (s != KILN_OK) return s;
#ifdef _WIN32
  _setmode(_fileno(stdout), _O_BINARY);
#endif
  if (fwrite(data, 1, len, stdout) != len || fflush(stdout) != 0) {
    return kiln_set_error(p, KILN_ERR_IO, "writing stdout: %s", strerror(errno));
  }
  return KILN_OK;
}
