# Editors: kiln lsp

`kiln lsp` is a language server. The editor starts it in the folder it has
open and talks to it on stdin and stdout. It compiles that folder as `kiln`
would, with the editor's unsaved text in place of the files on disk.

It gives:

- problems of every proto and of `kiln.yaml` while you type;
- a quick fix for each suggestion; the ones `kiln --fix` would apply are
  marked preferred;
- hover: the comment of a declaration and its facts, with where each came from;
- go to definition for types, imports and resource types in strings, such as a
  `resource_reference`; and the outline of a file.

Hover, definition and the outline need a compile without errors. While a file
has an error they answer from the last good compile.

Flags: `-I`, `--config`, `--edition` and `-D`, as for kiln. Relative
paths are below the open folder.

## Neovim 0.11 or later

```lua
vim.lsp.config('kiln', {
  cmd = { 'kiln', 'lsp', '-I', '.', '-I', 'third_party' },
  filetypes = { 'proto', 'yaml' },
  root_markers = { 'kiln.yaml', '.git' },
})
vim.lsp.enable('kiln')
```

Drop `'yaml'` if you do not want it on every YAML file; it is there for
`kiln.yaml`.

## Helix

```toml
# languages.toml
[language-server.kiln]
command = "kiln"
args = ["lsp", "-I", "."]

[[language]]
name = "protobuf"
language-servers = ["kiln"]
```

## Emacs (eglot)

```elisp
(with-eval-after-load 'eglot
  (add-to-list 'eglot-server-programs '(protobuf-mode "kiln" "lsp" "-I" ".")))
```

## VS Code and others

There is no kiln extension yet. Any generic LSP client extension works: tell it
to run `kiln lsp` with your `-I` flags over stdio for `*.proto` files, and
for `kiln.yaml` if it can. Positions are UTF-16, or UTF-8 when the editor
offers it.

## When it does not work

- Run the same command in a terminal: `kiln -I . .` in the folder. If that
  reports `proto::unresolved-import`, the LSP needs the same `-I`.
- Check the editor's LSP log. kiln exits with 1 when the editor quits without a
  shutdown request; that is normal.
- Open the folder that holds `kiln.yaml`, not a subfolder.
