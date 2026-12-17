/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 */
#include "quote.h"

#include <stdarg.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

void buf_add(echo_buf *b, const char *s, size_t n) {
  if (b->len + n + 1 > b->cap) {
    size_t cap = b->cap ? b->cap : 256;
    while (cap < b->len + n + 1) cap *= 2;
    char *data = realloc(b->data, cap);
    if (!data) abort();
    b->data = data;
    b->cap = cap;
  }
  memcpy(b->data + b->len, s, n);
  b->len += n;
  b->data[b->len] = '\0';
}

void buf_printf(echo_buf *b, const char *fmt, ...) {
  va_list ap;
  va_start(ap, fmt);
  int n = vsnprintf(NULL, 0, fmt, ap);
  va_end(ap);
  if (n < 0) return;
  char *s = malloc((size_t)n + 1);
  if (!s) abort();
  va_start(ap, fmt);
  vsnprintf(s, (size_t)n + 1, fmt, ap);
  va_end(ap);
  buf_add(b, s, (size_t)n);
  free(s);
}

void buf_free(echo_buf *b) {
  free(b->data);
  b->data = NULL;
  b->len = b->cap = 0;
}

/* rune decodes one UTF-8 character at s, sets *size, and returns it, or -1
 * for a byte that does not start one. */
static long rune(const unsigned char *s, size_t *size) {
  static const long least[] = {0, 0, 0x80, 0x800, 0x10000};
  size_t n;
  long r;
  *size = 1;
  if (s[0] < 0x80) return s[0];
  if ((s[0] & 0xE0) == 0xC0) n = 2, r = s[0] & 0x1F;
  else if ((s[0] & 0xF0) == 0xE0) n = 3, r = s[0] & 0x0F;
  else if ((s[0] & 0xF8) == 0xF0) n = 4, r = s[0] & 0x07;
  else return -1;
  for (size_t i = 1; i < n; i++) {
    if ((s[i] & 0xC0) != 0x80) return -1;
    r = r << 6 | (s[i] & 0x3F);
  }
  if (r < least[n] || r > 0x10FFFF || (r >= 0xD800 && r < 0xE000)) return -1;
  *size = n;
  return r;
}

/* printable approximates Go's unicode.IsPrint for characters past ASCII. */
static int printable(long r) {
  return !(r < 0xA0 || r == 0xAD || (r >= 0x2028 && r <= 0x202F) || r == 0xFEFF || (r >= 0xE000 && r <= 0xF8FF));
}

void buf_quote(echo_buf *b, const char *str) {
  const unsigned char *s = (const unsigned char *)str;
  buf_add(b, "\"", 1);
  while (*s) {
    size_t n;
    long r = rune(s, &n);
    char esc[16];
    const char *named = r > 0 && r < 0x20 ? strchr("\a\b\f\n\r\t\v", (int)r) : NULL;
    if (r < 0) {
      buf_printf(b, "\\x%02x", s[0]);
    } else if (r == '"' || r == '\\') {
      esc[0] = '\\', esc[1] = (char)r;
      buf_add(b, esc, 2);
    } else if (r >= 0x20 && r < 0x7F) {
      buf_add(b, (const char *)s, 1);
    } else if (r < 0x20 && named) {
      esc[0] = '\\', esc[1] = "abfnrtv"[named - "\a\b\f\n\r\t\v"];
      buf_add(b, esc, 2);
    } else if (r < 0x20 || r == 0x7F) {
      buf_printf(b, "\\x%02x", s[0]);
    } else if (printable(r)) {
      buf_add(b, (const char *)s, n);
    } else {
      buf_printf(b, r < 0x10000 ? "\\u%04lx" : "\\U%08lx", r);
    }
    s += n;
  }
  buf_add(b, "\"", 1);
}
