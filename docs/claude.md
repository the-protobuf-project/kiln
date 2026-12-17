# kiln for Claude Code

kiln ships a plugin for [Claude Code](https://code.claude.com). It gives
Claude a reference for kiln and five agents that use kiln the right way. The
agents run kiln and check its output. They do not guess.

## Install

The plugin is in the project's private marketplace,
`the-protobuf-project/claude-plugins`. Claude Code fetches it with your own
git login, so you need read access to that repository. In Claude Code:

```text
/plugin marketplace add the-protobuf-project/claude-plugins
/plugin install kiln@the-protobuf-project
```

Or from a shell:

```console
$ claude plugin marketplace add the-protobuf-project/claude-plugins
$ claude plugin install kiln@the-protobuf-project
```

The marketplace reads the plugin from `claude/` of this repository at
`main`. To try a change before it is merged, load it for one session:
`claude --plugin-dir ./claude`.

Restart Claude Code, or run `/reload-plugins`. kiln itself must be installed
too: `brew install --cask the-protobuf-project/tap/kiln`.

## What you get

| Agent | Use it to |
| --- | --- |
| `kiln:api-designer` | Design or review protos so they pass AIP lint. It runs `kiln`, `kiln --fix` and `kiln --explain` |
| `kiln:compat-guard` | Handle a breaking change from `kiln --against`: fix it, or accept it in `kiln.yaml` with a reason. Set up the check in CI |
| `kiln:plugin-author` | Write a plugin in Go, Rust or C with `kiln plugin new` and `kiln plugin test`, and publish it |
| `kiln:integrator` | Move from `protoc`, buf or api-linter; set up CI, Bazel, editors, OpenAPI or GraphQL input |
| `kiln:perf-tuner` | Measure and speed up kiln on large APIs, in CI, in the editor and in plugins |

Claude picks an agent from what you ask. You can also name one:
"use kiln:compat-guard on this CI failure".

The skill `kiln:kiln` is the reference all agents share: commands, every flag,
`kiln.yaml`, lint and breaking-change codes with fixes, outputs, the plugin
contract, editions, Bazel, CI recipes, editors and performance. Claude loads
only the part a task needs.

## The rules the agents follow

- They never turn off a lint rule. kiln allows only
  `core::0215::foreign-type-reference`, and only with a reason; the agents
  try the alternatives first.
- They never edit generated code.
- They accept a breaking change only in `kiln.yaml`, with a reason, and only
  when it is meant.
- They show the kiln output that proves the result.

## Keeping it current

The plugin lives in `claude/` and is Apache-2.0. A test,
`go test ./cmd/kiln -run TestClaude`, fails when the reference names a flag,
subcommand, output kind, diagnostic code or fact key that kiln does not have,
or misses one that kiln has. `scripts/claude-reference.sh` regenerates the
list of lint rules.
