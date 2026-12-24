/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Just enough of the protobuf wire format to walk the fields of a message
 * without decoding it, groups included, as kiln-abi's wire module does.
 */
#include "internal.h"

/* The deepest groups go, as protobuf's decoders limit nesting. */
#define MAX_DEPTH 100

bool kiln_wire_varint(const uint8_t *data, size_t len, size_t *pos, uint64_t *v) {
  *v = 0;
  for (int shift = 0; shift < 64; shift += 7) {
    if (*pos >= len) return false;
    uint8_t byte = data[(*pos)++];
    *v |= (uint64_t)(byte & 0x7f) << shift;
    if (byte < 0x80) return true;
  }
  return false;
}

/* skip moves past the value of a field of wire type, or fails. */
static bool skip(const uint8_t *data, size_t len, size_t *pos, uint64_t type) {
  uint64_t n;
  switch (type) {
    case 0:
      return kiln_wire_varint(data, len, pos, &n);
    case 1:
      if (len - *pos < 8) return false;
      *pos += 8;
      return true;
    case 2:
      if (!kiln_wire_varint(data, len, pos, &n) || n > len - *pos) return false;
      *pos += (size_t)n;
      return true;
    case 5:
      if (len - *pos < 4) return false;
      *pos += 4;
      return true;
  }
  return false;
}

size_t kiln_wire_field_end(const uint8_t *data, size_t len, size_t start, uint32_t *number) {
  uint32_t open[MAX_DEPTH];
  size_t depth = 0, pos = start;
  bool first = true;
  do {
    uint64_t key;
    if (!kiln_wire_varint(data, len, &pos, &key) || (key >> 3) > UINT32_MAX || (key >> 3) == 0) return 0;
    uint32_t num = (uint32_t)(key >> 3);
    if (first) *number = num;
    first = false;
    if ((key & 7) == 3) {
      if (depth == MAX_DEPTH) return 0;
      open[depth++] = num;
    } else if ((key & 7) == 4) {
      if (depth == 0 || open[--depth] != num) return 0;
    } else if (!skip(data, len, &pos, key & 7)) {
      return 0;
    }
  } while (depth > 0);
  return pos;
}
