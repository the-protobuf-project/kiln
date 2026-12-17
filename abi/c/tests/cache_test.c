/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * The cache of Contexts: its entries are those of abi/go, byte for byte, and
 * a plugin under protoc runs kiln once for the same files.
 */
/* POSIX: setenv. */
#if defined(__APPLE__)
#define _DARWIN_C_SOURCE
#elif !defined(_WIN32)
#define _XOPEN_SOURCE 700
#endif
#include "check.h"

#ifndef _WIN32

#include <dirent.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <unistd.h>

#include "../src/cache.h"
#include "kiln/abi.h"
#include "request.h"

/* load runs a plugin under "protoc" and loads the Context. */
static kiln_status load(void) {
  size_t len;
  uint8_t *req = make_request(&len, NULL);
  kiln_plugin *p;
  CHECK(kiln_plugin_new(&p) == KILN_OK);
  CHECK(kiln_plugin_read(p, req, len) == KILN_OK);
  kiln_status s = kiln_context_load(p);
  kiln_plugin_free(p);
  free(req);
  return s;
}

/* runs returns how often the fake kiln in dir ran. */
static long runs(const char *dir) {
  char path[1024];
  struct stat st;
  snprintf(path, sizeof path, "%s/runs", dir);
  return stat(path, &st) == 0 ? (long)st.st_size / 4 : 0;
}

/* slurp reads the file at path, or returns NULL. */
static uint8_t *slurp(const char *path, size_t *len) {
  FILE *f = fopen(path, "rb");
  uint8_t *data = f ? malloc(1 << 20) : NULL;
  *len = data ? fread(data, 1, 1 << 20, f) : 0;
  if (f) fclose(f);
  return data;
}

/* entry returns the path of the one entry in cache, or "". */
static const char *entry(const char *cache) {
  static char path[1200];
  path[0] = '\0';
  DIR *d = opendir(cache);
  for (struct dirent *e; d && (e = readdir(d)) != NULL;) {
    if (strstr(e->d_name, ".ctx")) snprintf(path, sizeof path, "%s/%s", cache, e->d_name);
  }
  if (d) closedir(d);
  return path;
}

/* shared checks the entry that abi/go writes for the key "key". */
static void shared(void) {
  size_t n, want_len, name_len, kn, vn;
  uint8_t *e = kiln_cache_entry((const uint8_t *)"key", 3, (const uint8_t *)"value", 5, &n);
  char *want = read_testdata("cache/entry.bin", &want_len), *name = read_testdata("cache/name.txt", &name_len);
  CHECK(e && want && want_len == n && memcmp(e, want, n) == 0);
  const uint8_t *k, *v;
  CHECK(want && kiln_cache_parse((const uint8_t *)want, want_len, &k, &kn, &v, &vn) && kn == 3 && vn == 5);
  for (size_t i = 0; e && i < n; i++) {
    e[i] ^= 0x20;
    CHECK(!kiln_cache_parse(e, n, &k, &kn, &v, &vn));
    e[i] ^= 0x20;
  }
  char got[32];
  snprintf(got, sizeof got, "%016llx\n", (unsigned long long)kiln_fnv64((const uint8_t *)"key", 3));
  CHECK_STR(got, name);
  free(e), free(want), free(name);
}

void test_cache(const char *dir, const char *kiln) {
  shared();
  char cache[600], runs_path[600];
  snprintf(cache, sizeof cache, "%s/cache", dir);
  snprintf(runs_path, sizeof runs_path, "%s/runs", dir);
  unlink(runs_path);
  setenv("KILN", kiln, 1);
  setenv("KILN_PLUGIN_CACHE", cache, 1);
  CHECK(load() == KILN_OK && load() == KILN_OK && runs(dir) == 1);
  /* The entry holds what kiln wrote, under the name of its key. */
  size_t n, kn, vn, ctx_len;
  uint8_t *data = NULL;
  const uint8_t *k, *v;
  char ctx_path[600], name[40];
  snprintf(ctx_path, sizeof ctx_path, "%s/context.binpb", dir);
  data = slurp(entry(cache), &n);
  CHECK(data != NULL);
  if (data) {
    uint8_t *ctx = slurp(ctx_path, &ctx_len);
    CHECK(kiln_cache_parse(data, n, &k, &kn, &v, &vn) && ctx && vn == ctx_len && memcmp(v, ctx, vn) == 0);
    free(ctx);
    snprintf(name, sizeof name, "/%016llx.ctx", (unsigned long long)kiln_fnv64(k, kn));
    CHECK(strstr(entry(cache), name) != NULL);
    CHECK(kn > 30 && memcmp(k, "kiln-plugin-context 1\nkiln ", 27) == 0);
    /* A corrupt entry is not used, and is written again. */
    data[n / 2] ^= 1;
    FILE *f = fopen(entry(cache), "wb");
    if (f) fwrite(data, 1, n, f), fclose(f);
  }
  free(data);
  CHECK(load() == KILN_OK && runs(dir) == 2);
  CHECK(load() == KILN_OK && runs(dir) == 2);
  setenv("KILN_PLUGIN_CACHE", "off", 1);
  CHECK(load() == KILN_OK && runs(dir) == 3);
  unlink(entry(cache));
  rmdir(cache);
}

#else
void test_cache(const char *dir, const char *kiln) {
  (void)dir;
  (void)kiln;
}
#endif
