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

kiln_status kiln_strip_context(const uint8_t *data, size_t len, uint8_t **out, size_t *out_len) {
  if ((!data && len) || !out || !out_len) return KILN_ERR_INVALID_ARGUMENT;
  uint8_t *buf = malloc(len ? len : 1);
  if (!buf) return KILN_ERR_NO_MEMORY;
  size_t n = 0;
  for (size_t pos = 0; pos < len;) {
    uint32_t number;
    size_t end = kiln_wire_field_end(data, len, pos, &number);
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
