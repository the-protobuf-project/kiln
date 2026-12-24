/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Which routes overlap, conflict, shadow one another, and their order: the
 * pairs and tables of abi/testdata/httprule.json, as abi/go/httprule gives
 * them, which the Go and Rust tests read too.
 */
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

/* pair_cases: for each pair, a then b, how many conflicts and shadowings
 * there are, with the example of each, besides overlaps and compare. */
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
    CHECK(count == (size_t)atoi(json_get(c, "conflicts")->raw));
    for (size_t k = 0; k < count; k++) CHECK_STR(pairs[k].example, json_str(c, "example"));
    kiln_route_pairs_free(pairs, count);
    CHECK(kiln_routes_shadowed(ab, 2, &pairs, &count) == KILN_OK);
    CHECK(count == (size_t)atoi(json_get(c, "shadowed")->raw));
    for (size_t k = 0; k < count; k++) CHECK_STR(pairs[k].example, json_str(c, "example"));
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

void test_route_order(void) {
  size_t len;
  char *text = read_testdata("httprule.json", &len);
  json_value *doc = text ? json_parse(text, len) : NULL;
  CHECK(text && doc);
  if (doc) {
    pair_cases(doc);
    table_cases(doc);
  }
  json_free(doc);
  free(text);
}
