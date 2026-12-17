// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0
//
// protoc-gen-echo in C++, on the C header: the same output as the C and Go
// ones. It shows that kiln/abi.h is usable from C++ as it is.
#include <cstring>
#include <memory>
#include <string>

#include "../echo/quote.h"
#include "../json/json.h"
#include "kiln/abi.h"

namespace {

using Json = std::unique_ptr<json_value, decltype(&json_free)>;

// Parse reads JSON that kiln sent, or returns null.
Json Parse(const uint8_t* data, size_t len) {
  return Json(json_parse(reinterpret_cast<const char*>(data), len), &json_free);
}

// Fact returns the raw JSON of a fact, or "".
std::string Fact(const json_value* facts, const std::string& kind, const std::string& name,
                 const std::string& file, const char* key) {
  const json_value* nodes = json_get(facts, "nodes");
  for (size_t i = 0; nodes && i < nodes->count; i++) {
    const json_value* n = &nodes->items[i];
    if (kind == json_str(n, "kind") && name == json_str(n, "name") && file == json_str(n, "file")) {
      const json_value* v = json_get(json_get(json_get(n, "facts"), key), "value");
      return v ? std::string(v->raw, v->raw_len) : "";
    }
  }
  return "";
}

std::string Quote(const char* s) {
  echo_buf b = {};
  buf_quote(&b, s);
  std::string out(b.data, b.len);
  buf_free(&b);
  return out;
}

void Echo(std::string& out, kiln_plugin* p, const json_value* f, const json_value* facts) {
  const std::string name = json_str(f, "name");
  out += name + " " + kiln_edition_name(kiln_edition_of(p, name.c_str())) + " syntax=" + json_str(f, "syntax") +
         " edition=" + json_str(f, "edition") + "\n";
  const json_value* messages = json_get(f, "messages");
  for (size_t i = 0; messages && i < messages->count; i++) {
    const char* m = json_str(&messages->items[i], "name");
    out += std::string("  message ") + m + " " + Quote(json_str(&messages->items[i], "comment")) +
           " stored=" + Fact(facts, "message", m, name, "aip.stored") + "\n";
  }
  const json_value* services = json_get(f, "services");
  for (size_t i = 0; services && i < services->count; i++) {
    const json_value* methods = json_get(&services->items[i], "methods");
    for (size_t j = 0; methods && j < methods->count; j++) {
      const char* m = json_str(&methods->items[j], "name");
      out += std::string("  method ") + m + " class=" + Fact(facts, "method", m, name, "aip.method_class") +
             " read_only=" + Fact(facts, "method", m, name, "aip.read_only") + "\n";
    }
  }
}

int Generate(kiln_plugin* p, void*) {
  const uint8_t *ir_data, *facts_data;
  size_t ir_len, facts_len;
  if (kiln_ir(p, &ir_data, &ir_len) != KILN_OK || kiln_facts(p, &facts_data, &facts_len) != KILN_OK) return 1;
  Json ir = Parse(ir_data, ir_len), facts = Parse(facts_data, facts_len);
  if (!ir || !facts) return kiln_fail(p, "kiln sent JSON that does not decode"), 1;
  const char* greeting = kiln_param(p, "greeting");
  std::string out = std::string("greeting ") + (greeting ? greeting : "") + "\n";
  const json_value* files = json_get(ir.get(), "files");
  for (size_t i = 0; i < kiln_file_to_generate_count(p); i++) {
    for (size_t j = 0; files && j < files->count; j++) {
      if (std::strcmp(json_str(&files->items[j], "name"), kiln_file_to_generate(p, i)) == 0) {
        Echo(out, p, &files->items[j], facts.get());
      }
    }
  }
  return kiln_write(p, "echo.txt", reinterpret_cast<const uint8_t*>(out.data()), out.size()) != KILN_OK;
}

}  // namespace

int main() { return kiln_run(Generate, nullptr); }
