/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Names everything a file declares, as protoc-gen-go does.
 */
#include <stdlib.h>
#include <string.h>

#include "gonames.h"
#include "internal.h"

typedef struct walk {
  kiln_gonames *n;
  const char *import_path;
} walk;

/* The names a message has before its fields are named. */
static const char *const methods[] = {
    "Reset", "String", "ProtoMessage", "Marshal", "Unmarshal", "ExtensionRangeArray", "ExtensionMap", "Descriptor"};

static void put(walk *w, const char *kind, const char *full, const char *name, const char *ident, const char *alias) {
  kiln_gonames *n = w->n;
  if (!gn_grow(n, (void **)&n->entries, &n->entries_cap, n->nentries, sizeof(gn_entry))) return;
  n->entries[n->nentries++] =
      (gn_entry){gn_printf(n, "%s %s", kind, full), name, ident ? ident : name, w->import_path, alias};
}

/* used is the set of names of a message's struct fields and getters: a name
 * and whether a getter has it. */
typedef struct used {
  const char **names;
  bool *getter;
  size_t count, cap;
} used;

static int find(const used *u, const char *name) {
  for (size_t i = 0; i < u->count; i++) {
    if (strcmp(u->names[i], name) == 0) return u->getter[i] ? 1 : 0;
  }
  return 0;
}

static void mark(walk *w, used *u, const char *name, bool getter) {
  for (size_t i = 0; i < u->count; i++) {
    if (strcmp(u->names[i], name) == 0) {
      u->getter[i] = getter;
      return;
    }
  }
  if (u->count == u->cap) {
    size_t cap = u->cap ? u->cap * 2 : 32;
    const char **names = realloc(u->names, cap * sizeof *names);
    if (names) u->names = names;
    bool *g = names ? realloc(u->getter, cap * sizeof *g) : NULL;
    if (!names || !g) {
      w->n->oom = true;
      return;
    }
    u->getter = g;
    u->cap = cap;
  }
  u->names[u->count] = name;
  u->getter[u->count++] = getter;
}

/* unique adds underscores to a name until it is free. A oneof counts as
 * having no getter, which is not so; protoc-gen-go keeps it so. */
static const char *unique(walk *w, used *u, const char *name, bool getter) {
  /* Each pass makes the name longer, or fails and stops on oom. */
  while (!w->n->oom && (find(u, name) || (getter && find(u, gn_printf(w->n, "Get%s", name)))))
    name = gn_printf(w->n, "%s_", name);
  mark(w, u, name, true);
  mark(w, u, gn_printf(w->n, "Get%s", name), getter);
  return name;
}

static void extension(walk *w, const char *scope, const char *parent, const google_protobuf_FieldDescriptorProto *x) {
  kiln_gonames *n = w->n;
  const char *xname = gn_view(n, google_protobuf_FieldDescriptorProto_name(x)), *name = gn_pb_name(n, xname);
  const char *var = parent ? gn_printf(n, "E_%s_%s", parent, name) : gn_printf(n, "E_%s", name);
  put(w, "extension", gn_join(n, scope, xname), name, var, NULL);
}

