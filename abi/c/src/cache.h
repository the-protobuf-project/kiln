/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * The entries of the cache of Contexts, and keeping it small. Nothing here
 * is part of the ABI.
 */
#ifndef KILN_ABI_CACHE_H
#define KILN_ABI_CACHE_H

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

/* KILN_CACHE_LIMIT is the most bytes the cache holds, as in abi/go. */
#define KILN_CACHE_LIMIT ((long long)256 << 20)

/* kiln_fnv64 returns the FNV-1a hash of data, 64 bits. */
uint64_t kiln_fnv64(const uint8_t *data, size_t len);
/* kiln_cache_entry returns the bytes of an entry, freed by the caller: a
 * magic, the key and the value each after its length, and the hash of all
 * of that. Numbers are 8 bytes, little-endian. */
uint8_t *kiln_cache_entry(const uint8_t *key, size_t key_len, const uint8_t *value, size_t value_len, size_t *len);
/* kiln_cache_parse finds the key and the value of an entry, and reports
 * whether it is whole. */
bool kiln_cache_parse(const uint8_t *data, size_t len, const uint8_t **key, size_t *key_len, const uint8_t **value,
                      size_t *value_len);
/* kiln_cache_trim removes the entries of dir used longest ago until the
 * rest hold at most limit bytes, and files that a run left half written an
 * hour ago. */
void kiln_cache_trim(const char *dir, long long limit);

#endif
