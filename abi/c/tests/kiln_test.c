/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Under protoc and buf the library runs kiln for the Context. These tests
 * run fake kiln programs, shell scripts, in a temporary directory.
 */
/* POSIX: posix_spawn, mkdtemp, setenv, popen. */
#if defined(__APPLE__)
#define _DARWIN_C_SOURCE
#elif !defined(_WIN32)
#define _XOPEN_SOURCE 700
#endif
#include "check.h"

#ifdef _WIN32
void test_kiln(void) {}
#else

#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <unistd.h>

#include "google/protobuf/descriptor.upb.h"
#include "kiln/abi.h"
#include "request.h"

static char dir[512];

/* test_cache tests the cache with the fake kiln at kiln; see cache_test.c. */
void test_cache(const char *dir, const char *kiln);

static void put(const char *name, const void *data, size_t len, int mode) {
  char path[1024];
  snprintf(path, sizeof path, "%s/%s", dir, name);
  FILE *f = fopen(path, "wb");
  CHECK(f != NULL);
  if (!f) return;
  fwrite(data, 1, len, f);
  fclose(f);
  chmod(path, (mode_t)mode);
}

/* script writes a fake kiln, named name, that runs body. */
static void script(const char *name, const char *body) {
  char text[2048];
  int n = snprintf(text, sizeof text, "#!/bin/sh\nD='%s'\necho run >> \"$D/runs\"\n%s\n", dir, body);
  put(name, text, (size_t)n, 0755);
}

/* run reads the request, with KILN set to kiln, and loads the Context. */
static kiln_status run(const char *kiln, kiln_plugin **out) {
  size_t len;
  uint8_t *req = make_request(&len, NULL);
  if (kiln) setenv("KILN", kiln, 1);
  else unsetenv("KILN");
  CHECK(kiln_plugin_new(out) == KILN_OK);
  CHECK(kiln_plugin_read(*out, req, len) == KILN_OK);
  free(req);
  return kiln_context_load(*out);
}

static char *path_of(const char *name) {
  static char path[1024];
  snprintf(path, sizeof path, "%s/%s", dir, name);
  return path;
}

void test_kiln(void) {
  const char *tmp = getenv("TEST_TMPDIR") ? getenv("TEST_TMPDIR") : getenv("TMPDIR") ? getenv("TMPDIR") : "/tmp";
  snprintf(dir, sizeof dir, "%s/kiln-c-test-XXXXXX", tmp);
  CHECK(mkdtemp(dir) != NULL);
  size_t clen;
  uint8_t *ctx = make_context(&clen, "kiln.ir.v1");
  put("context.binpb", ctx, clen, 0644);
  free(ctx);
  setenv("KILN_PLUGIN_CACHE", "off", 1);
  script("good", "case \"$1 $2\" in '--emit=plugin-context -') cat > \"$D/set.binpb\" && cat \"$D/context.binpb\"; exit ;; esac\n"
                 "exit 9");
  script("old", "case \"$1\" in --emit=plugin-context=*) ;; *) printf 'error[proto::input]: cannot read input\\n --> -\\n' >&2; exit 1 ;; esac\n"
                "cp \"$2\" \"$D/set.binpb\" && cp \"$D/context.binpb\" \"${1#--emit=plugin-context=}\"");
  script("broken", "echo 'api.proto:1:1: broken' >&2\nexit 3");
  script("silent", "exit 0");

  kiln_plugin *p;
  CHECK(run(path_of("good"), &p) == KILN_OK);
  const uint8_t *data;
  size_t n;
  CHECK(kiln_ir(p, &data, &n) == KILN_OK && n == strlen("{\"ir\":1}"));
  CHECK(kiln_attached(p) == 0);
  CHECK_STR(kiln_compiler(p), "protoc v6.31.1-rc1"); /* the compiler is not kiln */
  kiln_plugin_free(p);
  /* kiln got every file of the request, a file to generate from
   * source_file_descriptors. */
  char *set = NULL;
  size_t set_len = 0;
  FILE *f = fopen(path_of("set.binpb"), "rb");
  CHECK(f != NULL);
  if (f) {
    set = malloc(1 << 16);
    set_len = fread(set, 1, 1 << 16, f);
    fclose(f);
  }
  upb_Arena *a = upb_Arena_New();
  google_protobuf_FileDescriptorSet *fds = set ? google_protobuf_FileDescriptorSet_parse(set, set_len, a) : NULL;
  size_t count = 0;
  const google_protobuf_FileDescriptorProto *const *files = fds ? google_protobuf_FileDescriptorSet_file(fds, &count) : NULL;
  CHECK(count == 5);
  if (count == 5) CHECK(google_protobuf_FileDescriptorProto_package(files[3]).size == strlen("source"));
  upb_Arena_Free(a);
  free(set);

  /* An older kiln, which takes - for a proto, is run on files. */
  unlink(path_of("runs"));
  CHECK(run(path_of("old"), &p) == KILN_OK);
  CHECK(kiln_ir(p, &data, &n) == KILN_OK && n == strlen("{\"ir\":1}"));
  kiln_plugin_free(p);
  struct stat st;
  CHECK(stat(path_of("runs"), &st) == 0 && st.st_size == 8);

  /* kiln fails: its output is in the error, and it runs only once. */
  unlink(path_of("runs"));
  CHECK(run(path_of("broken"), &p) == KILN_ERR_KILN_FAILED);
  CHECK(strstr(kiln_last_error(p), "could not compile the request's files (exit status 3):\napi.proto:1:1: broken") != NULL);
  CHECK(kiln_ir(p, &data, &n) == KILN_ERR_KILN_FAILED && data == NULL);
  kiln_plugin_free(p);
  CHECK(stat(path_of("runs"), &st) == 0 && st.st_size == 4);

  CHECK(run(path_of("silent"), &p) == KILN_ERR_KILN_FAILED);
  CHECK(strstr(kiln_last_error(p), "wrote no Context; it may be too old for this plugin") != NULL);
  kiln_plugin_free(p);

  CHECK(run(path_of("missing"), &p) == KILN_ERR_NO_KILN);
  CHECK(strstr(kiln_last_error(p), "which is no program to run") != NULL);
  kiln_plugin_free(p);

  /* No KILN, and no kiln on PATH. */
  char *old_path = getenv("PATH") ? strdup(getenv("PATH")) : NULL;
  char path[1100];
  snprintf(path, sizeof path, "%s:/usr/bin:/bin", dir);
  setenv("PATH", path, 1);
  CHECK(run(NULL, &p) == KILN_ERR_NO_KILN);
  CHECK(strncmp(kiln_last_error(p), "this plugin reads the API graph and facts from kiln, which is not installed", 70) == 0);
  kiln_plugin_free(p);
  /* kiln on PATH. */
  char good[1024];
  snprintf(good, sizeof good, "%s", path_of("good"));
  CHECK(rename(good, path_of("kiln")) == 0);
  CHECK(run(NULL, &p) == KILN_OK);
  kiln_plugin_free(p);
  if (old_path) setenv("PATH", old_path, 1);
  free(old_path);
  unsetenv("KILN");
  test_cache(dir, path_of("kiln"));
  const char *names[] = {"kiln", "old", "broken", "silent", "context.binpb", "set.binpb", "runs"};
  for (size_t i = 0; i < sizeof names / sizeof names[0]; i++) unlink(path_of(names[i]));
  rmdir(dir);
}
#endif
