/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Versions, names of enums, errors, strings and buffers.
 */
#include <stdarg.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include "internal.h"

uint32_t kiln_abi_version(void) { return KILN_ABI_VERSION; }

void kiln_free(void *ptr) { free(ptr); }

const char *kiln_status_name(kiln_status status) {
  switch (status) {
    case KILN_OK: return "KILN_OK";
    case KILN_ERR_INVALID_ARGUMENT: return "KILN_ERR_INVALID_ARGUMENT";
    case KILN_ERR_NO_MEMORY: return "KILN_ERR_NO_MEMORY";
    case KILN_ERR_IO: return "KILN_ERR_IO";
    case KILN_ERR_PARSE: return "KILN_ERR_PARSE";
    case KILN_ERR_STATE: return "KILN_ERR_STATE";
    case KILN_ERR_NO_KILN: return "KILN_ERR_NO_KILN";
    case KILN_ERR_KILN_FAILED: return "KILN_ERR_KILN_FAILED";
    case KILN_ERR_FORMAT: return "KILN_ERR_FORMAT";
    case KILN_ERR_UNSUPPORTED: return "KILN_ERR_UNSUPPORTED";
    case KILN_ERR_NO_MATCH: return "KILN_ERR_NO_MATCH";
    case KILN_ERR_OLD_KILN: return "KILN_ERR_OLD_KILN";
  }
  return "KILN_ERR_UNKNOWN";
}

const char *kiln_edition_name(kiln_edition edition) {
  switch (edition) {
    case KILN_EDITION_UNKNOWN: return "EDITION_UNKNOWN";
    case KILN_EDITION_PROTO2: return "EDITION_PROTO2";
    case KILN_EDITION_PROTO3: return "EDITION_PROTO3";
    case KILN_EDITION_2023: return "EDITION_2023";
    case KILN_EDITION_2024: return "EDITION_2024";
    case KILN_EDITION_MAX: return "EDITION_MAX";
  }
  /* The other values of google.protobuf.Edition, which a header of this
   * version does not name. */
  switch ((int)edition) {
    case 900: return "EDITION_LEGACY";
    case 1: return "EDITION_1_TEST_ONLY";
    case 2: return "EDITION_2_TEST_ONLY";
    case 99997: return "EDITION_99997_TEST_ONLY";
    case 99998: return "EDITION_99998_TEST_ONLY";
    case 99999: return "EDITION_99999_TEST_ONLY";
  }
  return "EDITION_UNKNOWN";
}

const char *kiln_last_error(const kiln_plugin *p) {
  return p && p->last_error ? p->last_error : "";
}

kiln_status kiln_set_error(kiln_plugin *p, kiln_status status, const char *fmt, ...) {
  if (!p) return status;
  va_list ap;
  va_start(ap, fmt);
  int n = vsnprintf(NULL, 0, fmt, ap);
  va_end(ap);
  char *msg = n >= 0 ? malloc((size_t)n + 1) : NULL;
  if (msg) {
    va_start(ap, fmt);
    vsnprintf(msg, (size_t)n + 1, fmt, ap);
    va_end(ap);
  }
  free(p->last_error);
  p->last_error = msg;
  return status;
}

kiln_status kiln_ok(kiln_plugin *p) {
  if (p) {
    free(p->last_error);
    p->last_error = NULL;
  }
  return KILN_OK;
}

const char *kiln_arena_str(upb_Arena *a, const char *s, size_t n) {
  char *out = upb_Arena_Malloc(a, n + 1);
  if (!out) return NULL;
  if (n) memcpy(out, s, n);
  out[n] = '\0';
  return out;
}

char *kiln_dup(const char *s) {
  size_t n = strlen(s);
  char *out = malloc(n + 1);
  if (out) memcpy(out, s, n + 1);
  return out;
}

void kiln_buf_add(kiln_buf *b, const char *s, size_t n) {
  if (b->failed) return;
  if (b->len + n + 1 > b->cap) {
    size_t cap = b->cap ? b->cap : 64;
    while (cap < b->len + n + 1) cap *= 2;
    char *data = realloc(b->data, cap);
    if (!data) {
      b->failed = true;
      return;
    }
    b->data = data;
    b->cap = cap;
  }
  if (n) memcpy(b->data + b->len, s, n);
  b->len += n;
  b->data[b->len] = '\0';
}

void kiln_buf_adds(kiln_buf *b, const char *s) { kiln_buf_add(b, s, strlen(s)); }

void kiln_buf_addc(kiln_buf *b, char c) { kiln_buf_add(b, &c, 1); }

char *kiln_buf_finish(kiln_buf *b) {
  if (b->failed) {
    free(b->data);
    return NULL;
  }
  if (!b->data) return kiln_dup("");
  return b->data;
}
