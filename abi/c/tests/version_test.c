/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * The minimum kiln of a plugin: the cases in abi/testdata/kilnversion.json,
 * which the Go and Rust tests read too, and kiln_set_minimum_kiln.
 */
#include <stdlib.h>
#include <string.h>

#include "../examples/json/json.h"
#include "check.h"
#include "kiln/abi.h"
#include "request.h"

static const char *result(kiln_status s) {
  switch (s) {
    case KILN_OK:
      return "ok";
    case KILN_ERR_OLD_KILN:
      return "old";
    case KILN_ERR_INVALID_ARGUMENT:
      return "bad_minimum";
    default:
      return kiln_status_name(s);
  }
}

static void shared_cases(void) {
  size_t len;
  char *text = read_testdata("kilnversion.json", &len);
  CHECK(text != NULL);
  json_value *doc = text ? json_parse(text, len) : NULL;
  const json_value *cases = doc ? json_get(doc, "cases") : NULL;
  CHECK(cases && cases->count > 0);
  for (size_t i = 0; cases && i < cases->count; i++) {
    const json_value *c = &cases->items[i];
    const char *kiln = json_get(c, "kiln")->string, *minimum = json_get(c, "minimum")->string;
    check_str(__FILE__, __LINE__, result(kiln_check_kiln(kiln, minimum)), json_get(c, "result")->string, minimum);
  }
  json_free(doc);
  free(text);
}

/* The Context of the test request is from kiln v0.4.0. */
static kiln_status load_with(const char *minimum, kiln_plugin **out) {
  size_t len;
  uint8_t *req = make_request(&len, "kiln.ir.v1");
  kiln_plugin *p;
  CHECK(kiln_plugin_new(&p) == KILN_OK);
  CHECK(kiln_plugin_read(p, req, len) == KILN_OK);
  CHECK(kiln_set_minimum_kiln(p, minimum) == KILN_OK);
  const uint8_t *data;
  size_t n;
  kiln_status s = kiln_ir(p, &data, &n);
  free(req);
  *out = p;
  return s;
}

void test_kiln_version(void) {
  shared_cases();
  kiln_plugin *p;
  CHECK(load_with("0.5.0", &p) == KILN_ERR_OLD_KILN);
  const char *why = kiln_last_error(p);
  CHECK(strstr(why, "kiln 0.5.0 or newer") && strstr(why, "kiln 0.4.0 made"));
  kiln_plugin_free(p);
  CHECK(load_with("v0.4.0", &p) == KILN_OK);
  kiln_plugin_free(p);
  CHECK(load_with(NULL, &p) == KILN_OK);
  CHECK(kiln_set_minimum_kiln(p, "latest") == KILN_ERR_INVALID_ARGUMENT);
  CHECK(strstr(kiln_last_error(p), "\"latest\"") != NULL);
  kiln_plugin_free(p);
  CHECK(kiln_set_minimum_kiln(NULL, "0.5.0") == KILN_ERR_INVALID_ARGUMENT);
  CHECK(kiln_check_kiln(NULL, NULL) == KILN_OK);
}
