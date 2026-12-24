/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * What the files of kiln_route_* share. Nothing here is part of the ABI.
 */
#ifndef KILN_ABI_ROUTE_H
#define KILN_ABI_ROUTE_H

#include <stdbool.h>
#include <stddef.h>

#include "kiln/abi.h"

/* route_seg is one segment of a compiled route. */
typedef struct route_seg {
  kiln_route_segment kind;
  char *literal; /* for KILN_ROUTE_LITERAL, else NULL */
} route_seg;

/* route_cap is where one variable is: segments start up to end, or to the
 * end of the path when end is -1. */
typedef struct route_cap {
  char *field;
  size_t start;
  ptrdiff_t end;
} route_cap;

struct kiln_route {
  char *raw, *verb, *method, *source;
  route_seg *segs;
  size_t nsegs, segs_cap;
  route_cap *caps;
  size_t ncaps, caps_cap;
};

/* route_has_multi reports whether r ends in "**". */
bool route_has_multi(const kiln_route *r);
/* route_fixed returns the number of leading segments that match one each. */
size_t route_fixed(const kiln_route *r);
/* route_new returns an empty route with raw copied, or NULL. */
kiln_route *route_new(const char *raw);

/* route_syntax_error writes the refusal of a template as abi/go/httprule
 * does: the message, the template, and a caret under pos. Free it. */
char *route_syntax_error(const char *tmpl, const char *msg, size_t pos);

#endif
