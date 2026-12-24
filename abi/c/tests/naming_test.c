/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Names, as abi/go/naming gives them: the cases in abi/testdata/naming.json,
 * which the Go tests check too.
 */
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include "../examples/json/json.h"
#include "check.h"
#include "kiln/abi.h"

static void pairs(const json_value *doc, const char *key, char *(*f)(const char *)) {
  const json_value *list = json_get(doc, key);
  CHECK(list && list->count > 0);
  for (size_t i = 0; list && i < list->count; i++) {
    const json_value *p = &list->items[i];
    char *got = f(p->items[0].string);
    if (!got || strcmp(got, p->items[1].string) != 0) {
      char what[256];
      snprintf(what, sizeof what, "%s(\"%s\")", key, p->items[0].string);
      check_str(__FILE__, __LINE__, got, p->items[1].string, what);
    }
    kiln_free(got);
  }
}

static void bools(const json_value *doc, const char *key, int (*f)(const char *)) {
  const json_value *list = json_get(doc, key);
  CHECK(list && list->count > 0);
  for (size_t i = 0; list && i < list->count; i++) {
    const json_value *p = &list->items[i];
    if (f(p->items[0].string) != p->items[1].boolean) check_fail(__FILE__, __LINE__, p->items[0].string);
  }
}

void test_naming(void) {
  size_t len;
  char *text = read_testdata("naming.json", &len);
  CHECK(text != NULL);
  json_value *doc = text ? json_parse(text, len) : NULL;
  CHECK(doc != NULL);
  pairs(doc, "go_name", kiln_naming_go_name);
  pairs(doc, "camel", kiln_naming_camel);
  pairs(doc, "lower_first", kiln_naming_lower_first);
  pairs(doc, "snake", kiln_naming_snake);
  pairs(doc, "upper_snake", kiln_naming_upper_snake);
  pairs(doc, "go_package", kiln_naming_go_package);
  pairs(doc, "ident", kiln_naming_ident);
  pairs(doc, "plural", kiln_naming_plural);
  pairs(doc, "snake_plural", kiln_naming_snake_plural);
  pairs(doc, "go_doc", kiln_naming_go_doc);
  pairs(doc, "rust_ident", kiln_naming_rust_ident);
  pairs(doc, "go_pb_name", kiln_naming_go_pb_name);
  pairs(doc, "go_sanitized", kiln_gonames_sanitized);
  bools(doc, "go_keyword", kiln_naming_go_keyword);
  bools(doc, "rust_keyword", kiln_naming_rust_keyword);
  bools(doc, "ts_keyword", kiln_naming_ts_keyword);
  const json_value *seqs = json_get(doc, "go_file");
  for (size_t i = 0; seqs && i < seqs->count; i++) {
    kiln_naming_set *used = kiln_naming_set_new();
    for (size_t j = 0; j < seqs->items[i].count; j++) {
      const json_value *c = &seqs->items[i].items[j];
      char *got = kiln_naming_go_file(json_str(c, "name"), json_str(c, "guard"), used);
      CHECK_STR(got, json_str(c, "want"));
      kiln_free(got);
    }
    kiln_naming_set_free(used);
  }
  seqs = json_get(doc, "unique");
  for (size_t i = 0; seqs && i < seqs->count; i++) {
    kiln_naming_set *used = kiln_naming_set_new();
    for (size_t j = 0; j < seqs->items[i].count; j++) {
      const json_value *c = &seqs->items[i].items[j];
      char *got = kiln_naming_unique(used, json_str(c, "base"));
      CHECK_STR(got, json_str(c, "want"));
      kiln_free(got);
    }
    kiln_naming_set_free(used);
  }
  json_free(doc);
  free(text);
  CHECK(kiln_naming_snake(NULL) == NULL);
  CHECK(kiln_naming_go_keyword(NULL) == 0);
  CHECK(kiln_naming_unique(NULL, "x") == NULL);
}
