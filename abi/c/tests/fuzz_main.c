/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Runs the fuzz target without libFuzzer, as a test: on the requests of the
 * tests, on every prefix of them, and on them with each byte changed. With
 * "--seeds DIR" it writes those requests into DIR, as a seed corpus for
 * libFuzzer.
 */
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include "request.h"

int LLVMFuzzerTestOneInput(const uint8_t *data, size_t size);

int main(int argc, char **argv) {
  const char *formats[] = {NULL, "kiln.ir.v1", "kiln.ir.v2"};
  for (int i = 0; i < 3; i++) {
    size_t len;
    uint8_t *req = make_request(&len, formats[i]);
    if (argc == 3 && strcmp(argv[1], "--seeds") == 0) {
      char path[1024];
      snprintf(path, sizeof path, "%s/request%d.binpb", argv[2], i);
      FILE *f = fopen(path, "wb");
      if (!f || fwrite(req, 1, len, f) != len) return 1;
      fclose(f);
      free(req);
      continue;
    }
    for (size_t n = 0; n <= len; n++) LLVMFuzzerTestOneInput(req, n);
    for (size_t at = 0; at < len; at++) {
      uint8_t *changed = malloc(len);
      memcpy(changed, req, len);
      changed[at] ^= (uint8_t)(0x5a + at);
      LLVMFuzzerTestOneInput(changed, len);
      free(changed);
    }
    free(req);
  }
  printf("ok    fuzz_request\n");
  return 0;
}
