/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Reading a request: parameters, files, editions, descriptors.
 */
#include <stdlib.h>
#include <string.h>

#include "check.h"
#include "google/protobuf/descriptor.upb.h"
#include "kiln/abi.h"
#include "request.h"

/* package_of returns the package of an encoded FileDescriptorProto. */
static int package_is(const uint8_t *data, size_t len, const char *want) {
  upb_Arena *a = upb_Arena_New();
  google_protobuf_FileDescriptorProto *f = google_protobuf_FileDescriptorProto_parse((const char *)data, len, a);
  upb_StringView pkg = f ? google_protobuf_FileDescriptorProto_package(f) : upb_StringView_FromString("");
  int ok = f && pkg.size == strlen(want) && memcmp(pkg.data, want, pkg.size) == 0;
  upb_Arena_Free(a);
  return ok;
}

void test_request(void) {
  size_t len;
  uint8_t *req = make_request(&len, NULL);
  kiln_plugin *p;
  CHECK(kiln_plugin_new(&p) == KILN_OK);
  CHECK(kiln_plugin_read(p, req, len) == KILN_OK);
  CHECK_STR(kiln_last_error(p), "");

  size_t plen;
  CHECK_STR(kiln_parameter(p, &plen), "greeting=hi, a ,a=2,b=x=y,,flag");
  CHECK(plen == strlen("greeting=hi, a ,a=2,b=x=y,,flag"));
  CHECK_STR(kiln_param(p, "greeting"), "hi");
  CHECK_STR(kiln_param(p, "a"), "2"); /* the last value counts */
  CHECK_STR(kiln_param(p, "b"), "x=y");
  CHECK_STR(kiln_param(p, "flag"), "");
  CHECK(kiln_param(p, "missing") == NULL);
  CHECK(kiln_param_count(p) == 4);
  CHECK_STR(kiln_param_key(p, 1), "a");
  CHECK_STR(kiln_param_value(p, 1), "2");
  CHECK(kiln_param_key(p, 4) == NULL);

  CHECK(kiln_file_to_generate_count(p) == 2);
  CHECK_STR(kiln_file_to_generate(p, 0), "e23.proto");
  CHECK_STR(kiln_file_to_generate(p, 1), "p2.proto");
  CHECK(kiln_file_to_generate(p, 2) == NULL);
  CHECK(kiln_file_count(p) == 5);
  CHECK_STR(kiln_file_name(p, 2), "p3.proto");
  CHECK(kiln_file_index(p, "e24.proto") == 4);
  CHECK(kiln_file_index(p, "nope.proto") == -1);

  CHECK(kiln_edition_of(p, "p2.proto") == KILN_EDITION_PROTO2);
  CHECK(kiln_edition_of(p, "p2b.proto") == KILN_EDITION_PROTO2);
  CHECK(kiln_edition_of(p, "p3.proto") == KILN_EDITION_PROTO3);
  CHECK(kiln_edition_of(p, "e23.proto") == KILN_EDITION_2023);
  CHECK(kiln_edition_of(p, "e24.proto") == KILN_EDITION_2024);
  CHECK(kiln_edition_of(p, "nope.proto") == KILN_EDITION_UNKNOWN);

  /* A file in source_file_descriptors is given from there. */
  size_t dlen;
  const uint8_t *d = kiln_file_descriptor(p, 3, &dlen);
  CHECK(d && package_is(d, dlen, "source"));
  d = kiln_file_descriptor(p, 4, &dlen);
  CHECK(d && package_is(d, dlen, "p"));
  CHECK(kiln_file_descriptor(p, 5, &dlen) == NULL && dlen == 0);

  CHECK_STR(kiln_compiler(p), "protoc v6.31.1-rc1");
  CHECK(kiln_attached(p) == 0);
  size_t rawlen;
  CHECK(kiln_request_raw(p, &rawlen) != NULL && rawlen == len);

  /* A plugin reads once. */
  CHECK(kiln_plugin_read(p, req, len) == KILN_ERR_STATE);
  kiln_plugin_free(p);
  free(req);

  /* What is no request. */
  CHECK(kiln_plugin_new(&p) == KILN_OK);
  const uint8_t junk[] = {0x0a, 0xff, 0xff};
  CHECK(kiln_plugin_read(p, junk, sizeof junk) == KILN_ERR_PARSE);
  CHECK(strstr(kiln_last_error(p), "no CodeGeneratorRequest") != NULL);
  kiln_plugin_free(p);

  /* An empty request is fine, and has nothing in it. */
  CHECK(kiln_plugin_new(&p) == KILN_OK);
  CHECK(kiln_plugin_read(p, NULL, 0) == KILN_OK);
  CHECK(kiln_file_count(p) == 0 && kiln_param_count(p) == 0);
  CHECK_STR(kiln_compiler(p), "");
  kiln_plugin_free(p);

  /* A file to generate that the request does not hold. */
  const uint8_t missing[] = {0x0a, 0x01, 'x'};
  CHECK(kiln_plugin_new(&p) == KILN_OK);
  CHECK(kiln_plugin_read(p, missing, sizeof missing) == KILN_ERR_PARSE);
  CHECK_STR(kiln_last_error(p), "the request asks for x, which it does not hold");
  kiln_plugin_free(p);
}
