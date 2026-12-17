/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * A growing buffer for the echo plugin, and Go's %q quoting of a string, so
 * that the C echo writes what the Go one does.
 */
#ifndef KILN_EXAMPLES_QUOTE_H
#define KILN_EXAMPLES_QUOTE_H

#include <stddef.h>

#ifdef __cplusplus
extern "C" {
#endif

/* echo_buf is a growing string; the zero value is empty. */
typedef struct echo_buf {
  char *data;
  size_t len, cap;
} echo_buf;

/* buf_add adds n bytes; buf_printf adds formatted text. */
void buf_add(echo_buf *b, const char *s, size_t n);
void buf_printf(echo_buf *b, const char *fmt, ...);

/* buf_quote adds s as Go's strconv.Quote writes it: in double quotes, with
 * escapes for quotes, backslashes, control characters and bytes that are
 * not UTF-8. */
void buf_quote(echo_buf *b, const char *s);

/* buf_free frees the buffer's memory. */
void buf_free(echo_buf *b);

#ifdef __cplusplus
}
#endif

#endif
