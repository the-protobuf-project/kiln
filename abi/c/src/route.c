/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * kiln_route_*: a compiled path template, what it holds, and its source
 * form.
 */
#include <stdlib.h>
#include <string.h>

#include "internal.h"
#include "route.h"

kiln_route *route_new(const char *raw) {
  kiln_route *r = calloc(1, sizeof *r);
  if (!r) return NULL;
  r->raw = kiln_dup(raw);
  r->verb = kiln_dup("");
  r->method = kiln_dup("");
  r->source = kiln_dup("");
  if (!r->raw || !r->verb || !r->method || !r->source) {
    kiln_route_free(r);
    return NULL;
  }
  return r;
}

void kiln_route_free(kiln_route *r) {
  if (!r) return;
  for (size_t i = 0; i < r->nsegs; i++) free(r->segs[i].literal);
  for (size_t i = 0; i < r->ncaps; i++) free(r->caps[i].field);
  free(r->segs);
  free(r->caps);
  free(r->raw);
  free(r->verb);
  free(r->method);
  free(r->source);
  free(r);
}

bool route_has_multi(const kiln_route *r) { return r->nsegs > 0 && r->segs[r->nsegs - 1].kind == KILN_ROUTE_MULTI; }

size_t route_fixed(const kiln_route *r) { return r->nsegs - (route_has_multi(r) ? 1 : 0); }

const char *kiln_route_template(const kiln_route *r) { return r ? r->raw : NULL; }
const char *kiln_route_verb(const kiln_route *r) { return r ? r->verb : NULL; }
const char *kiln_route_method(const kiln_route *r) { return r ? r->method : NULL; }
const char *kiln_route_source(const kiln_route *r) { return r ? r->source : NULL; }
size_t kiln_route_segment_count(const kiln_route *r) { return r ? r->nsegs : 0; }
size_t kiln_route_capture_count(const kiln_route *r) { return r ? r->ncaps : 0; }

kiln_route_segment kiln_route_segment_at(const kiln_route *r, size_t index, const char **literal) {
  if (literal) *literal = NULL;
  if (!r || index >= r->nsegs) return KILN_ROUTE_LITERAL;
  if (literal) *literal = r->segs[index].literal;
  return r->segs[index].kind;
}

const char *kiln_route_capture(const kiln_route *r, size_t index, size_t *start, ptrdiff_t *end) {
  if (!r || index >= r->ncaps) return NULL;
  if (start) *start = r->caps[index].start;
  if (end) *end = r->caps[index].end;
  return r->caps[index].field;
}

static kiln_status set(char **field, const char *value) {
  char *copy = kiln_dup(value ? value : "");
  if (!copy) return KILN_ERR_NO_MEMORY;
  free(*field);
  *field = copy;
  return KILN_OK;
}

kiln_status kiln_route_set_method(kiln_route *r, const char *method) {
  return r ? set(&r->method, method) : KILN_ERR_INVALID_ARGUMENT;
}

kiln_status kiln_route_set_source(kiln_route *r, const char *source) {
  return r ? set(&r->source, source) : KILN_ERR_INVALID_ARGUMENT;
}

static void write_seg(kiln_buf *b, const route_seg *s) {
  if (s->kind == KILN_ROUTE_LITERAL) {
    kiln_buf_adds(b, s->literal);
  } else {
    kiln_buf_adds(b, s->kind == KILN_ROUTE_MULTI ? "**" : "*");
  }
}

char *kiln_route_string(const kiln_route *r) {
  if (!r) return NULL;
  kiln_buf b = {0};
  size_t c = 0;
  for (size_t i = 0; i < r->nsegs;) {
    kiln_buf_addc(&b, '/');
    if (c == r->ncaps || r->caps[c].start != i) {
      write_seg(&b, &r->segs[i++]);
      continue;
    }
    size_t end = r->caps[c].end < 0 ? r->nsegs : (size_t)r->caps[c].end;
    kiln_buf_addc(&b, '{');
    kiln_buf_adds(&b, r->caps[c].field);
    /* {name} is {name=*}, written short. */
    if (end - i != 1 || r->segs[i].kind != KILN_ROUTE_SINGLE) {
      kiln_buf_addc(&b, '=');
      for (size_t j = i; j < end; j++) {
        if (j > i) kiln_buf_addc(&b, '/');
        write_seg(&b, &r->segs[j]);
      }
    }
    kiln_buf_addc(&b, '}');
    i = end;
    c++;
  }
  if (r->verb[0]) {
    kiln_buf_addc(&b, ':');
    kiln_buf_adds(&b, r->verb);
  }
  return kiln_buf_finish(&b);
}

char *route_syntax_error(const char *tmpl, const char *msg, size_t pos) {
  kiln_buf b = {0};
  kiln_buf_adds(&b, "invalid path template: ");
  kiln_buf_adds(&b, msg);
  kiln_buf_adds(&b, "\n\t");
  kiln_buf_adds(&b, tmpl);
  kiln_buf_adds(&b, "\n\t");
  for (size_t i = 0; i < pos && tmpl[i]; i++) kiln_buf_addc(&b, ' ');
  kiln_buf_addc(&b, '^');
  return kiln_buf_finish(&b);
}
