/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 */
#include "request.h"

#include <stdlib.h>
#include <string.h>

#include "google/protobuf/compiler/plugin.upb.h"
#include "google/protobuf/descriptor.upb.h"
#include "kiln/plugin/v1/plugin.upb.h"

static upb_StringView sv(const char *s) { return upb_StringView_FromString(s); }

static uint8_t *copy(const char *data, size_t n) {
  uint8_t *out = malloc(n ? n : 1);
  if (out && n) memcpy(out, data, n);
  return out;
}

static void add_file(google_protobuf_FileDescriptorProto *f, const char *name, const char *syntax, int edition,
                     const char *package) {
  google_protobuf_FileDescriptorProto_set_name(f, sv(name));
  google_protobuf_FileDescriptorProto_set_package(f, sv(package));
  if (syntax) google_protobuf_FileDescriptorProto_set_syntax(f, sv(syntax));
  if (edition) google_protobuf_FileDescriptorProto_set_edition(f, edition);
}

uint8_t *make_context(size_t *len, const char *ir_format) {
  upb_Arena *a = upb_Arena_New();
  kiln_plugin_v1_Context *c = kiln_plugin_v1_Context_new(a);
  kiln_plugin_v1_Context_set_kiln_version(c, sv("v0.4.0"));
  kiln_plugin_v1_Context_set_ir_format(c, sv(ir_format));
  kiln_plugin_v1_Context_set_ir(c, sv("{\"ir\":1}"));
  kiln_plugin_v1_Context_set_facts_format(c, sv("kiln.facts.v1"));
  kiln_plugin_v1_Context_set_facts(c, sv("{\"facts\":1}"));
  kiln_plugin_v1_File *f = kiln_plugin_v1_Context_add_files(c, a);
  kiln_plugin_v1_File_set_path(f, sv("e23.proto"));
  kiln_plugin_v1_File_set_edition(f, 1000);
  f = kiln_plugin_v1_Context_add_files(c, a);
  kiln_plugin_v1_File_set_path(f, sv("p2.proto"));
  kiln_plugin_v1_File_set_edition(f, 998);
  char *data = kiln_plugin_v1_Context_serialize(c, a, len);
  uint8_t *out = copy(data, *len);
  upb_Arena_Free(a);
  return out;
}

uint8_t *make_request(size_t *len, const char *ir_format) {
  upb_Arena *a = upb_Arena_New();
  google_protobuf_compiler_CodeGeneratorRequest *r = google_protobuf_compiler_CodeGeneratorRequest_new(a);
  google_protobuf_compiler_CodeGeneratorRequest_add_file_to_generate(r, sv("e23.proto"), a);
  google_protobuf_compiler_CodeGeneratorRequest_add_file_to_generate(r, sv("p2.proto"), a);
  google_protobuf_compiler_CodeGeneratorRequest_set_parameter(r, sv("greeting=hi, a ,a=2,b=x=y,,flag"));
  add_file(google_protobuf_compiler_CodeGeneratorRequest_add_proto_file(r, a), "p2.proto", NULL, 0, "p");
  add_file(google_protobuf_compiler_CodeGeneratorRequest_add_proto_file(r, a), "p2b.proto", "proto2", 0, "p");
  add_file(google_protobuf_compiler_CodeGeneratorRequest_add_proto_file(r, a), "p3.proto", "proto3", 0, "p");
  add_file(google_protobuf_compiler_CodeGeneratorRequest_add_proto_file(r, a), "e23.proto", "editions", 1000, "p");
  add_file(google_protobuf_compiler_CodeGeneratorRequest_add_proto_file(r, a), "e24.proto", "editions", 1001, "p");
  add_file(google_protobuf_compiler_CodeGeneratorRequest_add_source_file_descriptors(r, a), "e23.proto", "editions",
           1000, "source");
  google_protobuf_compiler_Version *v = google_protobuf_compiler_CodeGeneratorRequest_mutable_compiler_version(r, a);
  google_protobuf_compiler_Version_set_major(v, 6);
  google_protobuf_compiler_Version_set_minor(v, 31);
  google_protobuf_compiler_Version_set_patch(v, 1);
  google_protobuf_compiler_Version_set_suffix(v, sv("rc1"));
  size_t n;
  char *req = google_protobuf_compiler_CodeGeneratorRequest_serialize(r, a, &n);
  size_t clen = 0;
  uint8_t *ctx = ir_format ? make_context(&clen, ir_format) : NULL;
  /* The Attachment: field 536870911, length-delimited, holding the Context. */
  uint8_t head[16];
  size_t h = 0;
  if (ctx) {
    for (uint64_t tag = (uint64_t)536870911 << 3 | 2; tag; tag >>= 7) head[h++] = (uint8_t)((tag & 0x7f) | (tag > 0x7f ? 0x80 : 0));
    for (size_t l = clen;; l >>= 7) {
      head[h++] = (uint8_t)((l & 0x7f) | (l > 0x7f ? 0x80 : 0));
      if (l <= 0x7f) break;
    }
  }
  *len = n + h + clen;
  uint8_t *out = malloc(*len);
  memcpy(out, req, n);
  if (ctx) {
    memcpy(out + n, head, h);
    memcpy(out + n + h, ctx, clen);
  }
  free(ctx);
  upb_Arena_Free(a);
  return out;
}
