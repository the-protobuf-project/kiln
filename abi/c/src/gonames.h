/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * What the files of kiln_gonames_* share. Nothing here is part of the ABI.
 */
#ifndef KILN_ABI_GONAMES_H
#define KILN_ABI_GONAMES_H

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

#include "google/protobuf/compiler/plugin.upb.h"
#include "google/protobuf/descriptor.upb.h"
#include "kiln/abi.h"
#include "upb/mem/arena.h"

/* gn_entry is one name, by "KIND FULL_NAME": the Go name alone, the type or
 * variable made for it, and for an enum value the second constant of
 * GENERATE_BOTH, or NULL. */
typedef struct gn_entry {
  const char *key, *name, *ident, *import_path, *alias;
} gn_entry;

/* gn_file is what protoc-gen-go decides for one file. */
typedef struct gn_file {
  const char *path, *import_path, *package, *prefix, *descriptor;
} gn_file;

/* gn_mode is strip_enum_prefix as it holds for one enum value, by
 * "ENUM.VALUE". */
typedef struct gn_mode {
  const char *key;
  uint64_t mode;
} gn_mode;

/* The values of strip_enum_prefix. */
#define GN_KEEP 1
#define GN_GENERATE_BOTH 2

struct kiln_gonames {
  upb_Arena *arena;
  const char *module;
  gn_file *files;
  size_t nfiles, files_cap;
  gn_entry *entries;
  size_t nentries, entries_cap;
  gn_mode *modes;
  size_t nmodes, modes_cap;
  bool oom;
};

/* gn_printf formats into the arena, or sets oom and returns "". */
const char *gn_printf(kiln_gonames *n, const char *fmt, ...)
#if defined(__GNUC__) || defined(__clang__)
    __attribute__((format(printf, 2, 3)))
#endif
    ;
/* gn_grow makes room for one more element of size in *arr, or sets oom. */
bool gn_grow(kiln_gonames *n, void **arr, size_t *cap, size_t count, size_t size);
/* gn_pb_name is kiln_naming_go_pb_name into the arena. */
const char *gn_pb_name(kiln_gonames *n, const char *s);
/* gn_quote writes s as Go's %q does, into the arena. */
const char *gn_quote(kiln_gonames *n, const char *s);
/* gn_view copies a string view into the arena. */
const char *gn_view(kiln_gonames *n, upb_StringView v);
/* gn_join joins a scope and a name with a dot, when there is a scope. */
const char *gn_join(kiln_gonames *n, const char *scope, const char *name);

typedef const google_protobuf_FileDescriptorProto fdp;

/* gn_base is Go's path.Base, but "" for "" and a slash alone; gn_path_join
 * is path.Join of a directory and a name, cleaned (gonames_text.c). */
const char *gn_base(kiln_gonames *n, const char *path);
const char *gn_path_join(kiln_gonames *n, const char *dir, const char *name);
/* gn_is_letter and gn_is_digit are unicode.IsLetter and unicode.IsDigit of
 * Go (gonames_unicode.c, generated). */
bool gn_is_letter(uint32_t r);
bool gn_is_digit(uint32_t r);

/* gn_needed returns the files to generate and, before each, the files it
 * imports, *nout of them; with no file to generate, every file. Free it. */
fdp **gn_needed(kiln_gonames *n, const google_protobuf_compiler_CodeGeneratorRequest *req, size_t *nout);
/* gn_params reads the parameter and resolves the Go package of each file
 * needed. A refusal sets *error, in the arena, and returns false. */
bool gn_params(kiln_gonames *n, const google_protobuf_compiler_CodeGeneratorRequest *req, const char **error);
/* gn_find_file returns the file at path, or NULL. */
const gn_file *gn_find_file(const kiln_gonames *n, const char *path);
/* gn_strip reads strip_enum_prefix from the encoded request. */
void gn_strip(kiln_gonames *n, const uint8_t *raw, size_t len);
/* gn_mode_of returns strip_enum_prefix for "ENUM.VALUE", or GN_KEEP. */
uint64_t gn_mode_of(const kiln_gonames *n, const char *key);
/* gn_enum names an enum, below the package, and its values; parent is the
 * Go type of the message around it, or NULL. */
void gn_enum(kiln_gonames *n, const char *import_path, const char *package, const char *below, const char *parent,
             const google_protobuf_EnumDescriptorProto *e);
/* gn_walk names everything a file declares. */
void gn_walk(kiln_gonames *n, const google_protobuf_FileDescriptorProto *f, const char *import_path);

#endif
