/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * kiln's Context: the one kiln attached, or the one kiln makes.
 */
#include <stdlib.h>
#include <string.h>

#include "internal.h"
#include "kiln/plugin/v1/plugin.upb.h"

#define IR_FORMAT "kiln.ir.v1"
#define FACTS_FORMAT "kiln.facts.v1"

void kiln_read_attachment(kiln_plugin *p) {
  /* The request and the Attachment after it are one message: read as an
   * Attachment, the request's fields are unknown and skipped. */
  kiln_plugin_v1_Attachment *a = kiln_plugin_v1_Attachment_parse_ex(p->raw, p->raw_len, NULL, kUpb_DecodeOption_AliasString,
                                                                    p->arena);
  if (!a || !kiln_plugin_v1_Attachment_has_kiln_context(a)) return;
  p->sent = kiln_plugin_v1_Attachment_kiln_context(a);
  upb_StringView v = kiln_plugin_v1_Context_kiln_version(p->sent);
  if (v.size == 0) return;
  if (v.data[0] == 'v') v.data++, v.size--;
  kiln_buf b = {0};
  kiln_buf_adds(&b, "kiln v");
  kiln_buf_add(&b, v.data, v.size);
  char *line = kiln_buf_finish(&b);
  if (line) {
    const char *kept = kiln_arena_str(p->arena, line, strlen(line));
    if (kept) p->compiler = kept;
  }
  free(line);
}

int kiln_attached(const kiln_plugin *p) { return p && p->sent ? 1 : 0; }

static bool is(upb_StringView s, const char *want) {
  return s.size == strlen(want) && memcmp(s.data, want, s.size) == 0;
}

static const char *str(kiln_plugin *p, upb_StringView s) { return kiln_arena_str(p->arena, s.data, s.size); }

/* keep copies what the plugin gives out of a Context into p->context. */
static kiln_status keep(kiln_plugin *p, const kiln_plugin_v1_Context *c) {
  upb_StringView irf = kiln_plugin_v1_Context_ir_format(c), ff = kiln_plugin_v1_Context_facts_format(c);
  kiln_context *k = &p->context;
  k->kiln_version = str(p, kiln_plugin_v1_Context_kiln_version(c));
  if (!k->kiln_version) return kiln_set_error(p, KILN_ERR_NO_MEMORY, "out of memory");
  if (!is(irf, IR_FORMAT) || !is(ff, FACTS_FORMAT)) {
    return kiln_set_error(p, KILN_ERR_FORMAT,
                          "kiln %s sent %.*s and %.*s, and this plugin reads %s and %s: use a plugin made for that kiln",
                          k->kiln_version, (int)irf.size, irf.data, (int)ff.size, ff.data, IR_FORMAT, FACTS_FORMAT);
  }
  kiln_status old = kiln_check_minimum(p, k->kiln_version);
  if (old != KILN_OK) return old;
  upb_StringView ir = kiln_plugin_v1_Context_ir(c), facts = kiln_plugin_v1_Context_facts(c);
  k->ir = (const uint8_t *)str(p, ir);
  k->facts = (const uint8_t *)str(p, facts);
  k->ir_len = ir.size;
  k->facts_len = facts.size;
  size_t n;
  const kiln_plugin_v1_File *const *files = kiln_plugin_v1_Context_files(c, &n);
  k->file_paths = upb_Arena_Malloc(p->arena, (n ? n : 1) * sizeof(char *));
  k->file_editions = upb_Arena_Malloc(p->arena, (n ? n : 1) * sizeof(kiln_edition));
  if (!k->ir || !k->facts || !k->file_paths || !k->file_editions) {
    return kiln_set_error(p, KILN_ERR_NO_MEMORY, "out of memory");
  }
  for (size_t i = 0; i < n; i++) {
    k->file_paths[i] = str(p, kiln_plugin_v1_File_path(files[i]));
    k->file_editions[i] = (kiln_edition)kiln_plugin_v1_File_edition(files[i]);
    if (!k->file_paths[i]) return kiln_set_error(p, KILN_ERR_NO_MEMORY, "out of memory");
  }
  k->file_count = n;
  k->file_msgs = files;
  k->indexed = n > 0 && kiln_plugin_v1_File_has_ir(files[0]);
  return KILN_OK;
}

