/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Runs a plugin on a request and compares the one file it writes with a
 * golden file:
 *
 *   plugin_run PLUGIN REQUEST GOLDEN [--update]
 *
 * tests/testdata/echo.request.binpb is what "kiln --emit=plugin-request"
 * writes for four protos, one in each of proto2, proto3, 2023 and 2024, with
 * kiln's Context attached; echo.txt is what the Go protoc-gen-echo writes for
 * it. The C and C++ echo plugins must write the same.
 */
/* POSIX: posix_spawn, mkdtemp, setenv, popen. */
#if defined(__APPLE__)
#define _DARWIN_C_SOURCE
#elif !defined(_WIN32)
#define _XOPEN_SOURCE 700
#endif
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include "google/protobuf/compiler/plugin.upb.h"

#ifdef _WIN32
#define popen _popen
#define pclose _pclose
#endif

static char *slurp(FILE *f, size_t *len) {
  size_t cap = 1 << 16, n = 0, got;
  char *buf = malloc(cap);
  while (buf && (got = fread(buf + n, 1, cap - n, f)) > 0) {
    n += got;
    if (n == cap) buf = realloc(buf, cap *= 2);
  }
  *len = n;
  return buf;
}

int main(int argc, char **argv) {
  if (argc < 4) {
    fprintf(stderr, "usage: plugin_run PLUGIN REQUEST GOLDEN [--update]\n");
    return 2;
  }
  char cmd[4096];
  snprintf(cmd, sizeof cmd, "\"%s\" < \"%s\"", argv[1], argv[2]);
  FILE *out = popen(cmd, "r");
  if (!out) return perror("popen"), 1;
  size_t len;
  char *data = slurp(out, &len);
  if (pclose(out) != 0) return fprintf(stderr, "%s failed\n", argv[1]), 1;
  upb_Arena *a = upb_Arena_New();
  google_protobuf_compiler_CodeGeneratorResponse *r = google_protobuf_compiler_CodeGeneratorResponse_parse(data, len, a);
  free(data); /* the response aliases no input */
  if (!r) return upb_Arena_Free(a), fprintf(stderr, "%s wrote no response\n", argv[1]), 1;
  upb_StringView err = google_protobuf_compiler_CodeGeneratorResponse_error(r);
  if (err.size) return upb_Arena_Free(a), fprintf(stderr, "%s failed: %.*s\n", argv[1], (int)err.size, err.data), 1;
  size_t n;
  const google_protobuf_compiler_CodeGeneratorResponse_File *const *files =
      google_protobuf_compiler_CodeGeneratorResponse_file(r, &n);
  if (n != 1) return upb_Arena_Free(a), fprintf(stderr, "%s wrote %zu files, not 1\n", argv[1], n), 1;
  upb_StringView got = google_protobuf_compiler_CodeGeneratorResponse_File_content(files[0]);
  if (argc == 5 && strcmp(argv[4], "--update") == 0) {
    FILE *g = fopen(argv[3], "wb");
    if (!g || fwrite(got.data, 1, got.size, g) != got.size) return 1;
    fclose(g);
    printf("wrote %s\n", argv[3]);
    upb_Arena_Free(a);
    return 0;
  }
  FILE *g = fopen(argv[3], "rb");
  if (!g) return perror(argv[3]), 1;
  size_t want_len;
  char *want = slurp(g, &want_len);
  fclose(g);
  if (want_len != got.size || memcmp(want, got.data, got.size) != 0) {
    fprintf(stderr, "%s wrote:\n%.*s\nwant:\n%.*s\n", argv[1], (int)got.size, got.data, (int)want_len, want);
    free(want);
    upb_Arena_Free(a);
    return 1;
  }
  printf("ok    %s\n", argv[1]);
  free(want);
  upb_Arena_Free(a);
  return 0;
}
