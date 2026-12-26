/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Runs the tests of the C library. The argument is the directory of
 * abi/testdata.
 */
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include "check.h"

int check_failures = 0;
const char *testdata = "testdata";

void check_fail(const char *file, int line, const char *what) {
  fprintf(stderr, "%s:%d: failed: %s\n", file, line, what);
  check_failures++;
}

void check_str(const char *file, int line, const char *got, const char *want, const char *what) {
  if (got && want && strcmp(got, want) == 0) return;
  fprintf(stderr, "%s:%d: %s\n   got: \"%s\"\n  want: \"%s\"\n", file, line, what, got ? got : "(null)",
          want ? want : "(null)");
  check_failures++;
}

char *read_testdata(const char *name, size_t *len) {
  char path[1024];
  snprintf(path, sizeof path, "%s/%s", testdata, name);
  FILE *f = fopen(path, "rb");
  if (!f) return NULL;
  size_t cap = 4096, n = 0;
  char *buf = malloc(cap);
  for (size_t got; buf && (got = fread(buf + n, 1, cap - n - 1, f)) > 0;) {
    n += got;
    if (n + 1 == cap) {
      char *bigger = realloc(buf, cap *= 2);
      if (!bigger) free(buf);
      buf = bigger;
    }
  }
  fclose(f);
  if (buf) buf[n] = '\0';
  if (len) *len = n;
  return buf;
}

int main(int argc, char **argv) {
  if (argc > 1) testdata = argv[1];
  struct {
    const char *name;
    void (*run)(void);
  } tests[] = {
      {"misc", test_misc},         {"request", test_request}, {"context", test_context}, {"kiln", test_kiln},
      {"response", test_response}, {"header", test_header},   {"naming", test_naming},
      {"parts", test_parts},       {"route", test_route},
      {"route_order", test_route_order},
      {"gonames", test_gonames},
      {"kiln_version", test_kiln_version},
  };
  for (size_t i = 0; i < sizeof tests / sizeof tests[0]; i++) {
    int before = check_failures;
    tests[i].run();
    printf("%s  %s\n", check_failures == before ? "ok  " : "FAIL", tests[i].name);
  }
  return check_failures ? 1 : 0;
}
