/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * The parameters and the go_package options, read as protoc-gen-go reads
 * them, and its refusals, in its words.
 */
#include <stdlib.h>
#include <string.h>

#include "gonames.h"
#include "internal.h"

#define DOC_URL "https://protobuf.dev/reference/go/go-generated#package"

typedef struct pair {
  const char *file, *value;
} pair;

typedef struct params {
  bool source_relative;
  pair *paths, *packages;
  size_t npaths, paths_cap, npackages, packages_cap;
} params;

/* get returns the value of the last pair for file, or NULL. */
static const char *get(const pair *pairs, size_t n, const char *file) {
  for (size_t i = n; i-- > 0;) {
    if (strcmp(pairs[i].file, file) == 0) return pairs[i].value;
  }
  return NULL;
}

static bool api_level(const char *v) {
  return strcmp(v, "API_OPEN") == 0 || strcmp(v, "API_HYBRID") == 0 || strcmp(v, "API_OPAQUE") == 0;
}

static bool parse(kiln_gonames *n, params *p, const char *parameter, const char **error) {
  for (const char *s = parameter;;) {
    size_t len = strcspn(s, ",");
    const char *param = gn_printf(n, "%.*s", (int)len, s), *eq = strchr(param, '=');
    const char *key = eq ? gn_printf(n, "%.*s", (int)(eq - param), param) : param, *value = eq ? eq + 1 : "";
    if (strcmp(key, "module") == 0) {
      n->module = value;
    } else if (strcmp(key, "paths") == 0) {
      if (strcmp(value, "import") && strcmp(value, "source_relative")) {
        *error = gn_printf(n, "unknown path type %s: want \"import\" or \"source_relative\"", gn_quote(n, value));
        return false;
      }
      p->source_relative = strcmp(value, "source_relative") == 0;
    } else if (strcmp(key, "annotate_code") == 0) {
      if (value[0] && strcmp(value, "true") && strcmp(value, "false")) {
        *error = gn_printf(n, "bad value for parameter %s: want \"true\" or \"false\"", gn_quote(n, key));
        return false;
      }
    } else if (strcmp(key, "default_api_level") == 0 || strncmp(key, "apilevelM", 9) == 0) {
      if (!api_level(value)) {
        *error = gn_printf(n,
                           "unknown API level %s for parameter %s: want "
                           "\"API_OPEN\", \"API_HYBRID\" or \"API_OPAQUE\"",
                           gn_quote(n, value), gn_quote(n, key));
        return false;
      }
    } else if (key[0] == 'M') {
      const char *semi = strchr(value, ';');
      const char *path = semi ? gn_printf(n, "%.*s", (int)(semi - value), value) : value;
      const char *package = semi ? semi + 1 : "";
      if (package[0] && gn_grow(n, (void **)&p->packages, &p->packages_cap, p->npackages, sizeof(pair))) {
        p->packages[p->npackages++] = (pair){key + 1, package};
      }
      if (path[0] && gn_grow(n, (void **)&p->paths, &p->paths_cap, p->npaths, sizeof(pair))) {
        p->paths[p->npaths++] = (pair){key + 1, path};
      }
    }
    if (!s[len]) break;
    s += len + 1;
  }
  if (n->module[0] && p->source_relative) {
    *error = "cannot use module= with paths=source_relative";
    return false;
  }
  return true;
}

/* base returns the last part of a slash-separated path. */
static const char *base(kiln_gonames *n, const char *path) {
  size_t len = strlen(path);
  while (len && path[len - 1] == '/') len--;
  size_t start = len;
  while (start && path[start - 1] != '/') start--;
  return gn_printf(n, "%.*s", (int)(len - start), path + start);
}

