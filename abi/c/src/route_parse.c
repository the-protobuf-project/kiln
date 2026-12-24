/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * kiln_route_parse: the grammar of google/api/http.proto, one function for
 * each production, as abi/go/httprule parses it.
 */
#include <stdarg.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include "internal.h"
#include "route.h"

typedef struct parser {
  const char *s;
  size_t pos, len;
  kiln_route *r;
  bool failed, oom;
  size_t err_pos;
  char err[192];
} parser;

static bool fail(parser *p, size_t pos, const char *fmt, ...) {
  if (p->failed) return false;
  p->failed = true;
  p->err_pos = pos;
  va_list ap;
  va_start(ap, fmt);
  vsnprintf(p->err, sizeof p->err, fmt, ap);
  va_end(ap);
  return false;
}

/* quote writes c as Go's %q writes a byte: '{'. */
static const char *quote(char *buf, size_t n, char c) {
  if (c >= 0x20 && c < 0x7f && c != '\'' && c != '\\') {
    snprintf(buf, n, "'%c'", c);
  } else {
    snprintf(buf, n, "'\\x%02x'", (unsigned char)c);
  }
  return buf;
}

static bool accept(parser *p, char c) {
  if (p->pos >= p->len || p->s[p->pos] != c) return false;
  p->pos++;
  return true;
}

static bool add_seg(parser *p, kiln_route_segment kind, const char *lit, size_t n) {
  kiln_route *r = p->r;
  if (r->nsegs == r->segs_cap) {
    size_t cap = r->segs_cap ? r->segs_cap * 2 : 8;
    route_seg *more = realloc(r->segs, cap * sizeof *more);
    if (!more) return !(p->oom = true);
    r->segs = more;
    r->segs_cap = cap;
  }
  route_seg *s = &r->segs[r->nsegs];
  s->kind = kind;
  s->literal = NULL;
  if (lit) {
    if (!(s->literal = malloc(n + 1))) return !(p->oom = true);
    memcpy(s->literal, lit, n);
    s->literal[n] = 0;
  }
  r->nsegs++;
  return true;
}

static bool literal(parser *p, size_t *start) {
  *start = p->pos;
  while (p->pos < p->len && !strchr("/{}*:=", p->s[p->pos])) p->pos++;
  if (p->pos > *start) return true;
  if (p->pos >= p->len) return fail(p, p->pos, "expected a path component, found end of template");
  char q[16];
  return fail(p, p->pos, "expected a path component, found %s", quote(q, sizeof q, p->s[p->pos]));
}

static bool is_ident(char c, bool first) {
  if ((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_') return true;
  return !first && c >= '0' && c <= '9';
}

static bool ident(parser *p) {
  size_t start = p->pos;
  while (p->pos < p->len && is_ident(p->s[p->pos], p->pos == start)) p->pos++;
  if (p->pos > start) return true;
  if (p->pos >= p->len) return fail(p, p->pos, "expected a field name, found end of template");
  char q[16];
  return fail(p, p->pos, "expected a field name, found %s", quote(q, sizeof q, p->s[p->pos]));
}

static bool segments(parser *p, bool nested);

static bool variable(parser *p) {
  size_t field = p->pos;
  if (!ident(p)) return false;
  while (accept(p, '.')) {
    if (!ident(p)) return false;
  }
  size_t field_len = p->pos - field, start = p->r->nsegs;
  if (accept(p, '=')) {
    if (!segments(p, true)) return false;
  } else if (!add_seg(p, KILN_ROUTE_SINGLE, NULL, 0)) {
    return false;
  }
  if (!accept(p, '}')) return fail(p, p->pos, "expected \"}\" to close the variable");
  kiln_route *r = p->r;
  if (r->ncaps == r->caps_cap) {
    size_t cap = r->caps_cap ? r->caps_cap * 2 : 4;
    route_cap *more = realloc(r->caps, cap * sizeof *more);
    if (!more) return !(p->oom = true);
    r->caps = more;
    r->caps_cap = cap;
  }
  route_cap *c = &r->caps[r->ncaps];
  if (!(c->field = malloc(field_len + 1))) return !(p->oom = true);
  memcpy(c->field, p->s + field, field_len);
  c->field[field_len] = 0;
  c->start = start;
  c->end = (ptrdiff_t)r->nsegs;
  for (size_t i = start; i < r->nsegs; i++) {
    if (r->segs[i].kind == KILN_ROUTE_MULTI) c->end = -1;
  }
  r->ncaps++;
  return true;
}

static bool segment(parser *p, bool nested) {
  if (accept(p, '{')) {
    if (nested) return fail(p, p->pos - 1, "a variable may not contain another variable");
    return variable(p);
  }
  if (accept(p, '*')) return add_seg(p, accept(p, '*') ? KILN_ROUTE_MULTI : KILN_ROUTE_SINGLE, NULL, 0);
  size_t start;
  return literal(p, &start) && add_seg(p, KILN_ROUTE_LITERAL, p->s + start, p->pos - start);
}

static bool segments(parser *p, bool nested) {
  do {
    if (!segment(p, nested)) return false;
  } while (accept(p, '/'));
  return true;
}

/* validate holds the rules the grammar does not say. */
static bool validate(parser *p) {
  kiln_route *r = p->r;
  for (size_t i = 0; i < r->ncaps; i++) {
    for (size_t j = 0; j < i; j++) {
      if (strcmp(r->caps[i].field, r->caps[j].field) == 0) {
        return fail(p, 0,
                    "field \"%s\" is captured twice; each field may be bound "
                    "by at most one variable",
                    r->caps[i].field);
      }
    }
  }
  for (size_t i = 0; i < r->nsegs; i++) {
    if (r->segs[i].kind == KILN_ROUTE_MULTI && i != r->nsegs - 1) {
      return fail(p, 0, "\"**\" must be the final segment, but %zu more follow it", r->nsegs - 1 - i);
    }
  }
  return true;
}

kiln_status kiln_route_parse(const char *tmpl, kiln_route **out, size_t *error_pos, char **error) {
  if (error) *error = NULL;
  if (error_pos) *error_pos = 0;
  if (!tmpl || !out) return KILN_ERR_INVALID_ARGUMENT;
  *out = NULL;
  parser p = {.s = tmpl, .len = strlen(tmpl), .r = route_new(tmpl)};
  if (!p.r) return KILN_ERR_NO_MEMORY;
  bool ok = accept(&p, '/') || fail(&p, 0, "template must begin with \"/\"");
  ok = ok && segments(&p, false);
  size_t verb;
  if (ok && accept(&p, ':') && (ok = literal(&p, &verb))) {
    free(p.r->verb);
    if (!(p.r->verb = malloc(p.pos - verb + 1))) {
      p.oom = true;
    } else {
      memcpy(p.r->verb, tmpl + verb, p.pos - verb);
      p.r->verb[p.pos - verb] = 0;
    }
  }
  char q[16];
  if (ok && !p.oom && p.pos < p.len) ok = fail(&p, p.pos, "unexpected %s", quote(q, sizeof q, tmpl[p.pos]));
  if (ok && !p.oom) ok = validate(&p);
  if (p.oom || ok) {
    if (p.oom) kiln_route_free(p.r);
    *out = p.oom ? NULL : p.r;
    return p.oom ? KILN_ERR_NO_MEMORY : KILN_OK;
  }
  kiln_route_free(p.r);
  if (error_pos) *error_pos = p.err_pos;
  if (error) *error = route_syntax_error(tmpl, p.err, p.err_pos);
  return KILN_ERR_PARSE;
}
