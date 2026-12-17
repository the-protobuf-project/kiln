/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * One file's part of the graph and the facts, where the Context says it is.
 */
#include <stdlib.h>
#include <string.h>

#include "internal.h"
#include "kiln/plugin/v1/plugin.upb.h"

#define NO_INDEX \
  "kiln %s sent no index of its graph and facts, which an older kiln does not: read kiln_ir and kiln_facts whole"
#define FACTS_HEAD "{\"version\":\"kiln.facts.v1\",\"nodes\":["

/* find loads the Context and returns the place of the file at path in its
 * files, or -1. */
static kiln_status find(kiln_plugin *p, const char *path, const uint8_t **data, size_t *len, long *at) {
  if (!data || !len || !path) return kiln_set_error(p, KILN_ERR_INVALID_ARGUMENT, "no path, or no place for the result");
  *data = NULL;
  *len = 0;
  kiln_status s = kiln_context_load(p);
  if (s != KILN_OK) return s;
  if (!p->context.indexed) return kiln_set_error(p, KILN_ERR_UNSUPPORTED, NO_INDEX, p->context.kiln_version);
  *at = -1;
  for (size_t i = 0; i < p->context.file_count; i++) {
    if (strcmp(p->context.file_paths[i], path) == 0) *at = (long)i;
  }
  return KILN_OK;
}

/* in reports whether a range of offset and length lies in n bytes. */
static bool in(const kiln_plugin_v1_Range *r, size_t n) {
  uint64_t o = r ? kiln_plugin_v1_Range_offset(r) : 0, l = r ? kiln_plugin_v1_Range_length(r) : 0;
  return r && o <= n && l <= n - o;
}

kiln_status kiln_ir_file(kiln_plugin *p, const char *path, const uint8_t **data, size_t *len) {
  long at;
  kiln_status s = find(p, path, data, len, &at);
  if (s != KILN_OK || at < 0) return s;
  const kiln_plugin_v1_Range *r = kiln_plugin_v1_File_ir(p->context.file_msgs[at]);
  if (!in(r, p->context.ir_len)) {
    return kiln_set_error(p, KILN_ERR_PARSE, "kiln sent an API graph that does not decode: the range of %s is outside it", path);
  }
  *data = p->context.ir + kiln_plugin_v1_Range_offset(r);
  *len = (size_t)kiln_plugin_v1_Range_length(r);
  return KILN_OK;
}

kiln_status kiln_facts_file(kiln_plugin *p, const char *path, const uint8_t **data, size_t *len) {
  long at;
  kiln_status s = find(p, path, data, len, &at);
  if (s != KILN_OK) return s;
  size_t n = 0;
  const kiln_plugin_v1_Range *const *rs = at < 0 ? NULL : kiln_plugin_v1_File_facts(p->context.file_msgs[at], &n);
  kiln_buf b = {0};
  kiln_buf_adds(&b, FACTS_HEAD);
  for (size_t i = 0; i < n; i++) {
    if (!in(rs[i], p->context.facts_len)) {
      free(kiln_buf_finish(&b));
      return kiln_set_error(p, KILN_ERR_PARSE, "kiln sent facts that do not decode: a range of %s is outside them", path);
    }
    if (i) kiln_buf_addc(&b, ',');
    kiln_buf_add(&b, (const char *)p->context.facts + kiln_plugin_v1_Range_offset(rs[i]), (size_t)kiln_plugin_v1_Range_length(rs[i]));
  }
  kiln_buf_adds(&b, "]}");
  size_t got = b.len;
  char *text = kiln_buf_finish(&b);
  const char *kept = text ? kiln_arena_str(p->arena, text, got) : NULL;
  free(text);
  if (!kept) return kiln_set_error(p, KILN_ERR_NO_MEMORY, "out of memory");
  *data = (const uint8_t *)kept;
  *len = got;
  return KILN_OK;
}
