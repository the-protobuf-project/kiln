// How a fact is resolved: four places in order, the first answer wins.

import { box, INK, line, SOURCE, step, svg, text } from "./kit/diagram.ts";

const order: Array<[name: string, note: string, y: number]> = [
  ["kiln.yaml overlay", "set by the workspace", 28],
  ["proto annotation", "written by the author", 108],
  ["derived", "method class, HTTP verb, comments", 188],
  ["default", "the fallback of the fact", 268],
];

export default svg(
  980,
  350,
  "How a fact is resolved: overlay, then annotation, then derived, then default.",
  box(20, 137, 230, INK, "aip.read_only", "a plugin asks, of GetBook") +
    line(250, 165, 290, 56) +
    order
      .map(([name, note, y], i) => {
        const hue = name === "proto annotation" ? SOURCE : INK;
        return (
          step(305, y + 28, i + 1) +
          box(340, y, 290, hue, name, note) +
          (i < order.length - 1 ? line(485, y + 56, 485, y + 78, "not set", { labelX: 520, labelY: y + 72 }) : "")
        );
      })
      .join("") +
    line(630, 136, 718, 84, "", { dash: true }) + text(840, 136, "same as derived", "label") +
    box(720, 56, 240, INK, "redundant-annotation", "lint fix: delete the option") +
    line(630, 216, 718, 216) + text(840, 266, "first answer wins", "label") +
    box(720, 188, 240, INK, "read_only = true", "derived, with its rule id") ,
);
