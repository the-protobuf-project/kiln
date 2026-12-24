/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * kiln_gonames gives the names of protogen, which abi/go wrote into
 * abi/testdata/gonames for the request beside them, as abi/go and abi/rust
 * do.
 */
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include "../examples/json/json.h"
#include "check.h"
#include "google/protobuf/compiler/plugin.upb.h"
#include "kiln/abi.h"

/* ours writes what kiln_gonames says for one key of names.json, in its
 * form, into out, or returns 0. */
static int ours(const kiln_gonames *n, const char *kind, const char *name, char *out, size_t cap) {
  const char *ip, *ident, *got;
  if (strcmp(kind, "file") == 0) {
    const char *pkg, *prefix, *desc;
    if (!kiln_gonames_file(n, name, &ip, &pkg, &prefix, &desc)) return 0;
    snprintf(out, cap, "%s %s %s \"%s\".%s", ip, pkg, prefix, ip, desc);
    return 1;
  }
  static const struct {
    const char *word;
    kiln_gonames_kind kind;
    int form; /* 0: "path".ident; 1: name "path".ident; 2: "path".ident name; 3:
                 name */
  } kinds[] = {{"message", KILN_GONAMES_MESSAGE, 0}, {"enum", KILN_GONAMES_ENUM, 0},
               {"value", KILN_GONAMES_VALUE, 0},     {"field", KILN_GONAMES_FIELD, 1},
               {"oneof", KILN_GONAMES_ONEOF, 1},     {"extension", KILN_GONAMES_EXTENSION, 2},
               {"service", KILN_GONAMES_SERVICE, 3}, {"method", KILN_GONAMES_METHOD, 3}};
  for (size_t i = 0; i < sizeof kinds / sizeof kinds[0]; i++) {
    if (strcmp(kind, kinds[i].word) != 0) continue;
    if (!(got = kiln_gonames_name(n, kinds[i].kind, name, &ident, &ip))) return 0;
    switch (kinds[i].form) {
      case 0: {
        const char *alias = kinds[i].kind == KILN_GONAMES_VALUE ? kiln_gonames_alias(n, name) : NULL;
        snprintf(out, cap, alias ? "\"%s\".%s %s" : "\"%s\".%s", ip, ident, alias);
        break;
      }
      case 1:
        snprintf(out, cap, "%s \"%s\".%s", got, ip, ident);
        break;
      case 2:
        snprintf(out, cap, "\"%s\".%s %s", ip, ident, got);
        break;
      default:
        snprintf(out, cap, "%s", got);
    }
    return 1;
  }
  return 0;
}

/* with returns the request with another parameter, in arena a. */
static const uint8_t *with(const uint8_t *req, size_t len, const char *param, upb_Arena *a, size_t *out_len) {
  google_protobuf_compiler_CodeGeneratorRequest *r =
      google_protobuf_compiler_CodeGeneratorRequest_parse((const char *)req, len, a);
  if (!r) return NULL;
  google_protobuf_compiler_CodeGeneratorRequest_set_parameter(r, upb_StringView_FromString(param));
  return (const uint8_t *)google_protobuf_compiler_CodeGeneratorRequest_serialize(r, a, out_len);
}

/* refusal returns what kiln_gonames_new says to the request with param: ""
 * when it accepts it. Free it. */
static char *refusal(const uint8_t *req, size_t len, const char *param) {
  upb_Arena *a = upb_Arena_New();
  size_t n;
  const uint8_t *data = with(req, len, param, a, &n);
  kiln_gonames *names = NULL;
  char *error = NULL;
  kiln_status s = data ? kiln_gonames_new(data, n, &names, &error) : KILN_ERR_NO_MEMORY;
  kiln_gonames_free(names);
  upb_Arena_Free(a);
  if (s == KILN_OK) return calloc(1, 1);
  return error ? error : calloc(1, 1);
}

