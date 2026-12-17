/* Copyright 2026 Srikanth K.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Running kiln under protoc and buf: "kiln --emit=plugin-context -" with the
 * request's files as a descriptor set on stdin, and the Context on stdout,
 * kept in the cache (cache.c). A kiln that cannot read stdin is run on files
 * (spawn.c). The messages are those of abi/go/plugin.
 */
/* POSIX: posix_spawn, sigaction. */
#if defined(__APPLE__)
#define _DARWIN_C_SOURCE
#elif !defined(_WIN32)
#define _XOPEN_SOURCE 700
#endif
#include "internal.h"

#ifdef _WIN32

kiln_status kiln_run_kiln(kiln_plugin *p, uint8_t **out, size_t *out_len) {
  (void)out;
  (void)out_len;
  return kiln_set_error(p, KILN_ERR_UNSUPPORTED,
                        "the C library cannot run kiln on Windows yet: run the plugin under kiln, which sends the graph");
}

#else

#include <errno.h>
#include <fcntl.h>
#include <poll.h>
#include <signal.h>
#include <spawn.h>
#include <stdlib.h>
#include <string.h>
#include <sys/wait.h>
#include <unistd.h>

extern char **environ;

/* spawn starts kiln with the pipes as its stdin, stdout and stderr, and
 * SIGPIPE as by default. */
static int spawn(const char *kiln, int in[2], int out[2], int err[2], pid_t *pid) {
  posix_spawn_file_actions_t fa;
  posix_spawnattr_t at;
  if (posix_spawn_file_actions_init(&fa) != 0) return -1;
  if (posix_spawnattr_init(&at) != 0) return posix_spawn_file_actions_destroy(&fa), -1;
  sigset_t def;
  sigemptyset(&def);
  sigaddset(&def, SIGPIPE);
  posix_spawnattr_setsigdefault(&at, &def);
  posix_spawnattr_setflags(&at, POSIX_SPAWN_SETSIGDEF);
  posix_spawn_file_actions_adddup2(&fa, in[0], 0);
  posix_spawn_file_actions_adddup2(&fa, out[1], 1);
  posix_spawn_file_actions_adddup2(&fa, err[1], 2);
  int fds[] = {in[0], in[1], out[0], out[1], err[0], err[1]};
  for (size_t i = 0; i < 6; i++) posix_spawn_file_actions_addclose(&fa, fds[i]);
  char *argv[] = {(char *)kiln, "--emit=plugin-context", "-", NULL};
  int rc = posix_spawn(pid, kiln, &fa, &at, argv, environ);
  posix_spawn_file_actions_destroy(&fa);
  posix_spawnattr_destroy(&at);
  return rc == 0 ? 0 : -1;
}

/* pump writes set to fd in and reads fds out and err until all are closed.
 * kiln may stop reading early, so a write that fails ends the writing. */
static void pump(int in, const uint8_t *set, size_t len, int out, kiln_buf *o, int err, kiln_buf *e) {
  size_t sent = 0;
  fcntl(in, F_SETFL, fcntl(in, F_GETFL) | O_NONBLOCK);
  if (len == 0) close(in), in = -1;
  while (in >= 0 || out >= 0 || err >= 0) {
    struct pollfd fds[3] = {{in, POLLOUT, 0}, {out, POLLIN, 0}, {err, POLLIN, 0}};
    if (poll(fds, 3, -1) < 0) {
      if (errno == EINTR) continue;
      break;
    }
    if (in >= 0 && fds[0].revents) {
      ssize_t n = write(in, set + sent, len - sent < 65536 ? len - sent : 65536);
      if (n > 0) sent += (size_t)n;
      if ((n < 0 && errno != EAGAIN && errno != EINTR) || sent == len) close(in), in = -1;
    }
    int *fd[] = {&out, &err};
    kiln_buf *to[] = {o, e};
    for (int i = 0; i < 2; i++) {
      if (*fd[i] < 0 || !fds[i + 1].revents) continue;
      char buf[65536];
      ssize_t n = read(*fd[i], buf, sizeof buf);
      if (n > 0) kiln_buf_add(to[i], buf, (size_t)n);
      else if (n == 0 || (errno != EAGAIN && errno != EINTR)) close(*fd[i]), *fd[i] = -1;
    }
  }
  if (in >= 0) close(in);
  if (out >= 0) close(out);
  if (err >= 0) close(err);
}

