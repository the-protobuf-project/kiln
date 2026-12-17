/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Finding kiln, and running a kiln that cannot read stdin: write the
 * request's files as a descriptor set, run
 * "kiln --emit=plugin-context=OUT IN.binpb", and read OUT. pipe.c runs a
 * newer kiln. The messages are those of abi/go/plugin.
 */
/* POSIX: posix_spawn, mkdtemp, setenv, popen. */
#if defined(__APPLE__)
#define _DARWIN_C_SOURCE
#elif !defined(_WIN32)
#define _XOPEN_SOURCE 700
#endif
#include "internal.h"

#ifndef _WIN32

#include <errno.h>
#include <fcntl.h>
#include <spawn.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <sys/wait.h>
#include <unistd.h>

extern char **environ;

#define NO_KILN                                                                                       \
  "this plugin reads the API graph and facts from kiln, which is not installed: install it (\"brew " \
  "install --cask the-protobuf-project/tap/kiln\", or see https://github.com/the-protobuf-project/kiln), or set KILN to its path"

/* runnable reports whether path is a file that may be run. */
static bool runnable(const char *path) {
  struct stat st;
  return stat(path, &st) == 0 && S_ISREG(st.st_mode) && access(path, X_OK) == 0;
}

/* look_path finds name as the shell would: as a path when it has a slash,
 * or else in the directories of PATH. The caller frees the result. */
static char *look_path(const char *name) {
  if (strchr(name, '/')) return runnable(name) ? kiln_dup(name) : NULL;
  const char *path = getenv("PATH");
  while (path && *path) {
    const char *end = strchr(path, ':');
    size_t n = end ? (size_t)(end - path) : strlen(path);
    kiln_buf b = {0};
    kiln_buf_add(&b, n ? path : ".", n ? n : 1);
    kiln_buf_addc(&b, '/');
    kiln_buf_adds(&b, name);
    char *full = kiln_buf_finish(&b);
    if (full && runnable(full)) return full;
    free(full);
    path = end ? end + 1 : NULL;
  }
  return NULL;
}

kiln_status kiln_find_kiln(kiln_plugin *p, char **out) {
  const char *env = getenv("KILN");
  if (env && *env) {
    *out = look_path(env);
    if (!*out) return kiln_set_error(p, KILN_ERR_NO_KILN, "KILN is %s, which is no program to run", env);
    return KILN_OK;
  }
  *out = look_path("kiln");
  return *out ? KILN_OK : kiln_set_error(p, KILN_ERR_NO_KILN, "%s", NO_KILN);
}

static char *join(const char *dir, const char *name) {
  kiln_buf b = {0};
  kiln_buf_adds(&b, dir);
  kiln_buf_addc(&b, '/');
  kiln_buf_adds(&b, name);
  return kiln_buf_finish(&b);
}

static bool write_file(const char *path, const uint8_t *data, size_t len) {
  FILE *f = fopen(path, "wb");
  if (!f) return false;
  bool ok = fwrite(data, 1, len, f) == len;
  return fclose(f) == 0 && ok;
}

static kiln_status read_file(const char *path, uint8_t **out, size_t *len) {
  int fd = open(path, O_RDONLY);
  if (fd < 0) return KILN_ERR_IO;
  kiln_status s = kiln_read_fd(fd, out, len);
  close(fd);
  return s;
}

/* spawn runs argv with stdout and stderr to said, and returns its wait
 * status, or -1. */
static int spawn(char *const argv[], const char *said) {
  posix_spawn_file_actions_t fa;
  if (posix_spawn_file_actions_init(&fa) != 0) return -1;
  posix_spawn_file_actions_addopen(&fa, 0, "/dev/null", O_RDONLY, 0);
  posix_spawn_file_actions_addopen(&fa, 1, said, O_WRONLY | O_CREAT | O_TRUNC, 0600);
  posix_spawn_file_actions_adddup2(&fa, 1, 2);
  pid_t pid;
  int rc = posix_spawn(&pid, argv[0], &fa, NULL, argv, environ);
  posix_spawn_file_actions_destroy(&fa);
  if (rc != 0) return -1;
  int status;
  while (waitpid(pid, &status, 0) < 0) {
    if (errno != EINTR) return -1;
  }
  return status;
}

kiln_status kiln_failed(kiln_plugin *p, const char *kiln, int status, const char *said, size_t len) {
  while (len && (said[len - 1] == '\n' || said[len - 1] == ' ')) len--;
  char why[64];
  if (status < 0) snprintf(why, sizeof why, "it did not start");
  else if (WIFEXITED(status)) snprintf(why, sizeof why, "exit status %d", WEXITSTATUS(status));
  else snprintf(why, sizeof why, "signal: %d", WIFSIGNALED(status) ? WTERMSIG(status) : 0);
  return kiln_set_error(p, KILN_ERR_KILN_FAILED, "%s could not compile the request's files (%s):\n%.*s", kiln, why, (int)len,
                        said ? said : "");
}

/* run writes the set and runs kiln in dir. */
static kiln_status run(kiln_plugin *p, const char *kiln, const char *dir, const uint8_t *set, size_t set_len, uint8_t **out,
                       size_t *out_len) {
  char *in = join(dir, "request.binpb"), *ctx = join(dir, "context.binpb"), *said = join(dir, "said.txt");
  kiln_buf fb = {0};
  kiln_buf_adds(&fb, "--emit=plugin-context=");
  kiln_buf_adds(&fb, ctx ? ctx : "");
  char *flag = kiln_buf_finish(&fb);
  kiln_status s = KILN_OK;
  if (!in || !ctx || !said || !flag) {
    s = kiln_set_error(p, KILN_ERR_NO_MEMORY, "out of memory");
  } else if (!write_file(in, set, set_len)) {
    s = kiln_set_error(p, KILN_ERR_IO, "writing %s: %s", in, strerror(errno));
  } else {
    char *argv[] = {(char *)kiln, flag, in, NULL};
    int status = spawn(argv, said);
    if (status != 0) {
      uint8_t *text = NULL;
      size_t text_len = 0;
      read_file(said, &text, &text_len);
      s = kiln_failed(p, kiln, status, (const char *)text, text_len);
      free(text);
    } else if (read_file(ctx, out, out_len) != KILN_OK) {
      s = kiln_set_error(p, KILN_ERR_KILN_FAILED, "%s wrote no Context; it may be too old for this plugin", kiln);
    }
  }
  if (in) unlink(in);
  if (ctx) unlink(ctx);
  if (said) unlink(said);
  free(in), free(ctx), free(said), free(flag);
  return s;
}

kiln_status kiln_run_files(kiln_plugin *p, const char *kiln, const uint8_t *set, size_t set_len, uint8_t **out,
                           size_t *out_len) {
  kiln_status s;
  const char *tmp = getenv("TMPDIR");
  char *dir = join(tmp && *tmp ? tmp : "/tmp", "kiln-plugin-XXXXXX");
  if (!dir || !mkdtemp(dir)) {
    s = kiln_set_error(p, KILN_ERR_IO, "making a temporary directory: %s", strerror(errno));
  } else {
    s = run(p, kiln, dir, set, set_len, out, out_len);
    rmdir(dir);
  }
  free(dir);
  return s;
}

#else
typedef int kiln_spawn_empty; /* ISO C wants something in a file. */
#endif
