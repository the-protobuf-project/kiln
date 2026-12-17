/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Making, reading and freeing a plugin, and kiln_run.
 */
/* POSIX: posix_spawn, mkdtemp, setenv, popen. */
#if defined(__APPLE__)
#define _DARWIN_C_SOURCE
#elif !defined(_WIN32)
#define _XOPEN_SOURCE 700
#endif
#include <errno.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#ifdef _WIN32
#include <fcntl.h>
#include <io.h>
#define read _read
#else
#include <unistd.h>
#endif

#include "google/protobuf/compiler/plugin.upb.h"
#include "internal.h"

kiln_status kiln_plugin_new(kiln_plugin **out) {
  if (!out) return KILN_ERR_INVALID_ARGUMENT;
  *out = NULL;
  kiln_plugin *p = calloc(1, sizeof(*p));
  if (!p) return KILN_ERR_NO_MEMORY;
  p->arena = upb_Arena_New();
  if (!p->arena) {
    free(p);
    return KILN_ERR_NO_MEMORY;
  }
  *out = p;
  return KILN_OK;
}

void kiln_plugin_free(kiln_plugin *p) {
  if (!p) return;
  for (size_t i = 0; i < p->out_count; i++) {
    free(p->out[i].name);
    free(p->out[i].content);
  }
  free(p->out);
  free(p->failure);
  free(p->write_error);
  free(p->response);
  free(p->load_error);
  free(p->last_error);
  upb_Arena_Free(p->arena);
  free(p);
}

kiln_status kiln_plugin_read(kiln_plugin *p, const uint8_t *data, size_t len) {
  if (!p || (!data && len)) return kiln_set_error(p, KILN_ERR_INVALID_ARGUMENT, "kiln_plugin_read: no plugin or no data");
  if (p->read) return kiln_set_error(p, KILN_ERR_STATE, "the plugin has read a request already");
  const char *raw = kiln_arena_str(p->arena, (const char *)data, len);
  if (!raw) return kiln_set_error(p, KILN_ERR_NO_MEMORY, "out of memory");
  /* Strings alias the copy, which lives as long as the arena. */
  google_protobuf_compiler_CodeGeneratorRequest *req = google_protobuf_compiler_CodeGeneratorRequest_new(p->arena);
  if (!req) return kiln_set_error(p, KILN_ERR_NO_MEMORY, "out of memory");
  upb_DecodeStatus st = upb_Decode(raw, len, UPB_UPCAST(req), &google__protobuf__compiler__CodeGeneratorRequest_msg_init,
                                   NULL, kUpb_DecodeOption_AliasString, p->arena);
  if (st != kUpb_DecodeStatus_Ok) {
    return kiln_set_error(p, KILN_ERR_PARSE, "stdin holds no CodeGeneratorRequest: %s", upb_DecodeStatus_String(st));
  }
  p->raw = raw;
  p->raw_len = len;
  p->request = req;
  kiln_status s = kiln_request_index(p);
  if (s != KILN_OK) return s;
  kiln_read_attachment(p);
  p->read = true;
  return kiln_ok(p);
}

kiln_status kiln_read_fd(int fd, uint8_t **out, size_t *len) {
  size_t cap = 1 << 16, n = 0;
  uint8_t *buf = malloc(cap);
  if (!buf) return KILN_ERR_NO_MEMORY;
  for (;;) {
    if (n == cap) {
      uint8_t *bigger = realloc(buf, cap * 2);
      if (!bigger) {
        free(buf);
        return KILN_ERR_NO_MEMORY;
      }
      buf = bigger;
      cap *= 2;
    }
    long got = (long)read(fd, buf + n, (unsigned)(cap - n));
    if (got < 0 && errno == EINTR) continue;
    if (got < 0) {
      free(buf);
      return KILN_ERR_IO;
    }
    if (got == 0) break;
    n += (size_t)got;
  }
  *out = buf;
  *len = n;
  return KILN_OK;
}

kiln_status kiln_plugin_read_stdin(kiln_plugin *p) {
  if (!p) return KILN_ERR_INVALID_ARGUMENT;
  uint8_t *data;
  size_t len;
#ifdef _WIN32
  _setmode(0, _O_BINARY);
#endif
  kiln_status s = kiln_read_fd(0, &data, &len);
  if (s == KILN_ERR_IO) return kiln_set_error(p, s, "reading stdin: %s", strerror(errno));
  if (s != KILN_OK) return kiln_set_error(p, s, "out of memory");
  s = kiln_plugin_read(p, data, len);
  free(data);
  return s;
}

int kiln_run(kiln_generate_fn generate, void *user_data) {
  kiln_plugin *p;
  if (kiln_plugin_new(&p) != KILN_OK) {
    fprintf(stderr, "kiln plugin: out of memory\n");
    return 1;
  }
  int code = 0;
  if (kiln_plugin_read_stdin(p) != KILN_OK) {
    fprintf(stderr, "kiln plugin: %s\n", kiln_last_error(p));
    code = 1;
  } else {
    if (generate && generate(p, user_data) != 0) {
      const char *why = kiln_last_error(p);
      kiln_fail(p, *why ? why : "the plugin failed");
    }
    if (kiln_response_write_stdout(p) != KILN_OK) {
      fprintf(stderr, "kiln plugin: %s\n", kiln_last_error(p));
      code = 1;
    }
  }
  kiln_plugin_free(p);
  return code;
}
