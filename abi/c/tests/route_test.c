/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Path templates give the answers of abi/go/httprule: the cases of
 * abi/testdata/httprule.json, which the Go and Rust tests read too.
 */
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include "../examples/json/json.h"
#include "check.h"
#include "kiln/abi.h"

static kiln_route *get(const char *s) {
  kiln_route *r = NULL;
  CHECK(kiln_route_parse(s, &r, NULL, NULL) == KILN_OK);
  if (r) {
    kiln_route_set_method(r, "GET");
    kiln_route_set_source(r, s);
  }
  return r;
}

static int eq(const json_value *v, const char *s) {
  return s ? v && v->type == JSON_STRING && strcmp(v->string, s) == 0 : !v || v->type == JSON_NULL;
}

static void parse_cases(const json_value *doc) {
  const json_value *list = json_get(doc, "parse");
  CHECK(list && list->count > 0);
  for (size_t i = 0; list && i < list->count; i++) {
    const json_value *c = &list->items[i];
    const char *s = json_str(c, "template");
    const json_value *want_pos = json_get(c, "error_pos");
    kiln_route *r;
    size_t pos;
    char *msg;
    kiln_status st = kiln_route_parse(s, &r, &pos, &msg);
    if (want_pos) {
      if (st != KILN_ERR_PARSE || pos != (size_t)atoi(want_pos->raw) || !msg) check_fail(__FILE__, __LINE__, s);
      kiln_free(msg);
      continue;
    }
    if (st != KILN_OK) {
      check_fail(__FILE__, __LINE__, s);
      continue;
    }
    char *str = kiln_route_string(r);
    CHECK_STR(str, json_str(c, "string"));
    kiln_free(str);
    CHECK_STR(kiln_route_verb(r), json_str(c, "verb"));
    const json_value *segs = json_get(c, "segments");
    CHECK(segs && segs->count == kiln_route_segment_count(r));
    for (size_t j = 0; segs && j < segs->count && j < kiln_route_segment_count(r); j++) {
      const char *lit;
      kiln_route_segment k = kiln_route_segment_at(r, j, &lit);
      CHECK_STR(k == KILN_ROUTE_LITERAL ? lit : k == KILN_ROUTE_SINGLE ? "*" : "**", segs->items[j].string);
    }
    const json_value *caps = json_get(c, "captures");
    CHECK(kiln_route_capture_count(r) == (caps ? caps->count : 0));
    for (size_t j = 0; caps && j < caps->count && j < kiln_route_capture_count(r); j++) {
      size_t start;
      ptrdiff_t end;
      CHECK_STR(kiln_route_capture(r, j, &start, &end), json_str(&caps->items[j], "field"));
      if (start != (size_t)atoi(json_get(&caps->items[j], "start")->raw) ||
          end != (ptrdiff_t)atoi(json_get(&caps->items[j], "end")->raw)) {
        check_fail(__FILE__, __LINE__, s);
      }
    }
    kiln_route_free(r);
  }
}

static void decode_cases(const json_value *doc) {
  const json_value *list = json_get(doc, "decode");
  CHECK(list && list->count > 0);
  for (size_t i = 0; list && i < list->count; i++) {
    const json_value *c = &list->items[i];
    char *out;
    kiln_status st = kiln_decode_segment(c->items[0].string, &out);
    if (!eq(&c->items[1], st == KILN_OK ? out : NULL)) check_fail(__FILE__, __LINE__, c->items[0].string);
    kiln_free(out);
  }
}

/* split cuts path, without its leading slash, at every slash, in place. */
static size_t split(char *path, const char **segs, size_t cap) {
  size_t n = 0;
  char *p = path[0] == '/' ? path + 1 : path;
  for (;;) {
    if (n < cap) segs[n++] = p;
    char *slash = strchr(p, '/');
    if (!slash) return n;
    *slash = 0;
    p = slash + 1;
  }
}

