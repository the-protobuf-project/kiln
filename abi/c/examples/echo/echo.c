/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * protoc-gen-echo in C: a plugin for tests that writes what it was given,
 * as kiln's Go protoc-gen-echo (cmd/kiln/testdata/protoc-gen-echo) does:
 * each file to generate, its edition, its messages and methods, and some of
 * their facts. Its output is the same, byte for byte.
 */
#include <stdio.h>
#include <string.h>

#include "kiln/abi.h"
#include "../json/json.h"
#include "quote.h"

/* fact returns the raw JSON of a fact, or "". */
static void fact(echo_buf *b, const json_value *facts, const char *kind, const char *name, const char *file,
                 const char *key) {
  const json_value *nodes = json_get(facts, "nodes");
  for (size_t i = 0; nodes && i < nodes->count; i++) {
    const json_value *n = &nodes->items[i];
    if (strcmp(json_str(n, "kind"), kind) || strcmp(json_str(n, "name"), name) || strcmp(json_str(n, "file"), file)) {
      continue;
    }
    const json_value *value = json_get(json_get(json_get(n, "facts"), key), "value");
    if (value) buf_add(b, value->raw, value->raw_len);
    return;
  }
}

/* file returns the file of the graph at path, or NULL. */
static const json_value *file(const json_value *ir, const char *path) {
  const json_value *files = json_get(ir, "files");
  for (size_t i = 0; files && i < files->count; i++) {
    if (strcmp(json_str(&files->items[i], "name"), path) == 0) return &files->items[i];
  }
  return NULL;
}

static void echo_file(echo_buf *b, kiln_plugin *p, const json_value *f, const json_value *facts) {
  const char *name = json_str(f, "name");
  buf_printf(b, "%s %s syntax=%s edition=%s\n", name, kiln_edition_name(kiln_edition_of(p, name)), json_str(f, "syntax"),
             json_str(f, "edition"));
  const json_value *messages = json_get(f, "messages");
  for (size_t i = 0; messages && i < messages->count; i++) {
    const json_value *m = &messages->items[i];
    buf_printf(b, "  message %s ", json_str(m, "name"));
    buf_quote(b, json_str(m, "comment"));
    buf_printf(b, " stored=");
    fact(b, facts, "message", json_str(m, "name"), name, "aip.stored");
    buf_printf(b, "\n");
  }
  const json_value *services = json_get(f, "services");
  for (size_t i = 0; services && i < services->count; i++) {
    const json_value *methods = json_get(&services->items[i], "methods");
    for (size_t j = 0; methods && j < methods->count; j++) {
      const char *method = json_str(&methods->items[j], "name");
      buf_printf(b, "  method %s class=", method);
      fact(b, facts, "method", method, name, "aip.method_class");
      buf_printf(b, " read_only=");
      fact(b, facts, "method", method, name, "aip.read_only");
      buf_printf(b, "\n");
    }
  }
}

static int generate(kiln_plugin *p, void *user_data) {
  (void)user_data;
  const uint8_t *ir_data, *facts_data;
  size_t ir_len, facts_len;
  if (kiln_ir(p, &ir_data, &ir_len) != KILN_OK || kiln_facts(p, &facts_data, &facts_len) != KILN_OK) return 1;
  json_value *ir = json_parse((const char *)ir_data, ir_len);
  json_value *facts = json_parse((const char *)facts_data, facts_len);
  int failed = !ir || !facts;
  if (failed) kiln_fail(p, "kiln sent JSON that does not decode");
  echo_buf b = {0};
  const char *greeting = kiln_param(p, "greeting");
  buf_printf(&b, "greeting %s\n", greeting ? greeting : "");
  for (size_t i = 0; !failed && i < kiln_file_to_generate_count(p); i++) {
    const json_value *f = file(ir, kiln_file_to_generate(p, i));
    if (f) echo_file(&b, p, f, facts);
  }
  if (!failed) kiln_write(p, "echo.txt", (const uint8_t *)b.data, b.len);
  buf_free(&b);
  json_free(ir);
  json_free(facts);
  return failed;
}

int main(void) { return kiln_run(generate, NULL); }