static bool resolve(kiln_gonames *n, params *p, fdp *f, const char **error) {
  const char *name = gn_view(n, google_protobuf_FileDescriptorProto_name(f));
  const google_protobuf_FileOptions *opts = google_protobuf_FileDescriptorProto_options(f);
  const char *gp = opts ? gn_view(n, google_protobuf_FileOptions_go_package(opts)) : "", *semi = strchr(gp, ';');
  const char *own = semi ? gn_printf(n, "%.*s", (int)(semi - gp), gp) : gp, *own_name = semi ? semi + 1 : "";
  const char *import_path = get(p->paths, p->npaths, name), *package = get(p->packages, p->npackages, name);
  if (!import_path) import_path = own;
  if (!package) package = own_name;
  if (!import_path[0]) {
    *error = gn_printf(n,
                       "unable to determine Go import path for %s\n\nPlease "
                       "specify either:\n\t\xe2\x80\xa2 a \"go_package\" "
                       "option in the .proto source file, or\n\t\xe2\x80\xa2 a "
                       "\"M\" argument on the command line.\n\n"
                       "See " DOC_URL " for more information.\n",
                       gn_quote(n, name));
    return false;
  }
  if (!strpbrk(import_path, "./")) {
    *error = gn_printf(n,
                       "invalid Go import path %s for %s\n\nThe import path "
                       "must contain at least one period ('.') or "
                       "forward slash ('/') character.\n\nSee " DOC_URL " for more information.\n",
                       gn_quote(n, import_path), gn_quote(n, name));
    return false;
  }
  if (!package[0]) {
    char *s = kiln_gonames_sanitized(base(n, own[0] ? own : import_path));
    package = s ? gn_printf(n, "%s", s) : (n->oom = true, "");
    free(s);
  }
  size_t len = strlen(name);
  size_t stem = len >= 6 && strcmp(name + len - 6, ".proto") == 0          ? len - 6
                : len >= 11 && strcmp(name + len - 11, ".protodevel") == 0 ? len - 11
                                                                           : len;
  const char *stem_s = gn_printf(n, "%.*s", (int)stem, name), *trimmed = import_path;
  size_t ip = strlen(import_path);
  while (ip && import_path[ip - 1] == '/') ip--;
  trimmed = gn_printf(n, "%.*s", (int)ip, import_path);
  char *file_var = kiln_gonames_sanitized(name);
  if (!file_var || !gn_grow(n, (void **)&n->files, &n->files_cap, n->nfiles, sizeof(gn_file))) {
    free(file_var);
    return !(n->oom = true);
  }
  n->files[n->nfiles++] = (gn_file){name, import_path, package,
                                    p->source_relative ? stem_s : gn_printf(n, "%s/%s", trimmed, base(n, stem_s)),
                                    gn_printf(n, "File_%s", file_var)};
  free(file_var);
  return true;
}

static int by_path(const void *a, const void *b) {
  return strcmp(((const gn_file *)a)->path, ((const gn_file *)b)->path);
}

bool gn_params(kiln_gonames *n, const google_protobuf_compiler_CodeGeneratorRequest *req, const char **error) {
  params p = {0};
  n->module = "";
  bool ok = parse(n, &p, gn_view(n, google_protobuf_compiler_CodeGeneratorRequest_parameter(req)), error);
  size_t nout = 0;
  fdp **needed = ok ? gn_needed(n, req, &nout) : NULL;
  for (size_t i = 0; ok && needed && i < nout; i++) ok = resolve(n, &p, needed[i], error);
  free(needed);
  free(p.paths);
  free(p.packages);
  if (!ok || n->oom) return false;
  if (n->nfiles) qsort(n->files, n->nfiles, sizeof *n->files, by_path);
  for (size_t i = 0; i < n->nfiles; i++) {
    for (size_t j = 0; j < i; j++) {
      if (strcmp(n->files[i].import_path, n->files[j].import_path) == 0) {
        if (strcmp(n->files[i].package, n->files[j].package) != 0) {
          *error = gn_printf(n, "Go package %s has inconsistent names %s (%s) and %s (%s)",
                             gn_quote(n, n->files[i].import_path), n->files[j].package, n->files[j].path,
                             n->files[i].package, n->files[i].path);
          return false;
        }
        break;
      }
    }
  }
  return true;
}

const gn_file *gn_find_file(const kiln_gonames *n, const char *path) {
  gn_file want = {.path = path};
  return n->nfiles ? bsearch(&want, n->files, n->nfiles, sizeof *n->files, by_path) : NULL;
}
