/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * The minimum kiln of a plugin: plugin.CheckKiln in abi/go.
 */
#include <stdbool.h>
#include <string.h>

#include "internal.h"

typedef struct {
  const char *p;
  size_t n;
} span;

/* version is a version split into its numbers and its pre-release
 * identifiers, as semantic versioning has them. Build metadata is dropped. */
typedef struct {
  span core[3];
  span pre;
  bool has_pre;
} version;

static bool digits(span s) {
  for (size_t i = 0; i < s.n; i++)
    if (s.p[i] < '0' || s.p[i] > '9') return false;
  return s.n > 0;
}

/* number reports whether s is a number with no leading zero. */
static bool number(span s) { return digits(s) && (s.n == 1 || s.p[0] != '0'); }

static bool ident_char(char c) {
  return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '-';
}

/* next cuts the part of *rest before the next dot into *part. */
static bool next(span *rest, span *part) {
  if (!rest->p) return false;
  const char *dot = memchr(rest->p, '.', rest->n);
  part->p = rest->p;
  part->n = dot ? (size_t)(dot - rest->p) : rest->n;
  if (dot) {
    rest->n -= part->n + 1;
    rest->p = dot + 1;
  } else {
    rest->p = NULL;
  }
  return true;
}

/* parse reads a version such as "0.4.3", "v0.5.0-rc.1" or "0.5". A missing
 * number is 0. */
static bool parse(const char *s, version *v) {
  size_t n = strlen(s);
  if (n && s[0] == 'v') s++, n--;
  const char *plus = memchr(s, '+', n);
  if (plus) n = (size_t)(plus - s);
  const char *dash = memchr(s, '-', n);
  span core = {s, dash ? (size_t)(dash - s) : n}, part;
  v->has_pre = dash != NULL;
  if (dash) {
    v->pre = (span){dash + 1, n - core.n - 1};
    span rest = v->pre;
    while (next(&rest, &part)) {
      if (!part.n) return false;
      for (size_t i = 0; i < part.n; i++)
        if (!ident_char(part.p[i])) return false;
    }
  }
  for (int i = 0; i < 3; i++) v->core[i] = (span){"0", 1};
  for (int i = 0; next(&core, &part); i++) {
    if (i == 3 || !number(part)) return false;
    v->core[i] = part;
  }
  return true;
}

/* numbers compares two numbers written in decimal, of any length. */
static int numbers(span a, span b) {
  while (a.n > 1 && a.p[0] == '0') a.p++, a.n--;
  while (b.n > 1 && b.p[0] == '0') b.p++, b.n--;
  if (a.n != b.n) return a.n < b.n ? -1 : 1;
  int c = memcmp(a.p, b.p, a.n);
  return (c > 0) - (c < 0);
}

static int idents(span a, span b) {
  bool na = digits(a), nb = digits(b);
  if (na && nb) return numbers(a, b);
  if (na != nb) return na ? -1 : 1;
  int c = memcmp(a.p, b.p, a.n < b.n ? a.n : b.n);
  if (c) return (c > 0) - (c < 0);
  return (a.n > b.n) - (a.n < b.n);
}

/* compare returns -1, 0 or 1. A pre-release is older than its release. */
static int compare(const version *a, const version *b) {
  for (int i = 0; i < 3; i++) {
    int c = numbers(a->core[i], b->core[i]);
    if (c) return c;
  }
  if (!a->has_pre || !b->has_pre) return (int)b->has_pre - (int)a->has_pre;
  span x = a->pre, y = b->pre, px, py;
  for (;;) {
    bool hx = next(&x, &px), hy = next(&y, &py);
    if (!hx || !hy) return (int)hx - (int)hy;
    int c = idents(px, py);
    if (c) return c;
  }
}

/* checkout reports whether v is the version of a build from a checkout,
 * 0.0.0 with a pre-release such as "dev", which passes every minimum. */
static bool checkout(const version *v) {
  for (int i = 0; i < 3; i++)
    if (v->core[i].n != 1 || v->core[i].p[0] != '0') return false;
  return v->has_pre;
}

kiln_status kiln_check_kiln(const char *kiln, const char *minimum) {
  version have, want;
  if (!minimum || !*minimum) return KILN_OK;
  if (!parse(minimum, &want)) return KILN_ERR_INVALID_ARGUMENT;
  if (!kiln || !parse(kiln, &have) || checkout(&have)) return KILN_OK;
  return compare(&have, &want) < 0 ? KILN_ERR_OLD_KILN : KILN_OK;
}

kiln_status kiln_set_minimum_kiln(kiln_plugin *p, const char *minimum) {
  if (!p) return KILN_ERR_INVALID_ARGUMENT;
  if (!minimum || !*minimum) {
    p->min_kiln = NULL;
    return kiln_ok(p);
  }
  if (kiln_check_kiln("", minimum) != KILN_OK) {
    return kiln_set_error(p, KILN_ERR_INVALID_ARGUMENT,
                          "the plugin's minimum kiln is \"%s\", which is no version such as 0.5.0", minimum);
  }
  if (!(p->min_kiln = kiln_arena_str(p->arena, minimum, strlen(minimum)))) {
    return kiln_set_error(p, KILN_ERR_NO_MEMORY, "out of memory");
  }
  return kiln_ok(p);
}

kiln_status kiln_check_minimum(kiln_plugin *p, const char *kiln) {
  if (kiln_check_kiln(kiln, p->min_kiln) != KILN_ERR_OLD_KILN) return KILN_OK;
  const char *want = p->min_kiln[0] == 'v' ? p->min_kiln + 1 : p->min_kiln, *have = kiln[0] == 'v' ? kiln + 1 : kiln;
  return kiln_set_error(p, KILN_ERR_OLD_KILN,
                        "this plugin needs kiln %s or newer, and kiln %s made the graph: install a newer kiln (\"brew "
                        "upgrade --cask the-protobuf-project/tap/kiln\", or see "
                        "https://github.com/the-protobuf-project/kiln/releases), or set KILN to its path",
                        want, have);
}
