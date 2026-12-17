/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * A small JSON reader for the examples and tests. It is not part of the
 * library, which hands JSON over as bytes: a plugin uses the JSON parser of
 * its choice. Copy this one if it is enough for you.
 */
#ifndef KILN_EXAMPLES_JSON_H
#define KILN_EXAMPLES_JSON_H

#include <stddef.h>

#ifdef __cplusplus
extern "C" {
#endif

typedef enum json_type { JSON_NULL, JSON_BOOL, JSON_NUMBER, JSON_STRING, JSON_ARRAY, JSON_OBJECT } json_type;

/* json_value is one value. raw and raw_len are its text in the input, which
 * must outlive it. */
typedef struct json_value {
  json_type type;
  int boolean;
  char *string; /* a string, decoded, or NULL */
  size_t string_len;
  const char *raw;
  size_t raw_len;
  struct json_value *items; /* the members of an array or an object */
  char **keys;              /* the keys of an object */
  size_t count;
} json_value;

/* json_parse reads len bytes of text. It returns NULL when they are not
 * JSON. Free the result with json_free. */
json_value *json_parse(const char *text, size_t len);

/* json_free frees a value from json_parse. */
void json_free(json_value *v);

/* json_get returns the member key of an object, or NULL. */
const json_value *json_get(const json_value *v, const char *key);

/* json_str returns the string at key of an object, or "". */
const char *json_str(const json_value *v, const char *key);

#ifdef __cplusplus
}
#endif

#endif
