# kiln for Claude Code

A Claude Code plugin for [kiln](https://github.com/the-protobuf-project/kiln):
a skill, `kiln`, that is the reference for every command, flag, code and
recipe, and five agents that use it:

- `api-designer`: protos that pass AIP lint, with no rule turned off.
- `compat-guard`: breaking changes found by `kiln --against`.
- `plugin-author`: plugins in Go, Rust or C.
- `integrator`: moving from protoc or buf; CI, Bazel, editors.
- `perf-tuner`: speed, measured before and after.

```text
/plugin marketplace add the-protobuf-project/claude-plugins
/plugin install kiln@the-protobuf-project
```

See [docs/claude.md](../docs/claude.md). This directory is under the Apache
License 2.0; see [LICENSE](LICENSE).
