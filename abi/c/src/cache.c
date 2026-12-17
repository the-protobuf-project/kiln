/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * The cache of Contexts that kiln made under protoc and buf, as abi/go keeps
 * it: the same directory, keys and entries (see abi/go/plugin/cache.go).
 * Every failure is quiet: a cache only saves time.
 */
/* POSIX: mkstemp, futimens, st_mtim. */
#if defined(__APPLE__)
#define _DARWIN_C_SOURCE
#elif !defined(_WIN32)
#define _XOPEN_SOURCE 700
#endif
#include "internal.h"

#ifndef _WIN32

#include <errno.h>
#include <fcntl.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <unistd.h>

#include "cache.h"

#if defined(__APPLE__)
#define MTIME(st) ((st).st_mtimespec)
#else
#define MTIME(st) ((st).st_mtim)
#endif

struct kiln_cache {
  char *dir, *path;
  uint8_t *key;
  size_t key_len;
};

/* dir_of returns the directory of the cache, or NULL when it is off. */
static char *dir_of(void) {
  const char *env = getenv("KILN_PLUGIN_CACHE"), *base = NULL, *home = getenv("HOME");
  if (env && strcmp(env, "off") == 0) return NULL;
  if (env && *env) return kiln_dup(env);
  kiln_buf b = {0};
#if defined(__APPLE__)
  if (!home || !*home) return NULL;
  kiln_buf_adds(&b, home);
  kiln_buf_adds(&b, "/Library/Caches");
#else
  base = getenv("XDG_CACHE_HOME");
  if (base && *base) {
    kiln_buf_adds(&b, base);
  } else if (home && *home) {
    kiln_buf_adds(&b, home);
    kiln_buf_adds(&b, "/.cache");
  } else {
    return NULL;
  }
#endif
  (void)base;
  kiln_buf_adds(&b, "/kiln/plugin-context");
  return kiln_buf_finish(&b);
}

/* read_all reads the file at path, or returns false. */
static bool read_all(const char *path, uint8_t **out, size_t *len) {
  int fd = open(path, O_RDONLY);
  if (fd < 0) return false;
  bool ok = kiln_read_fd(fd, out, len) == KILN_OK;
  close(fd);
  return ok;
}

/* key returns everything that the Context depends on: which kiln it is (its
 * path, size and time of change), kiln.yaml in the working directory, and
 * the set. */
static bool key(kiln_cache *c, const char *kiln, const uint8_t *set, size_t len) {
  struct stat st;
  if (stat(kiln, &st) != 0) return false;
  uint8_t *config = NULL;
  size_t config_len = 0;
  long long size = -1;
  if (read_all("kiln.yaml", &config, &config_len)) size = (long long)config_len;
  else if (errno != ENOENT) return false;
  long long mtime = (long long)MTIME(st).tv_sec * 1000000000LL + (long long)MTIME(st).tv_nsec;
  char head[96];
  kiln_buf b = {0};
  kiln_buf_adds(&b, "kiln-plugin-context 1\nkiln ");
  kiln_buf_adds(&b, kiln);
  snprintf(head, sizeof head, "\nsize %lld\nmtime %lld\nkiln.yaml %lld\n", (long long)st.st_size, mtime, size);
  kiln_buf_adds(&b, head);
  kiln_buf_add(&b, (const char *)config, config_len);
  snprintf(head, sizeof head, "\nset %zu\n", len);
  kiln_buf_adds(&b, head);
  kiln_buf_add(&b, (const char *)set, len);
  free(config);
  c->key_len = b.len;
  c->key = (uint8_t *)kiln_buf_finish(&b);
  return c->key != NULL;
}

kiln_cache *kiln_cache_open(const char *kiln, const uint8_t *set, size_t len) {
  kiln_cache *c = calloc(1, sizeof *c);
  if (!c || !(c->dir = dir_of()) || !key(c, kiln, set, len)) return kiln_cache_free(c), NULL;
  char name[32];
  snprintf(name, sizeof name, "/%016llx.ctx", (unsigned long long)kiln_fnv64(c->key, c->key_len));
  kiln_buf b = {0};
  kiln_buf_adds(&b, c->dir);
  kiln_buf_adds(&b, name);
  if (!(c->path = kiln_buf_finish(&b))) return kiln_cache_free(c), NULL;
  return c;
}

void kiln_cache_free(kiln_cache *c) {
  if (!c) return;
  free(c->dir), free(c->path), free(c->key), free(c);
}

void kiln_cache_drop(kiln_cache *c) {
  if (c) unlink(c->path);
}

bool kiln_cache_get(kiln_cache *c, uint8_t **out, size_t *len) {
  uint8_t *data;
  size_t n;
  const uint8_t *k, *v;
  size_t kn, vn;
  if (!c || !read_all(c->path, &data, &n)) return false;
  bool whole = kiln_cache_parse(data, n, &k, &kn, &v, &vn);
  bool hit = whole && kn == c->key_len && memcmp(k, c->key, kn) == 0 && (*out = malloc(vn ? vn : 1)) != NULL;
  if (hit) {
    memcpy(*out, v, vn);
    *len = vn;
    utimensat(AT_FDCWD, c->path, NULL, 0);
  }
  free(data);
  if (!whole) kiln_cache_drop(c);
  return hit;
}

/* mkdirs makes dir and the directories above it. */
static bool mkdirs(char *dir) {
  for (char *s = dir + 1; *s; s++) {
    if (*s != '/') continue;
    *s = '\0';
    bool ok = mkdir(dir, 0700) == 0 || errno == EEXIST;
    *s = '/';
    if (!ok) return false;
  }
  return mkdir(dir, 0700) == 0 || errno == EEXIST;
}

void kiln_cache_put(kiln_cache *c, const uint8_t *value, size_t len) {
  size_t n;
  uint8_t *entry = c && mkdirs(c->dir) ? kiln_cache_entry(c->key, c->key_len, value, len, &n) : NULL;
  kiln_buf b = {0};
  kiln_buf_adds(&b, c ? c->dir : "");
  kiln_buf_adds(&b, "/tmp-XXXXXX");
  char *tmp = kiln_buf_finish(&b);
  int fd = entry && tmp ? mkstemp(tmp) : -1;
  if (fd >= 0) {
    bool ok = write(fd, entry, n) == (ssize_t)n;
    ok = close(fd) == 0 && ok && rename(tmp, c->path) == 0;
    if (!ok) unlink(tmp);
    else kiln_cache_trim(c->dir, KILN_CACHE_LIMIT);
  }
  free(tmp);
  free(entry);
}

#else
typedef int kiln_cache_empty; /* ISO C wants something in a file. */
#endif
