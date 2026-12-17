---
name: kiln
description: Reference for kiln, the compiler for API definitions (protobuf, OpenAPI, GraphQL). Use whenever a task runs kiln or touches kiln.yaml, AIP lint and --fix, breaking changes with --against, facts, --emit, protoc plugins built on kiln's abi (Go, Rust, C), kiln lsp, the Bazel module tpp_kiln.abi, or CI for protos.
---

# kiln

kiln compiles protos, OpenAPI documents and GraphQL schemas into one API graph.
It reports errors and AIP lint with fixes, finds breaking changes against git,
runs `protoc` plugins, and serves editors through `kiln lsp`.

It is one command, like `rustc`. Paths go in, flags say what comes out:

```console
$ kiln                            # check: errors and AIP lint
$ kiln --fix                      # apply the safe fixes
$ kiln --against=main             # what this change breaks for clients
$ kiln --emit=facts               # every fact as JSON
$ kiln --emit=go=gen -C go.paths=source_relative   # run protoc-gen-go
$ kiln --explain=core::0131::http-method           # what a lint rule wants
```

## Rules for every task

- Run kiln. Do not guess what it reports. Quote the code and the line it gives.
- Check the version first: `kiln --version`. Flags may change before 1.0.
- Fix problems at the source. Never turn a lint rule off. kiln lets only one
  rule be allowed, `core::0215::foreign-type-reference`, and only with a reason.
- Never edit generated code. Change the proto or the plugin, then generate again.
- After a change, run kiln again and show that the problem is gone.
- Exit codes: 0 is fine, 1 means kiln reported an error, 2 means a wrong call.

## Agents

This plugin has agents for whole tasks. Hand a task to the one that fits,
rather than doing it here:

| Task | Agent |
| --- | --- |
| Design or review protos, fix lint | `kiln:api-designer` |
| A breaking change from `--against` or CI | `kiln:compat-guard` |
| Write or test a plugin | `kiln:plugin-author` |
| Migrate from protoc or buf; CI, Bazel, editors, OpenAPI, GraphQL | `kiln:integrator` |
| kiln is slow, or output changes between runs | `kiln:perf-tuner` |

## Reference files

Read only the file the task needs.

| File | Read it for |
| --- | --- |
| [install.md](references/install.md) | Installing kiln, versions, checking the install |
| [commands.md](references/commands.md) | Every flag and subcommand, with examples |
| [config.md](references/config.md) | `kiln.yaml`: edition, overlay, lint levels, accepted breaks |
| [lint.md](references/lint.md) | How lint works, levels, fixes, kiln's own rules, the one exception |
| [lint-rules.md](references/lint-rules.md) | Every lint rule with its default level and docs link (generated) |
| [codes.md](references/codes.md) | Every other diagnostic code: what it means and how to fix it |
| [breaking.md](references/breaking.md) | `--against`, what counts as a break, fixing or accepting one |
| [facts.md](references/facts.md) | Fact keys, `--explain`, overlays |
| [emit.md](references/emit.md) | Output formats: ir, ir-json, facts, descriptors, plugin requests |
| [plugins.md](references/plugins.md) | Writing, testing and publishing a plugin in Go, Rust or C |
| [editions.md](references/editions.md) | proto2, proto3, editions 2023 and 2024; the derivation edition |
| [inputs.md](references/inputs.md) | OpenAPI, GraphQL and descriptor sets as input |
| [migrate.md](references/migrate.md) | Moving from protoc, buf or api-linter |
| [bazel.md](references/bazel.md) | Bazel and the Bazel Central Registry module `tpp_kiln.abi` |
| [ci.md](references/ci.md) | GitHub Actions recipes |
| [editors.md](references/editors.md) | `kiln lsp` in Neovim, VS Code, Helix and others |
| [performance.md](references/performance.md) | Measuring, large APIs, the LSP cache, plugin speed |

The upstream docs are in the kiln repository: `README.md` and `docs/`
(`plugins.md`, `facts.md`, `ir.md`, `openapi.md`, `graphql.md`).