static kiln_status load(kiln_plugin *p) {
  if (p->sent) return keep(p, p->sent);
  uint8_t *data;
  size_t len;
  kiln_status s = kiln_run_kiln(p, &data, &len);
  if (s != KILN_OK) return s;
  const char *copy = kiln_arena_str(p->arena, (const char *)data, len);
  free(data);
  if (!copy) return kiln_set_error(p, KILN_ERR_NO_MEMORY, "out of memory");
  kiln_plugin_v1_Context *c = kiln_plugin_v1_Context_parse(copy, len, p->arena);
  if (!c) return kiln_set_error(p, KILN_ERR_KILN_FAILED, "kiln wrote a Context that does not decode");
  return keep(p, c);
}

kiln_status kiln_context_load(kiln_plugin *p) {
  if (!p) return KILN_ERR_INVALID_ARGUMENT;
  if (!p->read) return kiln_set_error(p, KILN_ERR_STATE, "the plugin has read no request");
  if (!p->loaded) {
    p->loaded = true;
    p->load_status = load(p);
    if (p->load_status != KILN_OK) p->load_error = kiln_dup(kiln_last_error(p));
  }
  if (p->load_status != KILN_OK) {
    return kiln_set_error(p, p->load_status, "%s", p->load_error ? p->load_error : "out of memory");
  }
  return kiln_ok(p);
}

kiln_status kiln_ir(kiln_plugin *p, const uint8_t **data, size_t *len) {
  if (!data || !len) return kiln_set_error(p, KILN_ERR_INVALID_ARGUMENT, "kiln_ir: no place for the result");
  kiln_status s = kiln_context_load(p);
  *data = s == KILN_OK ? p->context.ir : NULL;
  *len = s == KILN_OK ? p->context.ir_len : 0;
  return s;
}

kiln_status kiln_facts(kiln_plugin *p, const uint8_t **data, size_t *len) {
  if (!data || !len) return kiln_set_error(p, KILN_ERR_INVALID_ARGUMENT, "kiln_facts: no place for the result");
  kiln_status s = kiln_context_load(p);
  *data = s == KILN_OK ? p->context.facts : NULL;
  *len = s == KILN_OK ? p->context.facts_len : 0;
  return s;
}

kiln_status kiln_context_kiln_version(kiln_plugin *p, const char **version) {
  if (!version) return kiln_set_error(p, KILN_ERR_INVALID_ARGUMENT, "kiln_context_kiln_version: no place for the result");
  kiln_status s = kiln_context_load(p);
  *version = s == KILN_OK ? p->context.kiln_version : NULL;
  return s;
}

kiln_status kiln_context_file_count(kiln_plugin *p, size_t *count) {
  if (!count) return kiln_set_error(p, KILN_ERR_INVALID_ARGUMENT, "kiln_context_file_count: no place for the result");
  kiln_status s = kiln_context_load(p);
  *count = s == KILN_OK ? p->context.file_count : 0;
  return s;
}

kiln_status kiln_context_file(kiln_plugin *p, size_t index, const char **path, kiln_edition *edition) {
  kiln_status s = kiln_context_load(p);
  if (s != KILN_OK) return s;
  if (index >= p->context.file_count) {
    return kiln_set_error(p, KILN_ERR_INVALID_ARGUMENT, "the Context has %zu files, not %zu", p->context.file_count, index + 1);
  }
  if (path) *path = p->context.file_paths[index];
  if (edition) *edition = p->context.file_editions[index];
  return KILN_OK;
}
