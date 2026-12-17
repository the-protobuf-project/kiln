// The hero: many sources, one parse, many targets.

import { AGENTS, box, DATA, type Hue, INK, line, MESSAGING, SOURCE, svg, zone } from "./kit/diagram.ts";

const sources: Array<[name: string, note: string, y: number]> = [
  [".proto", "the schema you author", 50],
  ["openapi.yaml", "lowered to proto", 139],
  ["schema.graphql", "lowered to proto", 228],
];

const targets: Array<[name: string, note: string, hue: Hue, y: number]> = [
  ["service, http, streams", "Messaging", MESSAGING, 50],
  ["store, cache", "Databases", DATA, 139],
  ["mcp, intents, cli", "Agents", AGENTS, 228],
];

export default svg(
  1040,
  330,
  "Many sources go into kiln, which parses once into one API graph, and many targets come out.",
  zone(260, 30, 500, 270, "kiln: one process, one parse") +
    sources.map(([name, note, y]) => box(20, y, 200, SOURCE, name, note) + line(220, y + 28, 278, 165)).join("") +
    box(280, 137, 130, INK, "parse", "once") +
    line(410, 165, 433, 165) +
    box(435, 137, 150, INK, "API graph", "plus typed facts") +
    line(585, 165, 608, 165) +
    box(610, 137, 140, INK, "passes", "lint, lowering") +
    targets.map(([name, note, hue, y]) => line(750, 165, 798, y + 28) + box(800, y, 220, hue, name, note)).join(""),
);