static void match_cases(const json_value *doc) {
  const json_value *list = json_get(doc, "match");
  CHECK(list && list->count > 0);
  for (size_t i = 0; list && i < list->count; i++) {
    const json_value *c = &list->items[i];
    kiln_route *r = get(json_str(c, "template"));
    char path[256];
    snprintf(path, sizeof path, "%s", json_str(c, "path"));
    const char *segs[32];
    size_t n = split(path, segs, 32);
    for (int decode = 0; r && decode < 2; decode++) {
      char *values[8] = {0};
      size_t bad = 99;
      kiln_status st = kiln_route_match(r, segs, n, json_str(c, "verb"), decode, values, &bad);
      const json_value *want = json_get(c, decode ? "decoded" : "raw");
      if (st == KILN_ERR_PARSE) {
        CHECK(decode && eq(json_get(c, "bad_field"), kiln_route_capture(r, bad, NULL, NULL)));
      } else if (st == KILN_ERR_NO_MATCH) {
        CHECK(!want || want->type == JSON_NULL);
      } else {
        CHECK(st == KILN_OK && want && want->type == JSON_OBJECT);
        for (size_t k = 0; st == KILN_OK && k < kiln_route_capture_count(r); k++) {
          if (!eq(json_get(want, kiln_route_capture(r, k, NULL, NULL)), values[k])) {
            check_fail(__FILE__, __LINE__, json_str(c, "path"));
          }
          kiln_free(values[k]);
        }
      }
    }
    kiln_route_free(r);
  }
}

static void pair_cases(const json_value *doc) {
  const json_value *list = json_get(doc, "pairs");
  CHECK(list && list->count > 0);
  for (size_t i = 0; list && i < list->count; i++) {
    const json_value *c = &list->items[i];
    kiln_route *ab[2] = {get(json_str(c, "a")), get(json_str(c, "b"))};
    CHECK(kiln_route_overlaps(ab[0], ab[1]) == json_get(c, "overlaps")->boolean);
    CHECK(kiln_route_compare(ab[0], ab[1]) == atoi(json_get(c, "compare")->raw));
    kiln_route_pair *pairs;
    size_t count;
    CHECK(kiln_routes_conflicts(ab, 2, &pairs, &count) == KILN_OK);
    if (count == 1) CHECK_STR(pairs[0].example, json_str(c, "example"));
    kiln_route_pairs_free(pairs, count);
    kiln_route_free(ab[0]);
    kiln_route_free(ab[1]);
  }
}

static void check_pairs(kiln_route **routes, const kiln_route_pair *pairs, size_t count, const json_value *want) {
  CHECK(want && want->count == count);
  for (size_t i = 0; want && i < count && i < want->count; i++) {
    CHECK_STR(kiln_route_source(routes[pairs[i].first]), want->items[i].items[0].string);
    CHECK_STR(kiln_route_source(routes[pairs[i].second]), want->items[i].items[1].string);
    CHECK_STR(pairs[i].example, want->items[i].items[2].string);
  }
}

static void table_cases(const json_value *doc) {
  const json_value *list = json_get(doc, "tables");
  CHECK(list && list->count > 0);
  for (size_t i = 0; list && i < list->count; i++) {
    const json_value *c = &list->items[i], *names = json_get(c, "routes");
    kiln_route *routes[16];
    size_t n = names->count < 16 ? names->count : 16;
    for (size_t j = 0; j < n; j++) routes[j] = get(names->items[j].string);
    kiln_route_pair *pairs;
    size_t count;
    CHECK(kiln_routes_conflicts(routes, n, &pairs, &count) == KILN_OK);
    check_pairs(routes, pairs, count, json_get(c, "conflicts"));
    kiln_route_pairs_free(pairs, count);
    CHECK(kiln_routes_shadowed(routes, n, &pairs, &count) == KILN_OK);
    check_pairs(routes, pairs, count, json_get(c, "shadowed"));
    kiln_route_pairs_free(pairs, count);
    kiln_routes_sort(routes, n);
    const json_value *sorted = json_get(c, "sorted");
    for (size_t j = 0; j < n; j++) {
      CHECK_STR(kiln_route_source(routes[j]), sorted->items[j].string);
      kiln_route_free(routes[j]);
    }
  }
}

void test_route(void) {
  size_t len;
  char *text = read_testdata("httprule.json", &len);
  json_value *doc = text ? json_parse(text, len) : NULL;
  CHECK(text && doc);
  if (doc) {
    parse_cases(doc);
    decode_cases(doc);
    match_cases(doc);
    pair_cases(doc);
    table_cases(doc);
  }
  CHECK(kiln_route_parse(NULL, NULL, NULL, NULL) == KILN_ERR_INVALID_ARGUMENT);
  json_free(doc);
  free(text);
}
