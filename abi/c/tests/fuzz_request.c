/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * The fuzz target of the request reader, for libFuzzer: any bytes, read as
 * a request, with every getter called on what is read. It never runs kiln.
 */
#include <stddef.h>
#include <stdint.h>

#include "kiln/abi.h"

int LLVMFuzzerTestOneInput(const uint8_t *data, size_t size);

int LLVMFuzzerTestOneInput(const uint8_t *data, size_t size) {
  kiln_plugin *p;
  if (kiln_plugin_new(&p) != KILN_OK) return 0;
  if (kiln_plugin_read(p, data, size) == KILN_OK) {
    size_t n;
    kiln_parameter(p, &n);
    for (size_t i = 0; i < kiln_param_count(p); i++) kiln_param(p, kiln_param_key(p, i));
    for (size_t i = 0; i < kiln_file_to_generate_count(p); i++) kiln_edition_of(p, kiln_file_to_generate(p, i));
    for (size_t i = 0; i < kiln_file_count(p); i++) {
      kiln_file_descriptor(p, i, &n);
      kiln_edition_name(kiln_edition_of(p, kiln_file_name(p, i)));
    }
    kiln_compiler(p);
    if (kiln_attached(p) && kiln_context_load(p) == KILN_OK) {
      const uint8_t *json;
      size_t count;
      kiln_ir(p, &json, &n);
      kiln_facts(p, &json, &n);
      kiln_context_file_count(p, &count);
      for (size_t i = 0; i < count; i++) kiln_context_file(p, i, NULL, NULL);
    }
    kiln_write(p, "out.txt", data, size);
    const uint8_t *out;
    kiln_response(p, &out, &n);
  }
  kiln_plugin_free(p);
  return 0;
}
