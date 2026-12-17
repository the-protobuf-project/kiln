# CI recipes (GitHub Actions)

Pin kiln and every action. The examples pin actions to a commit, as kiln's own
CI does. Replace `v0.1.2` with the kiln version you use.

## Install kiln

```yaml
      - name: Install kiln
        env:
          KILN_VERSION: v0.1.2
        run: |
          base="https://github.com/the-protobuf-project/kiln/releases/download/$KILN_VERSION"
          cd "$RUNNER_TEMP"
          curl -fsSLO "$base/kiln-$KILN_VERSION-linux-amd64.tar.gz"
          curl -fsSLO "$base/SHA256SUMS"
          sha256sum --check --ignore-missing SHA256SUMS
          mkdir -p bin && tar -xzf "kiln-$KILN_VERSION-linux-amd64.tar.gz" -C bin kiln
          echo "$RUNNER_TEMP/bin" >> "$GITHUB_PATH"
```

## Lint and breaking changes on every pull request

```yaml
name: API

on:
  pull_request:
    paths: ["proto/**", "kiln.yaml"]

permissions:
  contents: read

jobs:
  kiln:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          fetch-depth: 0          # --against needs the base branch's history
      - name: Install kiln
        env:
          KILN_VERSION: v0.1.2
        run: |
          base="https://github.com/the-protobuf-project/kiln/releases/download/$KILN_VERSION"
          cd "$RUNNER_TEMP"
          curl -fsSLO "$base/kiln-$KILN_VERSION-linux-amd64.tar.gz"
          curl -fsSLO "$base/SHA256SUMS"
          sha256sum --check --ignore-missing SHA256SUMS
          mkdir -p bin && tar -xzf "kiln-$KILN_VERSION-linux-amd64.tar.gz" -C bin kiln
          echo "$RUNNER_TEMP/bin" >> "$GITHUB_PATH"
      - name: Lint
        run: kiln -D warnings -I proto proto
      - name: Breaking changes
        env:
          BASE: origin/${{ github.base_ref }}
        run: kiln --against="$BASE" -I proto proto
```

`--against` with a branch compares with the merge base, so changes merged to
the base since do not look removed. A break fails the job. To accept one, add
an entry to `kiln.yaml` in the same pull request; reviewers see it there.

## Code scanning (SARIF)

```yaml
    permissions:
      contents: read
      security-events: write
    steps:
      # checkout and install as above
      - run: kiln --error-format=sarif -I proto proto 2> kiln.sarif || true
      - uses: github/codeql-action/upload-sarif@v3   # pin to a commit
        with:
          sarif_file: kiln.sarif
```

The SARIF goes to stderr. `|| true` keeps the upload running when kiln finds
errors; keep the Lint step above to fail the job.

## Generated code is current

```yaml
      - run: go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12
      - run: kiln -I proto proto --emit=go=gen -C go.paths=source_relative
      - run: git diff --exit-code gen
```

## Facts or the graph as a build artifact

```yaml
      - run: kiln -I proto proto --emit=facts=facts.json --emit=ir-json=api.json
```

## A plugin's own CI

`kiln plugin new` writes `.github/workflows/ci.yaml` that builds kiln from
`KILN_REF` and runs the tests and `kiln plugin test`. Pin `KILN_REF` to a
release tag.

## Exit codes

`0` passes. `1` means kiln reported an error: a break, or a warning under
`-D warnings`. `2` means a wrong flag; fix the workflow.
