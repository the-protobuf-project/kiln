/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * kiln_ir_file and kiln_facts_file: one file's part of the graph and the
 * facts, where the Context says it is.
 */
#include <stdlib.h>
#include <string.h>

#include "check.h"
#include "kiln/abi.h"
#include "kiln/plugin/v1/plugin.upb.h"
#include "request.h"

static const char IR[] = "{\"version\":\"kiln.ir.v1\",\"files\":[{\"name\":\"p2.proto\"},{\"name\":\"e23.proto\"}]}";
static const char FACTS[] = "{\"version\":\"kiln.facts.v1\",\"nodes\":[{\"file\":\"e23.proto\",\"n\":1},"
                            "{\"file\":\"p2.proto\"},{\"file\":\"e23.proto\",\"n\":2}]}";

static upb_StringView sv(const char *s) { return upb_StringView_FromString(s); }

/* range sets r to the bytes of text from the first start after from to the
 * end after that. */
static void range(kiln_plugin_v1_Range *r, const char *text, const char *from, const char *start, const char *end) {
  const char *s = strstr(strstr(text, from), start), *e = strstr(s, end) + strlen(end);
  kiln_plugin_v1_Range_set_offset(r, (uint64_t)(s - text));
  kiln_plugin_v1_Range_set_length(r, (uint64_t)(e - s));
}

/* plugin returns a plugin that read a request with an indexed Context. */
static kiln_plugin *plugin(bool indexed) {
  upb_Arena *a = upb_Arena_New();
  kiln_plugin_v1_Attachment *at = kiln_plugin_v1_Attachment_new(a);
  kiln_plugin_v1_Context *c = kiln_plugin_v1_Attachment_mutable_kiln_context(at, a);
  kiln_plugin_v1_Context_set_kiln_version(c, sv("0.9.0"));
  kiln_plugin_v1_Context_set_ir_format(c, sv("kiln.ir.v1"));
  kiln_plugin_v1_Context_set_facts_format(c, sv("kiln.facts.v1"));
  kiln_plugin_v1_Context_set_ir(c, sv(IR));
  kiln_plugin_v1_Context_set_facts(c, sv(FACTS));
  kiln_plugin_v1_File *p2 = kiln_plugin_v1_Context_add_files(c, a), *e23 = kiln_plugin_v1_Context_add_files(c, a);
  kiln_plugin_v1_File_set_path(p2, sv("p2.proto"));
  kiln_plugin_v1_File_set_path(e23, sv("e23.proto"));
  if (indexed) {
    range(kiln_plugin_v1_File_mutable_ir(p2, a), IR, "[", "{", "}");
    range(kiln_plugin_v1_File_mutable_ir(e23, a), IR, "},", "{", "}");
    range(kiln_plugin_v1_File_add_facts(e23, a), FACTS, "[", "{", "}");
    range(kiln_plugin_v1_File_add_facts(p2, a), FACTS, "},", "{", "}");
    range(kiln_plugin_v1_File_add_facts(e23, a), FACTS, "\"p2.proto\"}", "{", "}");
  }
  size_t req_len, att_len;
  uint8_t *req = make_request(&req_len, NULL);
  char *att = kiln_plugin_v1_Attachment_serialize(at, a, &att_len);
  uint8_t *all = malloc(req_len + att_len);
  memcpy(all, req, req_len);
  memcpy(all + req_len, att, att_len);
  kiln_plugin *p;
  CHECK(kiln_plugin_new(&p) == KILN_OK);
  CHECK(kiln_plugin_read(p, all, req_len + att_len) == KILN_OK);
  free(all), free(req);
  upb_Arena_Free(a);
  return p;
}

static bool same(const uint8_t *data, size_t len, const char *want) {
  return data && len == strlen(want) && memcmp(data, want, len) == 0;
}

void test_parts(void) {
  kiln_plugin *p = plugin(true);
  const uint8_t *data;
  size_t len;
  CHECK(kiln_ir_file(p, "e23.proto", &data, &len) == KILN_OK && same(data, len, "{\"name\":\"e23.proto\"}"));
  CHECK(kiln_ir_file(p, "none.proto", &data, &len) == KILN_OK && data == NULL && len == 0);
  CHECK(kiln_facts_file(p, "e23.proto", &data, &len) == KILN_OK &&
        same(data, len, "{\"version\":\"kiln.facts.v1\",\"nodes\":[{\"file\":\"e23.proto\",\"n\":1},{\"file\":\"e23.proto\",\"n\":2}]}"));
  CHECK(kiln_facts_file(p, "none.proto", &data, &len) == KILN_OK &&
        same(data, len, "{\"version\":\"kiln.facts.v1\",\"nodes\":[]}"));
  CHECK(kiln_ir_file(p, NULL, &data, &len) == KILN_ERR_INVALID_ARGUMENT);
  kiln_plugin_free(p);
  /* A Context from an older kiln says nowhere where a file is. */
  p = plugin(false);
  CHECK(kiln_ir_file(p, "e23.proto", &data, &len) == KILN_ERR_UNSUPPORTED);
  CHECK(strstr(kiln_last_error(p), "kiln 0.9.0 sent no index") != NULL);
  CHECK(kiln_facts_file(p, "e23.proto", &data, &len) == KILN_ERR_UNSUPPORTED);
  kiln_plugin_free(p);
}
