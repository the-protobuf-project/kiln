/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * A small test runner: CHECK and CHECK_STR record a failure and go on.
 */
#ifndef KILN_TESTS_CHECK_H
#define KILN_TESTS_CHECK_H

#include <stddef.h>
#include <stdint.h>

extern int check_failures;
/* testdata is the directory of abi/testdata. */
extern const char *testdata;

void check_fail(const char *file, int line, const char *what);
void check_str(const char *file, int line, const char *got, const char *want, const char *what);

#define CHECK(cond) ((cond) ? (void)0 : check_fail(__FILE__, __LINE__, #cond))
#define CHECK_STR(got, want) check_str(__FILE__, __LINE__, (got), (want), #got)

/* read_file reads a file under testdata into a malloc'd, NUL-terminated
 * buffer, or returns NULL. */
char *read_testdata(const char *name, size_t *len);

/* The tests. */
void test_misc(void);
void test_request(void);
void test_context(void);
void test_kiln(void);
void test_response(void);
void test_header(void);
void test_naming(void);
void test_parts(void);
void test_route(void);
void test_route_order(void);
void test_gonames(void);
void test_kiln_version(void);

#endif
