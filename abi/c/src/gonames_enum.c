/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * The Go names of an enum and of its values, by strip_enum_prefix.
 */
#include <string.h>

#include "gonames.h"
#include "internal.h"

static void put(kiln_gonames *n, const char *import_path, const char *key, const char *name, const char *alias) {
  if (!gn_grow(n, (void **)&n->entries, &n->entries_cap, n->nentries, sizeof(gn_entry))) return;
  n->entries[n->nentries++] = (gn_entry){key, name, name, import_path, alias};
}

/* trim_enum_prefix takes the name of an enum, in small letters without
 * underscores, off the start of the name of one of its values. */
static const char *trim_enum_prefix(const char *whole, const char *prefix) {
  const char *s = whole;
  while (*s && *prefix) {
    char c = *s >= 'A' && *s <= 'Z' ? (char)(*s - 'A' + 'a') : *s;
    if (*s == '_') {
      s++;
    } else if (c != *prefix) {
      return whole;
    } else {
      s++;
      prefix++;
    }
  }
  while (*s == '_') s++;
  return *prefix || !*s ? whole : s;
}

void gn_enum(kiln_gonames *n, const char *import_path, const char *package, const char *below, const char *parent,
             const google_protobuf_EnumDescriptorProto *e) {
  const char *full = gn_join(n, package, below), *typ = gn_pb_name(n, below);
  put(n, import_path, gn_printf(n, "enum %s", full), typ, NULL);
  const char *before = parent ? parent : typ, *ename = gn_view(n, google_protobuf_EnumDescriptorProto_name(e));
  char *prefix = upb_Arena_Malloc(n->arena, strlen(ename) + 1);
  if (!prefix) {
    n->oom = true;
    return;
  }
  size_t k = 0;
  for (const char *c = ename; *c; c++) {
    if (*c != '_') prefix[k++] = *c >= 'A' && *c <= 'Z' ? (char)(*c - 'A' + 'a') : *c;
  }
  prefix[k] = 0;
  size_t count;
  const google_protobuf_EnumValueDescriptorProto *const *values = google_protobuf_EnumDescriptorProto_value(e, &count);
  for (size_t i = 0; i < count; i++) {
    const char *v = gn_view(n, google_protobuf_EnumValueDescriptorProto_name(values[i]));
    const char *key = gn_printf(n, "%s.%s", full, v), *lng = gn_printf(n, "%s_%s", before, v);
    const char *shrt = gn_printf(n, "%s_%s", before, trim_enum_prefix(v, prefix));
    uint64_t mode = gn_mode_of(n, key);
    put(n, import_path, gn_printf(n, "value %s", key), mode == GN_KEEP ? lng : shrt,
        mode == GN_GENERATE_BOTH ? lng : NULL);
  }
}
