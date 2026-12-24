/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * features.(pb.go).strip_enum_prefix, read from the encoded request: it is
 * an extension, which the decoded descriptors do not keep. And gn_quote.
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

/* next reads the field at *pos, a group whole, as kiln-abi's wire does. */
static bool next(const uint8_t *d, size_t len, size_t *pos, field *f) {
  size_t start = *pos, end = kiln_wire_field_end(d, len, start, &f->number), at = start;
  uint64_t key, n;
  if (!end || !kiln_wire_varint(d, len, &at, &key)) return false;
  f->payload = NULL;
  f->len = 0;
  f->is_varint = (key & 7) == 0 && kiln_wire_varint(d, len, &at, &f->varint);
  if ((key & 7) == 2 && kiln_wire_varint(d, len, &at, &n)) {
    f->payload = d + at;
    f->len = (size_t)n;
  }
  *pos = end;
  return true;
}

/* valid reports whether every field of the message decodes; one that does
 * not counts as empty, as in kiln-abi. The walks below call it once for a
 * message, before they go through it. */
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
  if (!valid(d, len)) return false;
  for (size_t pos = 0; pos < len && next(d, len, &pos, &f);) {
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
 * options, set it with their features, field number features; 0 when not.
 * A message given more than once is merged, as a decoder does: the last
 * value wins. */
static uint64_t own(const uint8_t *d, size_t len, uint32_t options, uint32_t features) {
  uint64_t v = 0;
  field o, fs, go, x;
  if (!valid(d, len)) return 0;
  for (size_t a = 0; a < len && next(d, len, &a, &o);) {
    if (o.number != options || !o.payload || !valid(o.payload, o.len)) continue;
    for (size_t b = 0; b < o.len && next(o.payload, o.len, &b, &fs);) {
      if (fs.number != features || !fs.payload || !valid(fs.payload, fs.len)) continue;
      for (size_t c = 0; c < fs.len && next(fs.payload, fs.len, &c, &go);) {
        if (go.number != 1002 || !go.payload || !valid(go.payload, go.len)) continue;
        for (size_t e = 0; e < go.len && next(go.payload, go.len, &e, &x);) {
          if (x.number == 3 && x.is_varint) v = x.varint;
        }
      }
    }
  }
  return v;
}

static void enumeration(kiln_gonames *n, const uint8_t *d, size_t len, const char *scope, uint64_t inherited) {
  const char *name = gn_join(n, scope, text(n, d, len, 1));
  uint64_t mode = own(d, len, 3, 7);
  if (!mode) mode = inherited;
  field f;
  if (!valid(d, len)) return;
  for (size_t pos = 0; pos < len && next(d, len, &pos, &f);) {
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
  if (!valid(d, len)) return;
  for (size_t pos = 0; pos < len && next(d, len, &pos, &f);) {
    if (f.number == 3 && f.payload) message(n, f.payload, f.len, name, mode);
    if (f.number == 4 && f.payload) enumeration(n, f.payload, f.len, name, mode);
  }
}

void gn_strip(kiln_gonames *n, const uint8_t *raw, size_t len) {
  field f, d;
  if (!valid(raw, len)) return;
  for (size_t pos = 0; pos < len && next(raw, len, &pos, &f);) {
    if (f.number != 15 || !f.payload || !valid(f.payload, f.len)) continue;
    const char *package = text(n, f.payload, f.len, 2);
    uint64_t mode = own(f.payload, f.len, 8, 50);
    for (size_t p = 0; p < f.len && next(f.payload, f.len, &p, &d);) {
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
