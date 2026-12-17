// The levels: descriptors become the API graph, facts are derived from it,
// and plugins outside kiln read the output. Under each level, what uses it.

import { box, INK, line, SOURCE, svg, text, zone } from "./kit/diagram.ts";

const levels: Array<[name: string, note: string, use: string]> = [
  ["L0 descriptors", "the syntax tree", "Google lint rules"],
  ["L1 API graph", "resources, methods", "breaking-change check"],
  ["facts", "what the AIPs imply", "kiln lint rules"],
  ["plugins", "outside kiln", "generate the code"],
];
const edges = ["lift", "derive", "emit"];

export default svg(
  980,
  290,
  "Descriptors become the API graph, facts are derived from it, and plugins outside kiln read the output.",
  levels
    .map(([name, note, use], i) => {
      const x = 20 + i * 240;
      return (
        box(x, 40, 180, i === 0 ? SOURCE : INK, name, note) +
        line(x + 90, 96, x + 90, 128) +
        text(x + 90, 150, use) +
        (i < edges.length ? line(x + 180, 68, x + 238, 68, edges[i]) : "")
      );
    })
    .join("") +
    zone(20, 190, 900, 70) +
    text(470, 220, "positions, diagnostics, checked fixes", "name") +
    text(470, 242, "every level knows the line it came from"),
);
