/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * The entries of the cache of Contexts, byte for byte those of abi/go, and
 * keeping the cache under its limit.
 */
/* POSIX: st_mtim. */
#if defined(__APPLE__)
#define _DARWIN_C_SOURCE
#elif !defined(_WIN32)
#define _XOPEN_SOURCE 700
#endif
#include "cache.h"

#include <stdlib.h>
#include <string.h>

#define MAGIC "KILNCTX1"

uint64_t kiln_fnv64(const uint8_t *data, size_t len) {
  uint64_t h = 0xcbf29ce484222325ULL;
  for (size_t i = 0; i < len; i++) h = (h ^ data[i]) * 0x100000001b3ULL;
  return h;
}

static void put64(uint8_t *at, uint64_t v) {
  for (int i = 0; i < 8; i++) at[i] = (uint8_t)(v >> (8 * i));
}

static uint64_t get64(const uint8_t *at) {
  uint64_t v = 0;
  for (int i = 7; i >= 0; i--) v = v << 8 | at[i];
  return v;
}

uint8_t *kiln_cache_entry(const uint8_t *key, size_t key_len, const uint8_t *value, size_t value_len, size_t *len) {
  size_t n = 8 + 8 + key_len + 8 + value_len + 8;
  uint8_t *out = malloc(n), *at = out;
  if (!out) return NULL;
  memcpy(at, MAGIC, 8), at += 8;
  put64(at, key_len), at += 8;
  if (key_len) memcpy(at, key, key_len), at += key_len;
  put64(at, value_len), at += 8;
  if (value_len) memcpy(at, value, value_len), at += value_len;
  put64(at, kiln_fnv64(out, n - 8));
  *len = n;
  return out;
}

/* cut finds a part after its length at data, and moves data past it. */
static bool cut(const uint8_t **data, size_t *left, const uint8_t **part, size_t *len) {
  if (*left < 8) return false;
  uint64_t n = get64(*data);
  if (n > *left - 8) return false;
  *part = *data + 8, *len = (size_t)n;
  *data += 8 + n, *left -= 8 + (size_t)n;
  return true;
}

bool kiln_cache_parse(const uint8_t *data, size_t len, const uint8_t **key, size_t *key_len, const uint8_t **value,
                      size_t *value_len) {
  if (len < 32 || memcmp(data, MAGIC, 8) != 0 || kiln_fnv64(data, len - 8) != get64(data + len - 8)) return false;
  const uint8_t *at = data + 8;
  size_t left = len - 16;
  return cut(&at, &left, key, key_len) && cut(&at, &left, value, value_len) && left == 0;
}

#ifndef _WIN32

#include <dirent.h>
#include <stdio.h>
#include <sys/stat.h>
#include <time.h>
#include <unistd.h>

typedef struct entry {
  char *path;
  long long size;
  time_t at;
} entry;

static int older(const void *a, const void *b) {
  time_t x = ((const entry *)a)->at, y = ((const entry *)b)->at;
  return (x > y) - (x < y);
}

void kiln_cache_trim(const char *dir, long long limit) {
  DIR *d = opendir(dir);
  if (!d) return;
  entry *kept = NULL;
  size_t n = 0, cap = 0;
  long long total = 0;
  for (struct dirent *e; (e = readdir(d)) != NULL;) {
    size_t len = strlen(e->d_name);
    if (e->d_name[0] == '.') continue;
    char path[4096];
    struct stat st;
    if (snprintf(path, sizeof path, "%s/%s", dir, e->d_name) >= (int)sizeof path || stat(path, &st) != 0) continue;
    if (len < 4 || strcmp(e->d_name + len - 4, ".ctx") != 0) {
      if (time(NULL) - st.st_mtime > 3600) unlink(path);
      continue;
    }
    if (n == cap) {
      entry *bigger = realloc(kept, (cap = cap ? cap * 2 : 16) * sizeof *kept);
      if (!bigger) break;
      kept = bigger;
    }
    char *copy = malloc(strlen(path) + 1);
    if (!copy) break;
    strcpy(copy, path);
    kept[n++] = (entry){copy, (long long)st.st_size, st.st_mtime};
    total += (long long)st.st_size;
  }
  closedir(d);
  if (n) qsort(kept, n, sizeof *kept, older);
  for (size_t i = 0; i < n; i++) {
    if (total > limit) unlink(kept[i].path), total -= kept[i].size;
    free(kept[i].path);
  }
  free(kept);
}

#endif
