/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Versions, names of enums, and NULL handles.
 */
#include <string.h>

#include "check.h"
#include "kiln/abi.h"

void test_misc(void) {
  CHECK(kiln_abi_version() == KILN_ABI_VERSION);
  CHECK(KILN_ABI_VERSION == 10300);
  CHECK_STR(kiln_status_name(KILN_ERR_PARSE), "KILN_ERR_PARSE");
  CHECK_STR(kiln_status_name(KILN_ERR_NO_MATCH), "KILN_ERR_NO_MATCH");
  CHECK_STR(kiln_status_name(KILN_ERR_OLD_KILN), "KILN_ERR_OLD_KILN");
  CHECK_STR(kiln_status_name((kiln_status)77), "KILN_ERR_UNKNOWN");
  CHECK_STR(kiln_edition_name(KILN_EDITION_2024), "EDITION_2024");
  CHECK_STR(kiln_edition_name((kiln_edition)900), "EDITION_LEGACY");
  CHECK_STR(kiln_edition_name((kiln_edition)5), "EDITION_UNKNOWN");

  /* NULL is safe everywhere. */
  CHECK(kiln_plugin_new(NULL) == KILN_ERR_INVALID_ARGUMENT);
  kiln_plugin_free(NULL);
  kiln_free(NULL);
  CHECK_STR(kiln_last_error(NULL), "");
  CHECK(kiln_plugin_read(NULL, NULL, 0) == KILN_ERR_INVALID_ARGUMENT);
  CHECK(kiln_file_count(NULL) == 0);
  CHECK(kiln_file_name(NULL, 0) == NULL);
  CHECK(kiln_param(NULL, "a") == NULL);
  CHECK_STR(kiln_parameter(NULL, NULL), "");
  CHECK_STR(kiln_compiler(NULL), "");
  CHECK(kiln_attached(NULL) == 0);
  CHECK(kiln_edition_of(NULL, "a") == KILN_EDITION_UNKNOWN);
  CHECK(kiln_context_load(NULL) == KILN_ERR_INVALID_ARGUMENT);
  CHECK(kiln_write(NULL, "a", NULL, 0) == KILN_ERR_INVALID_ARGUMENT);
  CHECK(kiln_fail(NULL, "a") == KILN_ERR_INVALID_ARGUMENT);
  CHECK(kiln_set_editions(NULL, 0, 0) == KILN_ERR_INVALID_ARGUMENT);
  size_t n = 1;
  CHECK(kiln_request_raw(NULL, &n) == NULL && n == 0);

  /* Before a read, a plugin is empty. */
  kiln_plugin *p;
  CHECK(kiln_plugin_new(&p) == KILN_OK);
  CHECK(kiln_file_to_generate_count(p) == 0);
  CHECK(kiln_request_raw(p, &n) == NULL);
  kiln_plugin_free(p);
}
