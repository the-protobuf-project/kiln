# Performance

Measure first. Change one thing. Measure again with the same command, the same
input and a warm file cache. Report both numbers.

## What to expect

On a 14-core laptop, 100 files with 20,000 messages (60,000 fields):

| Command | Wall time | Note |
| --- | --- | --- |
| `kiln --explain=KEY@FILE .` | 0.14 s | compile, graph and facts, no lint |
| `kiln .` | 0.66 s | compile and every lint rule; peak memory 600 MB |
| same with `GOMAXPROCS=1` | 4.6 s | parsing and lint use every core |
| `kiln --against=HEAD .` | 0.86 s | compiles the old version too |
| `kiln --emit=facts=f.json .` | 1.5 s | 88 MB of JSON |
| `kiln api.binpb` | 0.73 s | no parsing, same lint |

Lint is most of the time. kiln has no cache on disk between runs; the language
server keeps one in memory.

## How to measure

```console
$ kiln --version
$ time kiln -I proto proto > /dev/null 2>&1                 # the whole run
$ /usr/bin/time -l kiln -I proto proto 2>&1 | tail -20      # macOS: peak memory
$ /usr/bin/time -v kiln -I proto proto 2>&1 | tail -20      # Linux
$ time kiln --explain=aip.description@acme/v1/a.proto -I proto proto   # no lint
$ hyperfine --warmup 2 'kiln -I proto proto'                # several runs
$ find proto -name '*.proto' | wc -l                        # the size
```

`--explain=KEY@NODE` compiles and builds the facts but runs no lint, so the
difference between the two runs is the time of lint. Run each three times and
take the middle one.

## What helps

- **Give kiln all the cores.** Parsing and lint run in parallel. A CI runner
  with 2 cores is several times slower than a laptop. Do not set
  `GOMAXPROCS` low.
- **Pass less.** Only the inputs are linted; files reached by `-I` are only
  compiled. Do not pass `third_party` as an input. In CI, run kiln on the
  roots that changed when the tree is large.
- **Do not ask for what you do not use.** `--deps` and `--emit=facts` on a
  large tree write a lot of JSON. Emit facts only in the job that needs them.
- **One run, several outputs.** `--emit` is repeatable. One run that writes
  `ir-json`, `facts` and plugin output compiles once; three runs compile
  three times.
- **`--against` compiles twice, and lints too.** Run it once per pull
  request, not per file. `kiln -D warnings --against=BASE` does lint and the
  breaking-change check in one run, which is faster than two runs.
- **The editor.** `kiln lsp` keeps parse trees and lint results of files
  that did not change. In a workspace of 1170 files an edit shows its
  problems in about 0.3 s. Open the API root, not the whole monorepo, and give
  it only the `-I` it needs.
- **Plugins.** A plugin under kiln gets the graph and the facts with the
  request. Under `protoc` or `buf` it runs kiln itself, once per plugin
  run, which costs one compile more. Prefer `kiln --emit=NAME=DIR`. A slow
  plugin is usually slow in its own code: time it with
  `kiln --emit=plugin-request=req.bin` and
  `time protoc-gen-NAME < req.bin > /dev/null`.

## Deterministic output

The same input gives the same bytes on every run, for every built-in output.
Check it:

```console
$ kiln --emit=ir-json=a.json --emit=facts=a.facts && kiln --emit=ir-json=b.json --emit=facts=b.facts
$ cmp a.json b.json && cmp a.facts b.facts
```

For a plugin, `kiln plugin test` runs each case twice and fails when the runs
differ. The usual cause is a map written in range order: sort the keys.

## When it is still slow

Make a small input that shows it, with the numbers above, and open an issue at
https://github.com/the-protobuf-project/kiln/issues. From a checkout,
`go test -bench=. ./compiler/ir/build` is the graph builder's benchmark, and
`go test -cpuprofile` on a benchmark shows where time goes.
