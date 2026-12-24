/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Text as Go has it for gonames: runes, path.Base, path.Join, and
 * kiln_gonames_sanitized, by the letters and digits of gonames_unicode.c.
 */
#include <stdlib.h>
#include <string.h>

#include "gonames.h"
#include "internal.h"

/* rune decodes the rune at s as Go's utf8.DecodeRuneInString does: a byte
 * that does not start valid UTF-8 is one rune, U+FFFD. */
static uint32_t rune(const unsigned char *s, size_t *width) {
  unsigned char b = s[0];
  *width = 1;
  if (b < 0x80) return b;
  unsigned char lo = 0x80, hi = 0xbf;
  size_t n = b >= 0xc2 && b <= 0xdf ? 2 : b >= 0xe0 && b <= 0xef ? 3 : b >= 0xf0 && b <= 0xf4 ? 4 : 0;
  if (b == 0xe0) lo = 0xa0;
  if (b == 0xed) hi = 0x9f;
  if (b == 0xf0) lo = 0x90;
  if (b == 0xf4) hi = 0x8f;
  if (!n || s[1] < lo || s[1] > hi) return 0xfffd;
  uint32_t r = b & (n == 2 ? 0x1f : n == 3 ? 0x0f : 0x07);
  for (size_t i = 1; i < n; i++) {
    if (i > 1 && (s[i] < 0x80 || s[i] > 0xbf)) return 0xfffd;
    r = r << 6 | (s[i] & 0x3f);
  }
  *width = n;
  return r;
}

char *kiln_gonames_sanitized(const char *s) {
  if (!s) return NULL;
  kiln_buf b = {0};
  kiln_buf_addc(&b, '_'); /* taken off below unless needed */
  for (const unsigned char *c = (const unsigned char *)s; *c;) {
    size_t w;
    uint32_t r = rune(c, &w);
    if (gn_is_letter(r) || gn_is_digit(r)) { /* U+FFFD is neither */
      kiln_buf_add(&b, (const char *)c, w);
    } else {
      kiln_buf_addc(&b, '_');
    }
    c += w;
  }
  char *out = kiln_buf_finish(&b);
  if (!out) return NULL;
  size_t w;
  bool letter = out[1] && gn_is_letter(rune((const unsigned char *)out + 1, &w));
  if (letter && !kiln_naming_go_keyword(out + 1)) memmove(out, out + 1, strlen(out));
  return out;
}

const char *gn_base(kiln_gonames *n, const char *path) {
  size_t len = strlen(path);
  while (len && path[len - 1] == '/') len--;
  size_t start = len;
  while (start && path[start - 1] != '/') start--;
  return gn_printf(n, "%.*s", (int)(len - start), path + start);
}

const char *gn_path_join(kiln_gonames *n, const char *dir, const char *name) {
  const char *path = gn_printf(n, "%s/%s", dir, name);
  bool rooted = path[0] == '/';
  size_t len = strlen(path), count = 0, *starts = malloc((len + 1) * sizeof *starts),
         *lens = malloc((len + 1) * sizeof *lens);
  const char *out = "";
  if (!starts || !lens) {
    n->oom = true;
  } else {
    for (size_t i = 0; i <= len;) {
      size_t j = i;
      while (j < len && path[j] != '/') j++;
      size_t k = j - i;
      bool dotdot = k == 2 && path[i] == '.' && path[i + 1] == '.';
      if (k == 0 || (k == 1 && path[i] == '.')) {
        /* nothing */
      } else if (dotdot && count && !(lens[count - 1] == 2 && memcmp(path + starts[count - 1], "..", 2) == 0)) {
        count--;
      } else if (!(dotdot && rooted)) {
        starts[count] = i;
        lens[count++] = k;
      }
      i = j + 1;
    }
    kiln_buf b = {0};
    if (rooted) kiln_buf_addc(&b, '/');
    for (size_t i = 0; i < count; i++) {
      if (i) kiln_buf_addc(&b, '/');
      kiln_buf_add(&b, path + starts[i], lens[i]);
    }
    if (!rooted && !count) kiln_buf_addc(&b, '.');
    char *s = kiln_buf_finish(&b);
    out = s ? gn_printf(n, "%s", s) : (n->oom = true, "");
    free(s);
  }
  free(starts);
  free(lens);
  return out;
}
