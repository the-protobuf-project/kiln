/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * The getters of the request.
 */
#include <string.h>

#include "internal.h"

const uint8_t *kiln_request_raw(const kiln_plugin *p, size_t *len) {
  if (len) *len = p && p->read ? p->raw_len : 0;
  return p && p->read ? (const uint8_t *)p->raw : NULL;
}

const char *kiln_parameter(const kiln_plugin *p, size_t *len) {
  if (len) *len = p && p->read ? p->parameter_len : 0;
  return p && p->read ? p->parameter : "";
}

const char *kiln_param(const kiln_plugin *p, const char *key) {
  if (!p || !key) return NULL;
  for (size_t i = 0; i < p->param_count; i++) {
    if (strcmp(p->param_keys[i], key) == 0) return p->param_values[i];
  }
  return NULL;
}

size_t kiln_param_count(const kiln_plugin *p) { return p ? p->param_count : 0; }

const char *kiln_param_key(const kiln_plugin *p, size_t index) {
  return p && index < p->param_count ? p->param_keys[index] : NULL;
}

const char *kiln_param_value(const kiln_plugin *p, size_t index) {
  return p && index < p->param_count ? p->param_values[index] : NULL;
}

size_t kiln_file_to_generate_count(const kiln_plugin *p) { return p ? p->gen_count : 0; }

const char *kiln_file_to_generate(const kiln_plugin *p, size_t index) {
  return p && index < p->gen_count ? p->gen[index] : NULL;
}

size_t kiln_file_count(const kiln_plugin *p) { return p ? p->file_count : 0; }

const char *kiln_file_name(const kiln_plugin *p, size_t index) {
  return p && index < p->file_count ? p->files[index].name : NULL;
}

ptrdiff_t kiln_file_index(const kiln_plugin *p, const char *path) {
  if (!p || !path) return -1;
  for (size_t i = 0; i < p->file_count; i++) {
    if (strcmp(p->files[i].name, path) == 0) return (ptrdiff_t)i;
  }
  return -1;
}

const uint8_t *kiln_file_descriptor(const kiln_plugin *p, size_t index, size_t *len) {
  if (!p || index >= p->file_count) {
    if (len) *len = 0;
    return NULL;
  }
  if (len) *len = p->files[index].descriptor_len;
  return p->files[index].descriptor;
}

kiln_edition kiln_edition_of(const kiln_plugin *p, const char *path) {
  ptrdiff_t i = kiln_file_index(p, path);
  return i < 0 ? KILN_EDITION_UNKNOWN : p->files[i].edition;
}

const char *kiln_compiler(const kiln_plugin *p) {
  return p && p->read ? p->compiler : "";
}
