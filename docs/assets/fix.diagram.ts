// The checked fix loop: collect safe edits, apply them in memory, recompile,
// and write only when nothing new broke.

import { box, INK, line, loop, step, svg, text } from "./kit/diagram.ts";

const steps: Array<[name: string, note: string]> = [
  ["collect", "machine-applicable edits"],
  ["apply", "in memory, back to front"],
  ["recompile", "and lint the edited text"],
  ["write", "only if nothing new broke"],
];

export default svg(
  980,
  250,
  "The checked fix loop: collect safe edits, apply in memory, recompile, then write.",
  steps
    .map(([name, note], i) => {
      const x = 20 + i * 240;
      return box(x, 40, 210, INK, name, note) + step(x, 40, i + 1) + (i < steps.length - 1 ? line(x + 210, 68, x + 238, 68) : "");
    })
    .join("") +
    loop(605, 125, 96, 90, "more edits unlocked: repeat, up to 4 rounds") +
    text(490, 232, "a round that fails to compile is dropped, and the rule that broke it is named"),
);