static void parameters(const uint8_t *req, size_t len) {
  upb_Arena *a = upb_Arena_New();
  size_t n;
  const uint8_t *d = with(req, len, "Mtricky/v1/ext.proto=example.com/tricky/ext;extpb,paths=source_relative", a, &n);
  kiln_gonames *names = NULL;
  CHECK(d && kiln_gonames_new(d, n, &names, NULL) == KILN_OK);
  const char *pkg, *prefix;
  CHECK(kiln_gonames_file(names, "tricky/v1/ext.proto", NULL, &pkg, &prefix, NULL));
  CHECK_STR(pkg, "extpb");
  CHECK_STR(prefix, "tricky/v1/ext");
  kiln_gonames_free(names);
  d = with(req, len, "Mtricky/v1/ext.proto=example.com/tricky/ext,module=example.com/tricky", a, &n);
  CHECK(d && kiln_gonames_new(d, n, &names, NULL) == KILN_OK);
  CHECK(kiln_gonames_file(names, "tricky/v1/tricky.proto", NULL, NULL, &prefix, NULL));
  CHECK_STR(prefix, "example.com/tricky/v1/tricky");
  char *out;
  CHECK(kiln_gonames_output(names, "example.com/tricky/v1/tricky.pb.go", &out) == KILN_OK);
  CHECK_STR(out, "v1/tricky.pb.go");
  kiln_free(out);
  CHECK(kiln_gonames_output(names, "example.org/other/x.pb.go", &out) == KILN_ERR_INVALID_ARGUMENT);
  CHECK(!kiln_gonames_file(names, "not/there.proto", NULL, NULL, NULL, NULL));
  kiln_gonames_free(names);
  /* The prefix is path.Join of the import path and the base, so clean, as in
   * abi/go; the import path is as given. */
  d = with(req, len, "Mtricky/v1/ext.proto=example.com/a/../b//c/.;cp", a, &n);
  CHECK(d && kiln_gonames_new(d, n, &names, NULL) == KILN_OK);
  const char *ip;
  CHECK(kiln_gonames_file(names, "tricky/v1/ext.proto", &ip, NULL, &prefix, NULL));
  CHECK_STR(ip, "example.com/a/../b//c/.");
  CHECK_STR(prefix, "example.com/b/c/ext");
  CHECK(!kiln_gonames_name(names, KILN_GONAMES_MESSAGE, "tricky.v1.Nobody", NULL, NULL));
  kiln_gonames_free(names);
  upb_Arena_Free(a);
}

void test_gonames(void) {
  size_t len, nlen, rlen;
  char *req = read_testdata("gonames/request.binpb", &len);
  char *names_text = read_testdata("gonames/names.json", &nlen);
  char *refusals_text = read_testdata("gonames/refusals.json", &rlen);
  CHECK(req && names_text && refusals_text);
  json_value *names = names_text ? json_parse(names_text, nlen) : NULL;
  json_value *refusals = refusals_text ? json_parse(refusals_text, rlen) : NULL;
  kiln_gonames *n = NULL;
  CHECK(req && kiln_gonames_new((const uint8_t *)req, len, &n, NULL) == KILN_OK);
  CHECK(names && names->count > 60);
  for (size_t i = 0; n && names && i < names->count; i++) {
    char kind[16], got[1024];
    const char *key = names->keys[i], *space = strchr(key, ' ');
    snprintf(kind, sizeof kind, "%.*s", (int)(space - key), key);
    if (!ours(n, kind, space + 1, got, sizeof got)) {
      check_fail(__FILE__, __LINE__, key);
    } else {
      check_str(__FILE__, __LINE__, got, names->items[i].string, key);
    }
  }
  kiln_gonames_free(n);
  CHECK(refusals && refusals->count >= 9);
  for (size_t i = 0; req && refusals && i < refusals->count; i++) {
    char *got = refusal((const uint8_t *)req, len, refusals->keys[i]);
    check_str(__FILE__, __LINE__, got, refusals->items[i].string, refusals->keys[i]);
    free(got);
  }
  if (req) {
    char *two = refusal((const uint8_t *)req, len, "Mtricky/v1/ext.proto=example.com/tricky/v1");
    const char *prefix = "Go package \"example.com/tricky/v1\" has inconsistent names ";
    CHECK(two && strncmp(two, prefix, strlen(prefix)) == 0);
    free(two);
    parameters((const uint8_t *)req, len);
  }
  static const char *const sanitized[][2] = {
      {"my-pkg", "my_pkg"}, {"go", "_go"}, {"v1", "v1"}, {"1x", "_1x"}, {"", "_"}};
  for (size_t i = 0; i < sizeof sanitized / sizeof sanitized[0]; i++) {
    char *got = kiln_gonames_sanitized(sanitized[i][0]);
    CHECK_STR(got, sanitized[i][1]);
    kiln_free(got);
  }
  json_free(names);
  json_free(refusals);
  free(names_text);
  free(refusals_text);
  free(req);
}