/* run_piped runs kiln on set and returns its wait status, or -1 when it did
 * not start, with what it wrote to stdout and stderr. */
static int run_piped(const char *kiln, const uint8_t *set, size_t len, kiln_buf *o, kiln_buf *e) {
  int in[2] = {-1, -1}, out[2] = {-1, -1}, err[2] = {-1, -1};
  pid_t pid;
  int started = pipe(in) == 0 && pipe(out) == 0 && pipe(err) == 0 ? spawn(kiln, in, out, err, &pid) : -1;
  int child[] = {in[0], out[1], err[1]}, ours[] = {in[1], out[0], err[0]};
  for (int i = 0; i < 3; i++) {
    if (child[i] >= 0) close(child[i]);
    if (started != 0 && ours[i] >= 0) close(ours[i]);
  }
  if (started != 0) return -1;
  /* A write to a pipe that kiln closed must fail, not stop the plugin. */
  struct sigaction ignore = {0}, old;
  ignore.sa_handler = SIG_IGN;
  sigaction(SIGPIPE, &ignore, &old);
  pump(in[1], set, len, out[0], o, err[0], e);
  sigaction(SIGPIPE, &old, NULL);
  int status;
  while (waitpid(pid, &status, 0) < 0) {
    if (errno != EINTR) return -1;
  }
  return status;
}

/* old_kiln reports whether kiln failed because it took "-" for a proto
 * that is not there, as kiln did before it read stdin. */
static bool old_kiln(size_t out_len, const char *said) {
  return out_len == 0 && said && strstr(said, "error[proto::input]") && strstr(said, "--> -\n");
}

/* ask runs kiln for the Context of set. */
static kiln_status ask(kiln_plugin *p, const char *kiln, const uint8_t *set, size_t len, uint8_t **out, size_t *out_len) {
  kiln_buf o = {0}, e = {0};
  int status = run_piped(kiln, set, len, &o, &e);
  size_t got = o.len, said_len = e.len;
  char *ctx = kiln_buf_finish(&o), *said = kiln_buf_finish(&e);
  kiln_status s = KILN_OK;
  if (!ctx && got) {
    s = kiln_set_error(p, KILN_ERR_NO_MEMORY, "out of memory");
  } else if (status != 0 && old_kiln(got, said)) {
    s = kiln_run_files(p, kiln, set, len, out, out_len);
  } else if (status != 0) {
    s = kiln_failed(p, kiln, status, said, said ? said_len : 0);
  } else if (got == 0) {
    s = kiln_set_error(p, KILN_ERR_KILN_FAILED, "%s wrote no Context; it may be too old for this plugin", kiln);
  } else {
    *out = (uint8_t *)ctx, *out_len = got, ctx = NULL;
  }
  free(ctx);
  free(said);
  return s;
}

kiln_status kiln_run_kiln(kiln_plugin *p, uint8_t **out, size_t *out_len) {
  char *kiln;
  kiln_status s = kiln_find_kiln(p, &kiln);
  if (s != KILN_OK) return s;
  size_t len;
  uint8_t *set = kiln_descriptor_set(p, &len);
  if (!set) {
    free(kiln);
    return kiln_set_error(p, KILN_ERR_NO_MEMORY, "out of memory");
  }
  kiln_cache *c = kiln_cache_open(kiln, set, len);
  if (!kiln_cache_get(c, out, out_len)) {
    s = ask(p, kiln, set, len, out, out_len);
    if (s == KILN_OK) kiln_cache_put(c, *out, *out_len);
  }
  kiln_cache_free(c);
  free(set);
  free(kiln);
  return s;
}

#endif
