/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Keywords, plurals and file names, as abi/go/naming has them.
 */
#include <stdlib.h>
#include <string.h>

#include "internal.h"

static const char *const go_keywords[] = {
    "break", "case", "chan", "const", "continue", "default", "defer", "else", "fallthrough", "for", "func", "go", "goto",
    "if", "import", "interface", "map", "package", "range", "return", "select", "struct", "switch", "type", "var", NULL};

/* The strict and reserved keywords of Rust 2024. */
static const char *const rust_keywords[] = {
    "as", "async", "await", "break", "const", "continue", "crate", "dyn", "else", "enum", "extern", "false", "fn",
    "for", "gen", "if", "impl", "in", "let", "loop", "match", "mod", "move", "mut", "pub", "ref", "return", "self",
    "Self", "static", "struct", "super", "trait", "true", "type", "unsafe", "use", "where", "while", "abstract",
    "become", "box", "do", "final", "macro", "override", "priv", "try", "typeof", "unsized", "virtual", "yield", NULL};

/* The reserved words of TypeScript and of strict JavaScript. */
static const char *const ts_keywords[] = {
    "break", "case", "catch", "class", "const", "continue", "debugger", "default", "delete", "do", "else", "enum",
    "export", "extends", "false", "finally", "for", "function", "if", "import", "in", "instanceof", "new", "null",
    "return", "super", "switch", "this", "throw", "true", "try", "typeof", "var", "void", "while", "with", "yield",
    "let", "static", "implements", "interface", "package", "private", "protected", "public", "await", "arguments",
    "eval", "undefined", "NaN", "Infinity", NULL};

/* The last words of a file name that Go reads as a build constraint (GOOS
 * and GOARCH values) or as a test file. */
static const char *const build_words[] = {
    "aix", "android", "darwin", "dragonfly", "freebsd", "hurd", "illumos", "ios", "js", "linux", "nacl", "netbsd",
    "openbsd", "plan9", "solaris", "wasip1", "windows", "zos", "386", "amd64", "amd64p32", "arm", "arm64", "arm64be",
    "armbe", "loong64", "mips", "mips64", "mips64le", "mips64p32", "mips64p32le", "mipsle", "ppc", "ppc64",
    "ppc64le", "riscv", "riscv64", "s390", "s390x", "sparc", "sparc64", "wasm", "test", NULL};

static int in(const char *const *words, const char *s) {
  if (!s) return 0;
  for (; *words; words++) {
    if (strcmp(*words, s) == 0) return 1;
  }
  return 0;
}

int kiln_naming_go_keyword(const char *s) { return in(go_keywords, s); }
int kiln_naming_rust_keyword(const char *s) { return in(rust_keywords, s); }
int kiln_naming_ts_keyword(const char *s) { return in(ts_keywords, s); }

char *kiln_naming_rust_ident(const char *s) {
  if (!s) return NULL;
  kiln_buf b = {0};
  bool raw_forbidden = !strcmp(s, "crate") || !strcmp(s, "self") || !strcmp(s, "Self") || !strcmp(s, "super");
  if (!raw_forbidden && in(rust_keywords, s)) kiln_buf_adds(&b, "r#");
  kiln_buf_adds(&b, s);
  if (raw_forbidden) kiln_buf_addc(&b, '_');
  return kiln_buf_finish(&b);
}

static bool ends(const char *w, size_t n, const char *suffix) {
  size_t m = strlen(suffix);
  return n >= m && memcmp(w + n - m, suffix, m) == 0;
}

static bool vowel(char c) { return c == 'a' || c == 'e' || c == 'i' || c == 'o' || c == 'u'; }

char *kiln_naming_plural(const char *s) {
  if (!s) return NULL;
  const char *us = strrchr(s, '_');
  const char *w = us ? us + 1 : s;
  size_t n = strlen(w);
  kiln_buf b = {0};
  kiln_buf_add(&b, s, (size_t)(w - s));
  if (n == 0 || ends(w, n, "s")) {
    kiln_buf_add(&b, w, n);
  } else if (ends(w, n, "x") || ends(w, n, "z") || ends(w, n, "ch") || ends(w, n, "sh")) {
    kiln_buf_add(&b, w, n);
    kiln_buf_adds(&b, "es");
  } else if (ends(w, n, "y") && n >= 2 && !vowel(w[n - 2])) {
    kiln_buf_add(&b, w, n - 1);
    kiln_buf_adds(&b, "ies");
  } else {
    kiln_buf_add(&b, w, n);
    kiln_buf_addc(&b, 's');
  }
  return kiln_buf_finish(&b);
}

char *kiln_naming_snake_plural(const char *s) {
  char *snake = kiln_naming_snake(s);
  char *out = snake ? kiln_naming_plural(snake) : NULL;
  free(snake);
  return out;
}

struct kiln_naming_set {
  char **names;
  size_t count;
};

kiln_naming_set *kiln_naming_set_new(void) { return calloc(1, sizeof(kiln_naming_set)); }

void kiln_naming_set_free(kiln_naming_set *set) {
  if (!set) return;
  for (size_t i = 0; i < set->count; i++) free(set->names[i]);
  free(set->names);
  free(set);
}

static bool taken(const kiln_naming_set *set, const char *name) {
  for (size_t i = 0; i < set->count; i++) {
    if (strcmp(set->names[i], name) == 0) return true;
  }
  return false;
}

char *kiln_naming_unique(kiln_naming_set *used, const char *base) {
  if (!used || !base) return NULL;
  kiln_buf b = {0};
  kiln_buf_adds(&b, base);
  for (unsigned i = 2; !b.failed && taken(used, b.data ? b.data : ""); i++) {
    char num[16];
    size_t n = 0;
    for (unsigned v = i; v; v /= 10) num[n++] = (char)('0' + v % 10);
    b.len = strlen(base);
    while (n) kiln_buf_addc(&b, num[--n]);
  }
  char *name = kiln_buf_finish(&b);
  char **names = name ? realloc(used->names, (used->count + 1) * sizeof(char *)) : NULL;
  char *kept = names ? kiln_dup(name) : NULL;
  if (names) used->names = names;
  if (!kept) {
    free(name);
    return NULL;
  }
  used->names[used->count++] = kept;
  return name;
}

char *kiln_naming_go_file(const char *name, const char *guard, kiln_naming_set *used) {
  if (!name || !used) return NULL;
  char *snake = kiln_naming_snake(name);
  if (!snake) return NULL;
  kiln_buf b = {0};
  kiln_buf_adds(&b, snake);
  const char *last = strrchr(snake, '_');
  if (guard && *guard && in(build_words, last ? last + 1 : snake)) {
    kiln_buf_addc(&b, '_');
    kiln_buf_adds(&b, guard);
  }
  free(snake);
  char *base = kiln_buf_finish(&b);
  char *unique = base ? kiln_naming_unique(used, base) : NULL;
  free(base);
  if (!unique) return NULL;
  kiln_buf out = {0};
  kiln_buf_adds(&out, unique);
  kiln_buf_adds(&out, ".go");
  free(unique);
  return kiln_buf_finish(&out);
}
