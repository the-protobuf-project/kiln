/* Uses tpp_kiln.abi's C library from another Bazel module, as a plugin
 * built with Bazel would. */
#include <stdio.h>
#include <string.h>

#include "kiln/abi.h"

int main(void) {
  int failed = 0;
  if (kiln_abi_version() / 10000 != 1) failed = 1, fprintf(stderr, "version %u\n", (unsigned)kiln_abi_version());
  kiln_plugin *p;
  if (kiln_plugin_new(&p) != KILN_OK || kiln_plugin_read(p, NULL, 0) != KILN_OK) return 1;
  kiln_header *h = kiln_header_new();
  kiln_header_set(h, KILN_HEADER_TOOL, "protoc-gen-e2e");
  char *text = kiln_header_render(h, "#");
  if (kiln_write(p, "hello.txt", (const uint8_t *)text, strlen(text)) != KILN_OK) failed = 1;
  const uint8_t *out;
  size_t len;
  if (kiln_response(p, &out, &len) != KILN_OK || len == 0) failed = 1;
  char *name = kiln_naming_go_name("book_shelf");
  if (strcmp(name, "BookShelf") != 0) failed = 1, fprintf(stderr, "go_name %s\n", name);
  kiln_free(name);
  kiln_free(text);
  kiln_header_free(h);
  kiln_plugin_free(p);
  return failed;
}
