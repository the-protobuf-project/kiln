// The shape of the lines between boxes.

import type { Edge } from "./graph.ts";
import { type Box, HEAD, MAX_ROWS, ROW } from "./layout.ts";

/** Returns how far below the top of its box an edge starts. */
function rowAt(e: Edge, rows: number): number {
  if (e.row < 0) return HEAD / 2;
  // The last line stands for every row that is not shown.
  const line = rows > MAX_ROWS ? Math.min(e.row, MAX_ROWS) : e.row;
  return HEAD + line * ROW + ROW / 2;
}

/**
 * Returns the SVG path of e, from its row of the box from, through lanes, to
 * the name of the box to. rows is how many rows the box from has.
 */
export function route(e: Edge, rows: number, from: Box, to: Box, lanes: Box[]): string {
  const y1 = from.y + rowAt(e, rows);
  const y2 = to.y + HEAD / 2;
  let x = from.x + from.w;
  if (to.x <= from.x) {
    // Backwards, or in the same column: leave and arrive on the right.
    const end = to.x + to.w;
    const out = Math.max(x, end) + 46;
    return `M${x} ${y1}C${out} ${y1} ${out} ${y2} ${end} ${y2}`;
  }
  let y = y1;
  let path = `M${x} ${y}`;
  const bend = (toX: number, toY: number) => {
    const by = (toX - x) / 2;
    path += `C${x + by} ${y} ${toX - by} ${toY} ${toX} ${toY}`;
    y = toY;
  };
  for (const l of lanes) {
    bend(l.x, l.y + l.h / 2);
    x = l.x + l.w;
    path += `H${x}`;
  }
  bend(to.x, y2);
  return path;
}
