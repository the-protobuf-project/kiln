# Editions

Two different things are called an edition. Keep them apart.

## The proto edition of a file

kiln reads proto2, proto3, edition 2023 and edition 2024. All become the same
graph. The graph holds what a file means, not how it says it: `required` in
proto2 and `features.field_presence = LEGACY_REQUIRED` in an edition are one
flag, and so are a group and `DELIMITED`. A file can move from one syntax to
another, and `--against` reports only what really changed.

Google's AIP rules ask every API for proto3, so a file in another syntax gets
that one lint warning. New APIs should be proto3 unless there is a reason.

Edition 2024 adds symbol visibility: a message or enum can be `local` to its
file, and what is nested in a message is local unless it says `export`.
Making something local that was not is `kiln::breaking::local`. kiln uses
protocompile's newer compiler, still marked experimental, only when a file of
the build is in edition 2024; tests check it matches `protoc`.

```console
$ kiln --emit=ir | grep -E '^  (syntax|edition)'   # the syntax of each file
```

## Plugins and editions

A plugin declares the editions it supports. kiln checks it as `protoc`
does: a plugin that does not claim editions cannot run on an edition file,
one that does not claim proto3 `optional` cannot run on a file that uses it,
and a file outside `minimum_edition`..`maximum_edition` is
`kiln::generator-failed`. The kiln helpers claim proto2 to 2024. A new plugin
from `kiln plugin new` is tested on all four from the start. See
[plugins.md](plugins.md).

## The derivation edition: --edition

`--edition=YEAR` and `edition:` in `kiln.yaml` pick the version of kiln's
rules that derive facts. The current one is `2026`. When a rule improves in a
later edition, pinning the year keeps the facts and the output of plugins the
same. Default: the newest the binary knows.

Pin it in `kiln.yaml` when plugins' output must not change with a kiln
upgrade. Move it forward on purpose, and review the diff of
`kiln --emit=facts` when you do.
