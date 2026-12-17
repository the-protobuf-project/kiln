// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0
//
// kiln/abi.h compiles as C++ and links from C++, with extern "C".
#include <cstdio>
#include <cstring>
#include <memory>

#include "kiln/abi.h"

int main() {
  int failures = 0;
  auto check = [&](bool ok, const char* what) {
    if (!ok) {
      std::fprintf(stderr, "failed: %s\n", what);
      failures++;
    }
  };
  check(kiln_abi_version() == KILN_ABI_VERSION, "version");
  kiln_plugin* raw = nullptr;
  check(kiln_plugin_new(&raw) == KILN_OK, "kiln_plugin_new");
  std::unique_ptr<kiln_plugin, decltype(&kiln_plugin_free)> p(raw, &kiln_plugin_free);
  check(kiln_plugin_read(p.get(), nullptr, 0) == KILN_OK, "read");
  const char text[] = "hello";
  check(kiln_write(p.get(), "a.txt", reinterpret_cast<const uint8_t*>(text), std::strlen(text)) == KILN_OK, "write");
  const uint8_t* out = nullptr;
  size_t len = 0;
  check(kiln_response(p.get(), &out, &len) == KILN_OK && len > 0, "response");
  std::unique_ptr<char, decltype(&kiln_free)> name(kiln_naming_snake("HTTPServer"), &kiln_free);
  check(name && std::strcmp(name.get(), "http_server") == 0, "snake");
  std::printf("%s  cxx\n", failures ? "FAIL" : "ok  ");
  return failures ? 1 : 0;
}
