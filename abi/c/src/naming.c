/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Case conversion, as abi/go/naming does it. Names are ASCII; other bytes
 * are copied as they are.
 */
#include <string.h>

#include "internal.h"

static bool upper(char c) { return c >= 'A' && c <= 'Z'; }
static bool lower(char c) { return c >= 'a' && c <= 'z'; }
static char to_upper(char c) { return lower(c) ? (char)(c - 'a' + 'A') : c; }
static char to_lower(char c) { return upper(c) ? (char)(c - 'A' + 'a') : c; }

/* Go's initialisms, as in https://go.dev/wiki/CodeReviewComments#initialisms. */
static const char *const go_acronyms[] = {"id", "url", "http", "https", "uuid", "api", "uri", "ip", "isbn",
                                          "sql", "db", "json", "xml", "html", "ok", "uid", NULL};

/* is_lower_word reports whether the n bytes at s, lowered, are word. */
static bool is_lower_word(const char *s, size_t n, const char *word) {
  if (strlen(word) != n) return false;
  for (size_t i = 0; i < n; i++) {
    if (to_lower(s[i]) != word[i]) return false;
  }
  return true;
}

/* capitalize writes the n bytes at s with the first one upper. */
static void capitalize(kiln_buf *b, const char *s, size_t n) {
  if (!n) return;
  kiln_buf_addc(b, to_upper(s[0]));
  kiln_buf_add(b, s + 1, n - 1);
}

char *kiln_naming_go_name(const char *s) {
  if (!s) return NULL;
  kiln_buf b = {0};
  for (const char *part = s;;) {
    size_t n = strcspn(part, "_");
    int i = 0;
    while (go_acronyms[i] && !is_lower_word(part, n, go_acronyms[i])) i++;
    if (go_acronyms[i]) {
      for (size_t j = 0; j < n; j++) kiln_buf_addc(&b, to_upper(part[j]));
    } else {
      capitalize(&b, part, n);
    }
    if (!part[n]) break;
    part += n + 1;
  }
  return kiln_buf_finish(&b);
}

char *kiln_naming_camel(const char *s) {
  if (!s) return NULL;
  kiln_buf b = {0};
  size_t n = strcspn(s, "_");
  kiln_buf_add(&b, s, n);
  for (const char *part = s + n; *part;) {
    part++;
    n = strcspn(part, "_");
    if (is_lower_word(part, n, "id")) kiln_buf_adds(&b, "ID");
    else if (is_lower_word(part, n, "ids")) kiln_buf_adds(&b, "IDs");
    else capitalize(&b, part, n);
    part += n;
  }
  return kiln_buf_finish(&b);
}

char *kiln_naming_lower_first(const char *s) {
  if (!s) return NULL;
  char *out = kiln_dup(s);
  if (out && *out) out[0] = to_lower(out[0]);
  return out;
}

char *kiln_naming_snake(const char *s) {
  if (!s) return NULL;
  kiln_buf b = {0};
  for (size_t i = 0; s[i]; i++) {
    if (i > 0 && upper(s[i]) && (!upper(s[i - 1]) || lower(s[i + 1]))) kiln_buf_addc(&b, '_');
    kiln_buf_addc(&b, to_lower(s[i]));
  }
  return kiln_buf_finish(&b);
}

char *kiln_naming_upper_snake(const char *s) {
  if (!s) return NULL;
  kiln_buf b = {0};
  bool prev_lower = false;
  for (; *s; s++) {
    /* An underscore between a lower and an upper letter; runs of them
     * become one. */
    bool underscore = *s == '_' || (upper(*s) && prev_lower);
    if (underscore && !(b.len && b.data[b.len - 1] == '_')) kiln_buf_addc(&b, '_');
    if (*s != '_') kiln_buf_addc(&b, to_upper(*s));
    prev_lower = lower(*s);
  }
  return kiln_buf_finish(&b);
}

char *kiln_naming_go_package(const char *s) {
  if (!s) return NULL;
  kiln_buf b = {0};
  for (; *s; s++) {
    if (*s != '_') kiln_buf_addc(&b, to_lower(*s));
  }
  return kiln_buf_finish(&b);
}

char *kiln_naming_ident(const char *s) {
  if (!s) return NULL;
  kiln_buf b = {0};
  if (!upper(*s) && !lower(*s) && *s != '_') kiln_buf_addc(&b, '_');
  kiln_buf_adds(&b, s);
  return kiln_buf_finish(&b);
}

char *kiln_naming_go_doc(const char *s) {
  if (!s) return NULL;
  kiln_buf b = {0};
  if (s[strspn(s, " \t\n\r\v\f")] == '\0') return kiln_buf_finish(&b);
  size_t end = strlen(s);
  while (end && s[end - 1] == '\n') end--;
  for (size_t i = 0; i <= end;) {
    size_t n = 0;
    while (i + n < end && s[i + n] != '\n') n++;
    size_t kept = n;
    while (kept && (s[i + kept - 1] == ' ' || s[i + kept - 1] == '\t')) kept--;
    kiln_buf_adds(&b, "\t// ");
    kiln_buf_add(&b, s + i, kept);
    kiln_buf_addc(&b, '\n');
    i += n + 1;
  }
  return kiln_buf_finish(&b);
}

/* As naming::go_pb_name in Rust and gonames.CamelCase in Go. */
char *kiln_naming_go_pb_name(const char *s) {
  if (!s) return NULL;
  kiln_buf b = {0};
  for (size_t i = 0; s[i]; i++) {
    char c = s[i];
    if (c == '.') {
      if (!lower(s[i + 1])) kiln_buf_addc(&b, '_');
    } else if (c == '_' && (i == 0 || s[i - 1] == '.')) {
      kiln_buf_addc(&b, 'X');
    } else if (c == '_' && lower(s[i + 1])) {
      /* dropped: the next letter starts a word */
    } else if (c >= '0' && c <= '9') {
      kiln_buf_addc(&b, c);
    } else {
      kiln_buf_addc(&b, to_upper(c));
      while (lower(s[i + 1])) kiln_buf_addc(&b, s[++i]);
    }
  }
  return kiln_buf_finish(&b);
}
