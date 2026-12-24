/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * kiln_strip_context: a request without kiln's Context.
 */
#include <stdlib.h>
#include <string.h>

#include "internal.h"

/* The field of the request that holds kiln's Context (plugin.proto). */
#define CONTEXT_FIELD 536870911u

/* varint reads a varint at *pos, below end, and moves past it. */
static bool varint(const uint8_t *data, size_t end, size_t *pos, uint64_t *v) {
  *v = 0;
  for (int shift = 0; shift < 64; shift += 7) {
    if (*pos >= end) return false;
    uint8_t byte = data[(*pos)++];
    *v |= (uint64_t)(byte & 0x7f) << shift;
    if (byte < 0x80) return true;
  }
  return false;
}

/* field_end returns where the field at start ends, and its number, or 0
 * when it does not decode. Groups are not used by the request. */
static size_t field_end(const uint8_t *data, size_t len, size_t start, uint64_t *number) {
  size_t pos = start;
  uint64_t key, n;
  if (!varint(data, len, &pos, &key)) return 0;
  *number = key >> 3;
  switch (key & 7) {
    case 0:
      if (!varint(data, len, &pos, &n)) return 0;
      break;
    case 1:
      pos += 8;
      break;
    case 2:
      if (!varint(data, len, &pos, &n) || n > len - pos) return 0;
      pos += (size_t)n;
      break;
    case 5:
      pos += 4;
      break;
    default:
      return 0;
  }
  return pos <= len ? pos : 0;
}

kiln_status kiln_strip_context(const uint8_t *data, size_t len, uint8_t **out, size_t *out_len) {
  if ((!data && len) || !out || !out_len) return KILN_ERR_INVALID_ARGUMENT;
  uint8_t *buf = malloc(len ? len : 1);
  if (!buf) return KILN_ERR_NO_MEMORY;
  size_t n = 0;
  for (size_t pos = 0; pos < len;) {
    uint64_t number;
    size_t end = field_end(data, len, pos, &number);
    if (!end) {
      free(buf);
      return KILN_ERR_PARSE;
    }
    if (number != CONTEXT_FIELD) {
      memcpy(buf + n, data + pos, end - pos);
      n += end - pos;
    }
    pos = end;
  }
  *out = buf;
  *out_len = n;
  return KILN_OK;
}
