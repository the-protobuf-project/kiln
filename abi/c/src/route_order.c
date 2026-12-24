/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * kiln_route_overlaps, kiln_route_compare and what they say about a set of
 * routes: conflicts, shadowing and the order to match in.
 */
#include <stdlib.h>
#include <string.h>

#include "internal.h"
#include "route.h"

int kiln_route_overlaps(const kiln_route *a, const kiln_route *b) {
  if (!a || !b || strcmp(a->method, b->method) != 0 || strcmp(a->verb, b->verb) != 0) return 0;
  bool am = route_has_multi(a), bm = route_has_multi(b);
  size_t fa = route_fixed(a), fb = route_fixed(b), n;
  if (!am && !bm) {
    if (a->nsegs != b->nsegs) return 0;
    n = a->nsegs;
  } else if (am && !bm) {
    if (b->nsegs < fa) return 0;
    n = fa;
  } else if (!am && bm) {
    if (a->nsegs < fb) return 0;
    n = fb;
  } else {
    n = fa < fb ? fa : fb;
  }
  /* Only two literals can exclude each other. */
  for (size_t i = 0; i < n; i++) {
    const route_seg *x = &a->segs[i], *y = &b->segs[i];
    if (x->kind == KILN_ROUTE_LITERAL && y->kind == KILN_ROUTE_LITERAL && strcmp(x->literal, y->literal) != 0) return 0;
  }
  return 1;
}

/* rank_at ranks what r has at position i: a literal, "*", the end of the
 * route, "**". */
static int rank_at(const kiln_route *r, size_t i) {
  if (i >= r->nsegs) return 2;
  return r->segs[i].kind == KILN_ROUTE_LITERAL ? 0 : r->segs[i].kind == KILN_ROUTE_SINGLE ? 1 : 3;
}

int kiln_route_compare(const kiln_route *a, const kiln_route *b) {
  if (!a || !b) return 0;
  size_t n = a->nsegs > b->nsegs ? a->nsegs : b->nsegs;
  for (size_t i = 0; i < n; i++) {
    int ra = rank_at(a, i), rb = rank_at(b, i);
    if (ra != rb) return ra < rb ? -1 : 1;
  }
  bool av = a->verb[0], bv = b->verb[0];
  if (av != bv) return av ? -1 : 1;
  return 0;
}

/* example returns a path that both routes match, or NULL. */
static char *example(const kiln_route *a, const kiln_route *b) {
  size_t n = a->nsegs > b->nsegs ? a->nsegs : b->nsegs;
  if (!route_has_multi(a)) n = a->nsegs;
  if (!route_has_multi(b) && b->nsegs < n) n = b->nsegs;
  kiln_buf buf = {0};
  for (size_t i = 0; i < n; i++) {
    kiln_buf_addc(&buf, '/');
    if (i < a->nsegs && a->segs[i].kind == KILN_ROUTE_LITERAL) {
      kiln_buf_adds(&buf, a->segs[i].literal);
    } else if (i < b->nsegs && b->segs[i].kind == KILN_ROUTE_LITERAL) {
      kiln_buf_adds(&buf, b->segs[i].literal);
    } else {
      kiln_buf_addc(&buf, 'x');
    }
  }
  if (!n) kiln_buf_addc(&buf, '/');
  if (a->verb[0]) {
    kiln_buf_addc(&buf, ':');
    kiln_buf_adds(&buf, a->verb);
  }
  return kiln_buf_finish(&buf);
}

void kiln_route_pairs_free(kiln_route_pair *pairs, size_t count) {
  for (size_t i = 0; pairs && i < count; i++) free(pairs[i].example);
  free(pairs);
}

/* pairs lists the overlapping pairs that compare as want says: 0 for
 * conflicts, and nonzero for shadowing, with the winner first. */
static kiln_status pairs(kiln_route *const *routes, size_t n, bool conflicts, kiln_route_pair **out, size_t *count) {
  if ((!routes && n) || !out || !count) return KILN_ERR_INVALID_ARGUMENT;
  *out = NULL;
  *count = 0;
  size_t cap = 0;
  for (size_t i = 0; i < n; i++) {
    for (size_t j = i + 1; j < n; j++) {
      if (!kiln_route_overlaps(routes[i], routes[j])) continue;
      int c = kiln_route_compare(routes[i], routes[j]);
      if ((c == 0) != conflicts) continue;
      size_t first = c > 0 ? j : i, second = c > 0 ? i : j;
      if (*count == cap) {
        cap = cap ? cap * 2 : 4;
        kiln_route_pair *more = realloc(*out, cap * sizeof *more);
        if (!more) goto oom;
        *out = more;
      }
      kiln_route_pair *p = &(*out)[*count];
      p->first = first;
      p->second = second;
      if (!(p->example = example(routes[first], routes[second]))) goto oom;
      (*count)++;
    }
  }
  return KILN_OK;
oom:
  kiln_route_pairs_free(*out, *count);
  *out = NULL;
  *count = 0;
  return KILN_ERR_NO_MEMORY;
}

kiln_status kiln_routes_conflicts(kiln_route *const *routes, size_t n, kiln_route_pair **out, size_t *count) {
  return pairs(routes, n, true, out, count);
}

kiln_status kiln_routes_shadowed(kiln_route *const *routes, size_t n, kiln_route_pair **out, size_t *count) {
  return pairs(routes, n, false, out, count);
}

void kiln_routes_sort(kiln_route **routes, size_t n) {
  /* An insertion sort: stable, and route tables are small. */
  for (size_t i = 1; routes && i < n; i++) {
    kiln_route *r = routes[i];
    size_t j = i;
    while (j > 0) {
      int c = kiln_route_compare(routes[j - 1], r);
      if (c < 0 || (c == 0 && strcmp(routes[j - 1]->source, r->source) <= 0)) break;
      routes[j] = routes[j - 1];
      j--;
    }
    routes[j] = r;
  }
}