static void message(walk *w, const char *package, const char *below, const google_protobuf_DescriptorProto *m) {
  kiln_gonames *n = w->n;
  const char *full = gn_join(n, package, below), *typ = gn_pb_name(n, below);
  put(w, "message", full, typ, NULL, NULL);
  size_t nnested, nenums, nfields, noneofs, nexts;
  const google_protobuf_DescriptorProto *const *nested = google_protobuf_DescriptorProto_nested_type(m, &nnested);
  const google_protobuf_EnumDescriptorProto *const *enums = google_protobuf_DescriptorProto_enum_type(m, &nenums);
  const google_protobuf_FieldDescriptorProto *const *fields = google_protobuf_DescriptorProto_field(m, &nfields);
  const google_protobuf_OneofDescriptorProto *const *oneofs = google_protobuf_DescriptorProto_oneof_decl(m, &noneofs);
  const google_protobuf_FieldDescriptorProto *const *exts = google_protobuf_DescriptorProto_extension(m, &nexts);
  used u = {0}, taken = {0};
  for (size_t i = 0; i < nnested; i++) {
    const char *c = gn_view(n, google_protobuf_DescriptorProto_name(nested[i]));
    mark(w, &taken, gn_pb_name(n, gn_printf(n, "%s.%s", below, c)), true);
  }
  for (size_t i = 0; i < nenums; i++) {
    const char *c = gn_view(n, google_protobuf_EnumDescriptorProto_name(enums[i]));
    mark(w, &taken, gn_pb_name(n, gn_printf(n, "%s.%s", below, c)), true);
  }
  for (size_t i = 0; i < sizeof methods / sizeof methods[0]; i++) mark(w, &u, methods[i], true);
  bool *seen = noneofs ? calloc(noneofs, sizeof *seen) : NULL;
  if (noneofs && !seen) n->oom = true;
  for (size_t i = 0; i < nfields && !n->oom; i++) {
    const char *fname = gn_view(n, google_protobuf_FieldDescriptorProto_name(fields[i]));
    const char *name = unique(w, &u, gn_pb_name(n, fname), true), *wrapper = gn_printf(n, "%s_%s", typ, name);
    int32_t o = google_protobuf_FieldDescriptorProto_has_oneof_index(fields[i])
                    ? google_protobuf_FieldDescriptorProto_oneof_index(fields[i])
                    : -1;
    if (o >= 0 && (size_t)o < noneofs) {
      if (!seen[o]) {
        seen[o] = true;
        const char *oname = gn_view(n, google_protobuf_OneofDescriptorProto_name(oneofs[o]));
        const char *goname = unique(w, &u, gn_pb_name(n, oname), false);
        put(w, "oneof", gn_printf(n, "%s.%s", full, oname), goname, gn_printf(n, "is%s_%s", typ, goname), NULL);
      }
      while (!n->oom && find(&taken, wrapper)) wrapper = gn_printf(n, "%s_", wrapper);
    }
    put(w, "field", gn_printf(n, "%s.%s", full, fname), name, wrapper, NULL);
  }
  free(seen);
  free(u.names);
  free(u.getter);
  free(taken.names);
  free(taken.getter);
  for (size_t i = 0; i < nnested; i++) {
    const char *c = gn_view(n, google_protobuf_DescriptorProto_name(nested[i]));
    message(w, package, gn_printf(n, "%s.%s", below, c), nested[i]);
  }
  for (size_t i = 0; i < nenums; i++) {
    const char *c = gn_view(n, google_protobuf_EnumDescriptorProto_name(enums[i]));
    gn_enum(n, w->import_path, package, gn_printf(n, "%s.%s", below, c), typ, enums[i]);
  }
  for (size_t i = 0; i < nexts; i++) extension(w, full, typ, exts[i]);
}

void gn_walk(kiln_gonames *n, const google_protobuf_FileDescriptorProto *f, const char *import_path) {
  walk w = {n, import_path};
  const char *package = gn_view(n, google_protobuf_FileDescriptorProto_package(f));
  size_t count;
  const google_protobuf_DescriptorProto *const *messages = google_protobuf_FileDescriptorProto_message_type(f, &count);
  for (size_t i = 0; i < count; i++) {
    message(&w, package, gn_view(n, google_protobuf_DescriptorProto_name(messages[i])), messages[i]);
  }
  const google_protobuf_EnumDescriptorProto *const *enums = google_protobuf_FileDescriptorProto_enum_type(f, &count);
  for (size_t i = 0; i < count; i++) {
    gn_enum(n, import_path, package, gn_view(n, google_protobuf_EnumDescriptorProto_name(enums[i])), NULL, enums[i]);
  }
  const google_protobuf_FieldDescriptorProto *const *exts = google_protobuf_FileDescriptorProto_extension(f, &count);
  for (size_t i = 0; i < count; i++) extension(&w, package, NULL, exts[i]);
  const google_protobuf_ServiceDescriptorProto *const *services =
      google_protobuf_FileDescriptorProto_service(f, &count);
  for (size_t i = 0; i < count; i++) {
    const char *sname = gn_view(n, google_protobuf_ServiceDescriptorProto_name(services[i]));
    const char *full = gn_join(n, package, sname);
    put(&w, "service", full, gn_pb_name(n, sname), NULL, NULL);
    size_t nm;
    const google_protobuf_MethodDescriptorProto *const *ms =
        google_protobuf_ServiceDescriptorProto_method(services[i], &nm);
    for (size_t j = 0; j < nm; j++) {
      const char *mname = gn_view(n, google_protobuf_MethodDescriptorProto_name(ms[j]));
      put(&w, "method", gn_printf(n, "%s.%s", full, mname), gn_pb_name(n, mname), NULL, NULL);
    }
  }
}
