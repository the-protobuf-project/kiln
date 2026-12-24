/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * features.(pb.go).strip_enum_prefix, read from the encoded request: it is
 * an extension, which the decoded descriptors do not keep. And
 * gn_quote and kiln_gonames_sanitized.
 */
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include "gonames.h"
#include "internal.h"

/* field is one field of an encoded message. */
typedef struct field {
  uint32_t number;
  const uint8_t *payload; /* of a length-delimited field */
  size_t len;
  uint64_t varint; /* of a varint field */
  bool is_varint;
} field;

static bool varint(const uint8_t *d, size_t len, size_t *pos, uint64_t *v) {
  *v = 0;
  for (int shift = 0; shift < 64; shift += 7) {
    if (*pos >= len) return false;
    uint8_t b = d[(*pos)++];
    *v |= (uint64_t)(b & 0x7f) << shift;
    if (b < 0x80) return true;
  }
  return false;
}

/* next reads the field at *pos. */
static bool next(const uint8_t *d, size_t len, size_t *pos, field *f) {
  uint64_t key, n;
  if (!varint(d, len, pos, &key) || (key >> 3) > UINT32_MAX) return false;
  *f = (field){.number = (uint32_t)(key >> 3)};
  switch (key & 7) {
    case 0:
      f->is_varint = true;
      return varint(d, len, pos, &f->varint);
    case 1:
      *pos += 8;
      return *pos <= len;
    case 2:
      if (!varint(d, len, pos, &n) || n > len - *pos) return false;
      f->payload = d + *pos;
      f->len = (size_t)n;
      *pos += (size_t)n;
      return true;
    case 5:
      *pos += 4;
      return *pos <= len;
  }
  return false;
}

/* valid reports whether every field of the message decodes; one that does
 * not makes the message count as empty, as in kiln-abi. */
static bool valid(const uint8_t *d, size_t len) {
  field f;
  for (size_t pos = 0; pos < len;) {
    if (!next(d, len, &pos, &f)) return false;
  }
  return true;
}

/* last finds the last field number of a message. */
static bool last(const uint8_t *d, size_t len, uint32_t number, field *out) {
  bool found = false;
  field f;
  for (size_t pos = 0; valid(d, len) && pos < len && next(d, len, &pos, &f);) {
    if (f.number == number) {
      *out = f;
      found = true;
    }
  }
  return found;
}

static const char *text(kiln_gonames *n, const uint8_t *d, size_t len, uint32_t number) {
  field f;
  if (!last(d, len, number, &f) || !f.payload) return "";
  return gn_view(n, (upb_StringView){(const char *)f.payload, f.len});
}

/* own returns strip_enum_prefix as a declaration's options, field number
 * options, set it with their features, field number features; 0 when not. */
static uint64_t own(const uint8_t *d, size_t len, uint32_t options, uint32_t features) {
  field o, fs, go, v;
  if (!last(d, len, options, &o) || !o.payload || !last(o.payload, o.len, features, &fs) || !fs.payload) return 0;
  if (!last(fs.payload, fs.len, 1002, &go) || !go.payload || !last(go.payload, go.len, 3, &v)) return 0;
  return v.is_varint ? v.varint : 0;
}

static void enumeration(kiln_gonames *n, const uint8_t *d, size_t len, const char *scope, uint64_t inherited) {
  const char *name = gn_join(n, scope, text(n, d, len, 1));
  uint64_t mode = own(d, len, 3, 7);
  if (!mode) mode = inherited;
  field f;
  for (size_t pos = 0; valid(d, len) && pos < len && next(d, len, &pos, &f);) {
    if (f.number != 2 || !f.payload) continue;
    uint64_t m = own(f.payload, f.len, 3, 2);
    if (!m) m = mode;
    if (m && gn_grow(n, (void **)&n->modes, &n->modes_cap, n->nmodes, sizeof(gn_mode))) {
      n->modes[n->nmodes++] = (gn_mode){gn_printf(n, "%s.%s", name, text(n, f.payload, f.len, 1)), m};
    }
  }
}

static void message(kiln_gonames *n, const uint8_t *d, size_t len, const char *scope, uint64_t inherited) {
  const char *name = gn_join(n, scope, text(n, d, len, 1));
  uint64_t mode = own(d, len, 7, 12);
  if (!mode) mode = inherited;
  field f;
  for (size_t pos = 0; valid(d, len) && pos < len && next(d, len, &pos, &f);) {
    if (f.number == 3 && f.payload) message(n, f.payload, f.len, name, mode);
    if (f.number == 4 && f.payload) enumeration(n, f.payload, f.len, name, mode);
  }
}

void gn_strip(kiln_gonames *n, const uint8_t *raw, size_t len) {
  field f, d;
  for (size_t pos = 0; valid(raw, len) && pos < len && next(raw, len, &pos, &f);) {
    if (f.number != 15 || !f.payload) continue;
    const char *package = text(n, f.payload, f.len, 2);
    uint64_t mode = own(f.payload, f.len, 8, 50);
    for (size_t p = 0; valid(f.payload, f.len) && p < f.len && next(f.payload, f.len, &p, &d);) {
      if (d.number == 4 && d.payload) message(n, d.payload, d.len, package, mode);
      if (d.number == 5 && d.payload) enumeration(n, d.payload, d.len, package, mode);
    }
  }
}

const char *gn_quote(kiln_gonames *n, const char *s) {
  kiln_buf b = {0};
  kiln_buf_addc(&b, '"');
  for (; *s; s++) {
    unsigned char c = (unsigned char)*s;
    if (c == '"' || c == '\\') {
      kiln_buf_addc(&b, '\\');
      kiln_buf_addc(&b, (char)c);
    } else if (c == '\n') {
      kiln_buf_adds(&b, "\\n");
    } else if (c == '\t') {
      kiln_buf_adds(&b, "\\t");
    } else if (c < 0x20 || c == 0x7f) {
      char hex[8];
      snprintf(hex, sizeof hex, "\\x%02x", c);
      kiln_buf_adds(&b, hex);
    } else {
      kiln_buf_addc(&b, (char)c);
    }
  }
  kiln_buf_addc(&b, '"');
  char *q = kiln_buf_finish(&b);
  const char *out = q ? gn_printf(n, "%s", q) : (n->oom = true, "");
  free(q);
  return out;
}

uint64_t gn_mode_of(const kiln_gonames *n, const char *key) {
  for (size_t i = n->nmodes; i-- > 0;) {
    if (strcmp(n->modes[i].key, key) == 0) return n->modes[i].mode;
  }
  return GN_KEEP;
}

char *kiln_gonames_sanitized(const char *s) {
  if (!s) return NULL;
  kiln_buf b = {0};
  kiln_buf_addc(&b, '_'); /* taken off below unless needed */
  for (const unsigned char *c = (const unsigned char *)s; *c; c++) {
    /* A byte past ASCII is part of a letter: what is not a letter there is
     * rare in a package name, and Go's table of letters is not at hand. */
    bool keep = (*c >= 'a' && *c <= 'z') || (*c >= 'A' && *c <= 'Z') || (*c >= '0' && *c <= '9') || *c >= 0x80;
    kiln_buf_addc(&b, keep ? (char)*c : '_');
  }
  char *out = kiln_buf_finish(&b);
  if (!out) return NULL;
  char first = out[1];
  bool letter = (first >= 'a' && first <= 'z') || (first >= 'A' && first <= 'Z') || (unsigned char)first >= 0x80;
  if (letter && !kiln_naming_go_keyword(out + 1)) memmove(out, out + 1, strlen(out));
  return out;
}
