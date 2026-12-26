/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * The response: files, failures and editions.
 */
#include <string.h>

#include "check.h"
#include "google/protobuf/compiler/plugin.upb.h"
#include "kiln/abi.h"

typedef google_protobuf_compiler_CodeGeneratorResponse response;

/* respond encodes the response of p and decodes it again into a. */
static const response *respond(kiln_plugin *p, upb_Arena *a) {
  const uint8_t *data;
  size_t len;
  CHECK(kiln_response(p, &data, &len) == KILN_OK);
  return google_protobuf_compiler_CodeGeneratorResponse_parse((const char *)data, len, a);
}

static int is(upb_StringView s, const char *want) { return s.size == strlen(want) && memcmp(s.data, want, s.size) == 0; }

void test_response(void) {
  upb_Arena *a = upb_Arena_New();
  kiln_plugin *p;
  CHECK(kiln_plugin_new(&p) == KILN_OK);
  CHECK(kiln_plugin_read(p, NULL, 0) == KILN_OK);
  CHECK(kiln_write(p, "a/one.txt", (const uint8_t *)"one\n", 4) == KILN_OK);
  CHECK(kiln_write(p, "two.txt", (const uint8_t *)"t\0o", 3) == KILN_OK);
  CHECK(kiln_write(p, "empty.txt", NULL, 0) == KILN_OK);
  CHECK(kiln_write(p, NULL, NULL, 0) == KILN_ERR_INVALID_ARGUMENT);
  const response *r = respond(p, a);
  CHECK(r != NULL);
  if (r) {
    CHECK(google_protobuf_compiler_CodeGeneratorResponse_supported_features(r) == 3);
    CHECK(google_protobuf_compiler_CodeGeneratorResponse_minimum_edition(r) == KILN_EDITION_PROTO2);
    CHECK(google_protobuf_compiler_CodeGeneratorResponse_maximum_edition(r) == KILN_EDITION_2024);
    CHECK(!google_protobuf_compiler_CodeGeneratorResponse_has_error(r));
    size_t n;
    const google_protobuf_compiler_CodeGeneratorResponse_File *const *files =
        google_protobuf_compiler_CodeGeneratorResponse_file(r, &n);
    CHECK(n == 3);
    if (n == 3) {
      CHECK(is(google_protobuf_compiler_CodeGeneratorResponse_File_name(files[0]), "a/one.txt"));
      upb_StringView two = google_protobuf_compiler_CodeGeneratorResponse_File_content(files[1]);
      CHECK(two.size == 3 && memcmp(two.data, "t\0o", 3) == 0);
    }
  }
  /* Narrower editions. */
  CHECK(kiln_set_editions(p, KILN_EDITION_PROTO3, KILN_EDITION_2023) == KILN_OK);
  r = respond(p, a);
  CHECK(r && google_protobuf_compiler_CodeGeneratorResponse_minimum_edition(r) == KILN_EDITION_PROTO3);
  CHECK(r && google_protobuf_compiler_CodeGeneratorResponse_maximum_edition(r) == KILN_EDITION_2023);

  /* A file written twice fails the run, and the plugin's own failure
   * comes first, as in abi/go. */
  CHECK(kiln_write(p, "two.txt", (const uint8_t *)"x", 1) == KILN_OK);
  r = respond(p, a);
  CHECK(r && is(google_protobuf_compiler_CodeGeneratorResponse_error(r), "the plugin wrote two.txt twice"));
  CHECK(r && google_protobuf_compiler_CodeGeneratorResponse_file(r, NULL) == NULL);
  CHECK(kiln_fail(p, "no good") == KILN_OK);
  CHECK(kiln_fail(p, "later") == KILN_OK);
  r = respond(p, a);
  CHECK(r && is(google_protobuf_compiler_CodeGeneratorResponse_error(r), "no good"));
  kiln_plugin_free(p);

  /* With kiln_set_keep_duplicates, both files go to the host. */
  CHECK(kiln_plugin_new(&p) == KILN_OK);
  CHECK(kiln_plugin_read(p, NULL, 0) == KILN_OK);
  CHECK(kiln_set_keep_duplicates(p) == KILN_OK && kiln_set_keep_duplicates(NULL) == KILN_ERR_INVALID_ARGUMENT);
  CHECK(kiln_write(p, "a", (const uint8_t *)"x", 1) == KILN_OK && kiln_write(p, "a", (const uint8_t *)"y", 1) == KILN_OK);
  r = respond(p, a);
  size_t kept = 0;
  CHECK(r && !google_protobuf_compiler_CodeGeneratorResponse_has_error(r));
  CHECK(r && google_protobuf_compiler_CodeGeneratorResponse_file(r, &kept) && kept == 2);
  kiln_plugin_free(p);

  /* No editions: the response of a plugin written before them. */
  CHECK(kiln_plugin_new(&p) == KILN_OK);
  CHECK(kiln_plugin_read(p, NULL, 0) == KILN_OK);
  CHECK(kiln_set_editions(p, KILN_EDITION_PROTO3, KILN_EDITION_2023) == KILN_OK);
  CHECK(kiln_set_no_editions(p) == KILN_OK);
  r = respond(p, a);
  CHECK(r && google_protobuf_compiler_CodeGeneratorResponse_supported_features(r) == 1);
  CHECK(r && !google_protobuf_compiler_CodeGeneratorResponse_has_minimum_edition(r));
  CHECK(r && !google_protobuf_compiler_CodeGeneratorResponse_has_maximum_edition(r));
  kiln_plugin_free(p);
  upb_Arena_Free(a);

  /* kiln_strip_context keeps the parameter "x" and drops the Context. */
  static const uint8_t req[] = {0x12, 0x01, 'x', 0xfa, 0xff, 0xff, 0xff, 0x0f, 0x01, 0x00};
  uint8_t *out;
  size_t n;
  CHECK(kiln_strip_context(req, sizeof req, &out, &n) == KILN_OK);
  CHECK(n == 3 && memcmp(out, req, 3) == 0);
  kiln_free(out);
  CHECK(kiln_strip_context((const uint8_t *)"\xff", 1, &out, &n) == KILN_ERR_PARSE);
  /* An unknown group stays, as any unknown field does, and as in abi/go. */
  static const uint8_t group[] = {0x12, 0x01, 'x', 0xa3, 0x01, 0xab, 0x01, 0xac, 0x01, 0xa4, 0x01};
  CHECK(kiln_strip_context(group, sizeof group, &out, &n) == KILN_OK && n == sizeof group &&
        memcmp(out, group, n) == 0);
  kiln_free(out);
  static const uint8_t unended[] = {0xa3, 0x01, 0xac, 0x01};
  CHECK(kiln_strip_context(unended, sizeof unended, &out, &n) == KILN_ERR_PARSE);
  CHECK(kiln_strip_context(NULL, 0, &out, &n) == KILN_OK && n == 0);
  kiln_free(out);
}
