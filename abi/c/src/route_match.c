/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * kiln_route_match and kiln_decode_segment: matching a path, and
 * percent-decoding what it captured.
 */
#include <stdlib.h>
#include <string.h>

#include "internal.h"
#include "route.h"

static bool matches(const kiln_route *r, const char *const *segs, size_t count, const char *verb) {
  size_t n = route_fixed(r);
  if (strcmp(verb ? verb : "", r->verb) != 0 || count < n || (!route_has_multi(r) && count != n)) return false;
  for (size_t i = 0; i < n; i++) {
    if (!segs[i]) return false;
    if (r->segs[i].kind == KILN_ROUTE_LITERAL && strcmp(segs[i], r->segs[i].literal) != 0) return false;
    /* An empty component, of a doubled or trailing slash, is none. */
    if (r->segs[i].kind == KILN_ROUTE_SINGLE && !segs[i][0]) return false;
  }
  return true;
}

/* utf8_valid reports whether the n bytes at s are UTF-8, as Go's
 * utf8.Valid: no overlong forms, no surrogates, nothing past U+10FFFF. */
static bool utf8_valid(const unsigned char *s, size_t n) {
  for (size_t i = 0; i < n;) {
    unsigned char c = s[i];
    size_t len = c < 0x80 ? 1 : (c & 0xe0) == 0xc0 ? 2 : (c & 0xf0) == 0xe0 ? 3 : (c & 0xf8) == 0xf0 ? 4 : 0;
    if (!len || i + len > n) return false;
    unsigned cp = len == 1 ? c : c & (0x7f >> len);
    for (size_t k = 1; k < len; k++) {
      if ((s[i + k] & 0xc0) != 0x80) return false;
      cp = cp << 6 | (s[i + k] & 0x3f);
    }
    static const unsigned least[] = {0, 0, 0x80, 0x800, 0x10000};
    if (cp < least[len] || cp > 0x10ffff || (cp >= 0xd800 && cp <= 0xdfff)) return false;
    i += len;
  }
  return true;
}

static int hex(char c) {
  if (c >= '0' && c <= '9') return c - '0';
  if (c >= 'a' && c <= 'f') return c - 'a' + 10;
  if (c >= 'A' && c <= 'F') return c - 'A' + 10;
  return -1;
}

kiln_status kiln_decode_segment(const char *s, char **out, size_t *out_len) {
  if (!s || !out) return KILN_ERR_INVALID_ARGUMENT;
  *out = NULL;
  if (out_len) *out_len = 0;
  size_t n = strlen(s), len = 0;
  char *buf = malloc(n + 1);
  if (!buf) return KILN_ERR_NO_MEMORY;
  for (size_t i = 0; i < n;) {
    if (s[i] != '%') {
      buf[len++] = s[i++];
      continue;
    }
    int hi = i + 2 < n ? hex(s[i + 1]) : -1, lo = i + 2 < n ? hex(s[i + 2]) : -1;
    if (hi < 0 || lo < 0) {
      free(buf);
      return KILN_ERR_PARSE;
    }
    char byte = (char)(hi << 4 | lo);
    if (byte == '/') {
      memcpy(buf + len, s + i, 3); /* left encoded, on purpose */
      len += 3;
    } else {
      buf[len++] = byte;
    }
    i += 3;
  }
  if (!utf8_valid((const unsigned char *)buf, len)) {
    free(buf);
    return KILN_ERR_PARSE;
  }
  buf[len] = 0;
  *out = buf;
  if (out_len) *out_len = len;
  return KILN_OK;
}

kiln_status kiln_route_match(const kiln_route *r, const char *const *segs, size_t count, const char *verb, int decode,
                             char **values, size_t *lengths, size_t *bad_capture) {
  if (!r || (!segs && count) || (!values && r->ncaps)) return KILN_ERR_INVALID_ARGUMENT;
  for (size_t c = 0; c < r->ncaps; c++) {
    values[c] = NULL;
    if (lengths) lengths[c] = 0;
  }
  if (!matches(r, segs, count, verb)) return KILN_ERR_NO_MATCH;
  for (size_t c = 0; c < r->ncaps; c++) {
    size_t end = r->caps[c].end < 0 ? count : (size_t)r->caps[c].end;
    kiln_buf b = {0};
    kiln_status s = KILN_OK;
    for (size_t i = r->caps[c].start; i < end && s == KILN_OK; i++) {
      if (i > r->caps[c].start) kiln_buf_addc(&b, '/');
      char *part = NULL;
      size_t n = 0;
      s = decode ? kiln_decode_segment(segs[i], &part, &n) : KILN_OK;
      /* By length: a decoded value can hold a NUL byte. */
      if (decode) {
        kiln_buf_add(&b, part ? part : "", n);
      } else {
        kiln_buf_adds(&b, segs[i]);
      }
      free(part);
    }
    size_t len = b.len;
    values[c] = kiln_buf_finish(&b);
    if (lengths) lengths[c] = values[c] ? len : 0;
    if (s == KILN_OK && !values[c]) s = KILN_ERR_NO_MEMORY;
    if (s != KILN_OK) {
      for (size_t k = 0; k <= c; k++) {
        free(values[k]);
        values[k] = NULL;
        if (lengths) lengths[k] = 0;
      }
      if (s == KILN_ERR_PARSE && bad_capture) *bad_capture = c;
      return s;
    }
  }
  return KILN_OK;
}
