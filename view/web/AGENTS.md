# Working on the viewer

- Before using ui-sdk, follow the ui-sdk skill if it's installed, and read
  `node_modules/@ui-sdk/svelte/docs/llms.txt`. To build a new component, also
  search `node_modules/@ui-sdk/svelte/docs/core.md` by heading, and read
  `rendering.md` next to it.
- Write TypeScript, not JavaScript.
- `src/lib/graph.ts` declares the same shapes as `view/graph.go` and
  `view/detail.go`. Change them together.
- `npm run build` writes `view/dist/index.html`, which is checked in and
  embedded in the kiln binary. CI fails when it is out of date.
- The page must load nothing from the network.
