/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * A small JSON reader; see json.h.
 */
#include "json.h"

#include <stdlib.h>
#include <string.h>

typedef struct reader {
  const char *s, *end;
  int depth;
} reader;

static int value(reader *r, json_value *v);

static void space(reader *r) {
  while (r->s < r->end && (*r->s == ' ' || *r->s == '\t' || *r->s == '\n' || *r->s == '\r')) r->s++;
}

static int hex4(reader *r, unsigned *out) {
  if (r->end - r->s < 4) return 0;
  *out = 0;
  for (int i = 0; i < 4; i++) {
    char c = *r->s++;
    unsigned d = c >= '0' && c <= '9' ? (unsigned)(c - '0') : c >= 'a' && c <= 'f' ? (unsigned)(c - 'a' + 10)
               : c >= 'A' && c <= 'F' ? (unsigned)(c - 'A' + 10) : 16u;
    if (d > 15) return 0;
    *out = *out * 16 + d;
  }
  return 1;
}

static size_t utf8(char *out, unsigned c) {
  if (c < 0x80) return out[0] = (char)c, 1;
  if (c < 0x800) return out[0] = (char)(0xC0 | c >> 6), out[1] = (char)(0x80 | (c & 0x3F)), 2;
  if (c < 0x10000) {
    out[0] = (char)(0xE0 | c >> 12), out[1] = (char)(0x80 | ((c >> 6) & 0x3F)), out[2] = (char)(0x80 | (c & 0x3F));
    return 3;
  }
  out[0] = (char)(0xF0 | c >> 18), out[1] = (char)(0x80 | ((c >> 12) & 0x3F));
  out[2] = (char)(0x80 | ((c >> 6) & 0x3F)), out[3] = (char)(0x80 | (c & 0x3F));
  return 4;
}

/* string reads a string after its opening quote. The decoded text is never
 * longer than the escaped text. */
static int string(reader *r, char **out, size_t *len) {
  char *buf = malloc((size_t)(r->end - r->s) + 1);
  size_t n = 0;
  if (!buf) return 0;
  while (r->s < r->end && *r->s != '"') {
    char c = *r->s++;
    if ((unsigned char)c < 0x20) break;
    if (c != '\\') {
      buf[n++] = c;
      continue;
    }
    if (r->s >= r->end) break;
    c = *r->s++;
    const char *plain = strchr("\"\\/bfnrt", c);
    unsigned u;
    if (plain && c) {
      buf[n++] = "\"\\/\b\f\n\r\t"[plain - "\"\\/bfnrt"];
    } else if (c == 'u' && hex4(r, &u)) {
      unsigned lo;
      if (u >= 0xD800 && u < 0xDC00 && r->end - r->s >= 6 && r->s[0] == '\\' && r->s[1] == 'u') {
        r->s += 2;
        if (!hex4(r, &lo) || lo < 0xDC00 || lo > 0xDFFF) break;
        u = 0x10000 + ((u - 0xD800) << 10) + (lo - 0xDC00);
      } else if (u >= 0xD800 && u < 0xE000) {
        u = 0xFFFD;
      }
      n += utf8(buf + n, u);
    } else {
      break;
    }
  }
  if (r->s >= r->end || *r->s != '"') return free(buf), 0;
  r->s++;
  buf[n] = '\0';
  *out = buf;
  *len = n;
  return 1;
}

static int push(json_value *v, char *key) {
  json_value *items = realloc(v->items, (v->count + 1) * sizeof(*items));
  if (items) v->items = items;
  char **keys = v->type == JSON_OBJECT ? realloc(v->keys, (v->count + 1) * sizeof(*keys)) : NULL;
  if (keys) v->keys = keys;
  if (!items || (v->type == JSON_OBJECT && !keys)) return 0;
  memset(&v->items[v->count], 0, sizeof(*items));
  if (keys) keys[v->count] = key;
  v->count++;
  return 1;
}

static int members(reader *r, json_value *v, char close) {
  space(r);
  if (r->s < r->end && *r->s == close) return r->s++, 1;
  for (;;) {
    char *key = NULL;
    size_t klen;
    space(r);
    if (close == '}') {
      if (r->s >= r->end || *r->s++ != '"' || !string(r, &key, &klen)) return 0;
      space(r);
      if (r->s >= r->end || *r->s++ != ':') return free(key), 0;
    }
    if (!push(v, key)) return free(key), 0;
    if (!value(r, &v->items[v->count - 1])) return 0;
    space(r);
    if (r->s < r->end && *r->s == ',') {
      r->s++;
      continue;
    }
    return r->s < r->end && *r->s++ == close;
  }
}

static int word(reader *r, const char *w) {
  size_t n = strlen(w);
  if ((size_t)(r->end - r->s) < n || memcmp(r->s, w, n) != 0) return 0;
  r->s += n;
  return 1;
}

static int value(reader *r, json_value *v) {
  space(r);
  if (r->s >= r->end || ++r->depth > 200) return 0;
  v->raw = r->s;
  int ok;
  char c = *r->s;
  if (c == '{' || c == '[') {
    r->s++;
    v->type = c == '{' ? JSON_OBJECT : JSON_ARRAY;
    ok = members(r, v, c == '{' ? '}' : ']');
  } else if (c == '"') {
    r->s++;
    v->type = JSON_STRING;
    ok = string(r, &v->string, &v->string_len);
  } else if (c == 't' || c == 'f') {
    v->type = JSON_BOOL;
    v->boolean = c == 't';
    ok = word(r, c == 't' ? "true" : "false");
  } else if (c == 'n') {
    ok = word(r, "null");
  } else {
    v->type = JSON_NUMBER;
    const char *start = r->s;
    while (r->s < r->end && strchr("+-.0123456789eE", *r->s) && *r->s) r->s++;
    ok = r->s > start;
  }
  r->depth--;
  v->raw_len = (size_t)(r->s - v->raw);
  return ok;
}

static void clear(json_value *v) {
  for (size_t i = 0; i < v->count; i++) {
    clear(&v->items[i]);
    if (v->keys) free(v->keys[i]);
  }
  free(v->items);
  free(v->keys);
  free(v->string);
}

json_value *json_parse(const char *text, size_t len) {
  reader r = {text, text + len, 0};
  json_value *v = calloc(1, sizeof(*v));
  if (!v) return NULL;
  int ok = value(&r, v);
  space(&r);
  if (!ok || r.s != r.end) {
    json_free(v);
    return NULL;
  }
  return v;
}

void json_free(json_value *v) {
  if (!v) return;
  clear(v);
  free(v);
}

const json_value *json_get(const json_value *v, const char *key) {
  for (size_t i = 0; v && v->type == JSON_OBJECT && i < v->count; i++) {
    if (v->keys[i] && strcmp(v->keys[i], key) == 0) return &v->items[i];
  }
  return NULL;
}

const char *json_str(const json_value *v, const char *key) {
  const json_value *s = json_get(v, key);
  return s && s->type == JSON_STRING ? s->string : "";
}
