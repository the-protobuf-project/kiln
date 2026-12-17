/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * The Context that kiln attaches.
 */
#include <stdlib.h>
#include <string.h>

#include "check.h"
#include "kiln/abi.h"
#include "request.h"

void test_context(void) {
  size_t len;
  uint8_t *req = make_request(&len, "kiln.ir.v1");
  kiln_plugin *p;
  CHECK(kiln_plugin_new(&p) == KILN_OK);
  CHECK(kiln_plugin_read(p, req, len) == KILN_OK);
  CHECK(kiln_attached(p) == 1);
  CHECK_STR(kiln_compiler(p), "kiln v0.4.0");
  /* The request reads as it did without the Context. */
  CHECK(kiln_file_count(p) == 5);
  CHECK_STR(kiln_param(p, "greeting"), "hi");

  const uint8_t *data;
  size_t n;
  CHECK(kiln_ir(p, &data, &n) == KILN_OK);
  CHECK(n == strlen("{\"ir\":1}") && memcmp(data, "{\"ir\":1}", n) == 0);
  CHECK(kiln_facts(p, &data, &n) == KILN_OK);
  CHECK(n == strlen("{\"facts\":1}") && memcmp(data, "{\"facts\":1}", n) == 0);
  const char *version;
  CHECK(kiln_context_kiln_version(p, &version) == KILN_OK);
  CHECK_STR(version, "v0.4.0");
  size_t count;
  CHECK(kiln_context_file_count(p, &count) == KILN_OK && count == 2);
  const char *path;
  kiln_edition edition;
  CHECK(kiln_context_file(p, 0, &path, &edition) == KILN_OK);
  CHECK_STR(path, "e23.proto");
  CHECK(edition == KILN_EDITION_2023);
  CHECK(kiln_context_file(p, 1, &path, &edition) == KILN_OK && edition == KILN_EDITION_PROTO2);
  CHECK(kiln_context_file(p, 2, &path, &edition) == KILN_ERR_INVALID_ARGUMENT);
  CHECK(kiln_ir(p, NULL, &n) == KILN_ERR_INVALID_ARGUMENT);
  kiln_plugin_free(p);
  free(req);

  /* A format this library does not know is an error, every time. */
  req = make_request(&len, "kiln.ir.v2");
  CHECK(kiln_plugin_new(&p) == KILN_OK);
  CHECK(kiln_plugin_read(p, req, len) == KILN_OK);
  CHECK(kiln_ir(p, &data, &n) == KILN_ERR_FORMAT && data == NULL);
  CHECK_STR(kiln_last_error(p),
            "kiln v0.4.0 sent kiln.ir.v2 and kiln.facts.v1, and this plugin reads kiln.ir.v1 and kiln.facts.v1: use a "
            "plugin made for that kiln");
  CHECK(kiln_facts(p, &data, &n) == KILN_ERR_FORMAT);
  kiln_plugin_free(p);
  free(req);

  /* Before a read. */
  CHECK(kiln_plugin_new(&p) == KILN_OK);
  CHECK(kiln_context_load(p) == KILN_ERR_STATE);
  kiln_plugin_free(p);
}
