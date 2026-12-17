/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Requests for the tests, encoded with upb.
 */
#ifndef KILN_TESTS_REQUEST_H
#define KILN_TESTS_REQUEST_H

#include <stddef.h>
#include <stdint.h>

/* make_request returns an encoded CodeGeneratorRequest, which the caller
 * frees: files p2 (no syntax), p2b (proto2), p3, e23 and e24; e23 and p2 to
 * generate; e23 also in source_file_descriptors, with package "source";
 * the parameter "greeting=hi, a ,a=2,b=x=y,,flag"; protoc 6.31.1-rc1. With
 * ir_format set, kiln's Context is attached, made by make_context. */
uint8_t *make_request(size_t *len, const char *ir_format);

/* make_context returns an encoded kiln.plugin.v1.Context, which the caller
 * frees: kiln v0.4.0, the formats, ir "{\"ir\":1}", facts "{\"facts\":1}",
 * and the files e23 (2023) and p2 (proto2). */
uint8_t *make_context(size_t *len, const char *ir_format);

#endif
