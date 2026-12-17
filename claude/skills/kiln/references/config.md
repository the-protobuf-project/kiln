# kiln.yaml

The file is optional. kiln runs the same with no file as with an empty one.
It holds only what kiln cannot know by convention. kiln reads `kiln.yaml`
in the current directory, or the file `--config` names. Parsing is strict: an
unknown key is an error (`kiln::config::unknown-key`) that lists the keys
allowed.

```yaml
edition: 2026                  # pin the edition of the derivation rules

overlay:                       # set facts without editing the protos
  - match: acme.library.v1.LibraryService.Get*
    set:
      aip.read_only: true

lint:                          # raise the level of rules
  core::0192: deny             # every rule of AIP-192
  core::0131::http-method: deny
  core::0215::foreign-type-reference:   # the only rule that may be allowed
    level: allow
    reason: The schema belongs to another team.

against:                       # breaking changes that are meant
  accept:
    - break: renamed           # the code, without kiln::breaking::
      node: acme.library.v1.Book.title
      reason: No client has read it since 2024.
```

The top-level keys are `edition`, `overlay`, `lint` and `against`. There
is nothing else: no import paths, no plugin list. Import paths are `-I`
flags; plugins are `--emit` flags. Put them in a script, a Makefile or CI.

## edition

A year, such as `2026`. It picks which version of kiln's derivation rules
answers the facts, so that a newer kiln gives the same facts. It is not the
proto edition of your files. `--edition` overrides it. See
[editions.md](editions.md).

## overlay

A list of rules. Each has `match` (a glob over full names, such as
`acme.library.v1.*Service.List*`, or a resource type such as
`library.acme.com/Book`) and `set` (fact keys and values). An overlay wins
over an annotation in the proto and over what kiln derives. Use it for facts
you cannot or will not write in the proto, such as protos owned by another
team. `kiln --print=fact-keys` lists the keys; [facts.md](facts.md) says what
each means.

kiln warns with `kiln::redundant-overlay` when a line says what kiln derives
anyway or what an option already says: delete that line. A selector that
matches nothing is `kiln::overlay::no-match`. A later rule that replaces an
earlier one is the note `kiln::overlay-shadowed`.

## lint

Maps a rule, or a group (a prefix such as `core::0131` or `core`), to a
level: `allow`, `warn` or `deny`. A level is a word, or a mapping with
`level` and `reason`.

- Every rule is `warn` by default. Raising to `deny` is always allowed.
- Only `core::0215::foreign-type-reference` may be set to `allow`, and it
  needs a `reason`. Any other `allow` is `kiln::lint::cannot-allow`; no
  reason is `kiln::lint::no-reason`.
- An unknown rule is `kiln::lint::unknown-rule`; an unknown level
  `kiln::lint::unknown-level`.

## against

`accept` is a list of breaks that are meant. Each entry has:

- `break`: the code, such as `renamed` or `kiln::breaking::renamed`;
- `node`: the full name in the earlier version;
- `reason`: why. It may not be blank.

An accepted break prints as a note with the reason, also under
`-D warnings`. An entry that accepts nothing is the warning
`kiln::against::unused-accept`; `kiln --against=REV --fix=unsafe` deletes
it. See [breaking.md](breaking.md).

## Where to keep it

Keep `kiln.yaml` next to the protos and run kiln from that directory. The LSP
reads `kiln.yaml` from the folder the editor opens. The plugin helpers run
kiln in the working directory, so `kiln.yaml` there applies under `protoc`
and `buf` too.
