// Places the boxes. Each connected part of the graph is laid out on its own
// in columns, so that lines run left to right, and the parts are then packed
// next to each other.

import type { Edge, Graph, Node } from "./graph.ts";

export const WIDTH = 270;
export const HEAD = 35; // the top border and the name
export const ROW = 22;
export const MAX_ROWS = 14; // a box shows this many, then how many are left
const GAP_X = 110;
const GAP_Y = 28;
const LANE = 8;

export interface Box { x: number; y: number; w: number; h: number }

/**
 * Where everything goes. A line that crosses a column is given a lane
 * through it, so that it never runs behind a box: lanes holds those, by
 * lane(from, to), in the order the line passes them.
 */
export interface Layout { boxes: Map<string, Box>; lanes: Map<string, Box[]> }

/** Returns the key of the lanes of the lines between two boxes. */
export const lane = (from: string, to: string) => from + " " + to;

/** A box or a lane, while it is being placed. */
interface Item { id: string; h: number; line?: string }
interface Link { from: string; to: string }

/** Returns how many lines the box of n has under its name. */
export function lines(n: Node): number {
  return Math.min(n.rows.length, MAX_ROWS) + (n.rows.length > MAX_ROWS ? 1 : 0);
}

const height = (n: Node) => HEAD + lines(n) * ROW + 1;

/** Returns where every node of g goes. The same graph gives the same layout. */
export function layout(g: Graph): Layout {
  const parts = components(g).map((nodes) => columns(nodes, g.edges));
  return pack(parts);
}

/** Splits the nodes into connected parts, the largest first. */
function components(g: Graph): Node[][] {
  const near = new Map<string, string[]>(g.nodes.map((n) => [n.id, []]));
  for (const e of g.edges) {
    near.get(e.from)?.push(e.to);
    near.get(e.to)?.push(e.from);
  }
  const part = new Map<string, number>();
  const out: Node[][] = [];
  for (const start of g.nodes) {
    if (part.has(start.id)) continue;
    const todo = [start.id];
    part.set(start.id, out.length);
    for (let id = todo.pop(); id !== undefined; id = todo.pop()) {
      for (const next of near.get(id) ?? []) {
        if (!part.has(next)) {
          part.set(next, out.length);
          todo.push(next);
        }
      }
    }
    out.push([]);
  }
  for (const n of g.nodes) out[part.get(n.id) ?? 0]?.push(n);
  return out.sort((a, b) => b.length - a.length);
}

/** Lays one connected part out in columns from its left edge. */
function columns(nodes: Node[], all: Edge[]): Layout {
  const ids = new Set(nodes.map((n) => n.id));
  const edges = all.filter((e) => ids.has(e.from) && e.from !== e.to);
  const rank = ranks(nodes, edges);
  const cols: Item[][] = [];
  for (const n of nodes) (cols[rank.get(n.id) ?? 0] ??= []).push({ id: n.id, h: height(n) });
  const links: Link[] = [];
  const done = new Set<string>();
  for (const { from, to } of edges) {
    const line = lane(from, to);
    if (done.has(line)) continue;
    done.add(line);
    let last = from;
    for (let i = (rank.get(from) ?? 0) + 1; i < (rank.get(to) ?? 0); i++) {
      const id = line + " " + i;
      cols[i]?.push({ id, h: LANE, line });
      links.push({ from: last, to: id });
      last = id;
    }
    links.push({ from: last, to });
  }
  const near = new Map<string, string[]>(cols.flat().map((n) => [n.id, []]));
  for (const { from, to } of links) {
    near.get(from)?.push(to);
    near.get(to)?.push(from);
  }

  // Order each column by where its neighbours are, back and forth, which
  // removes most crossings.
  const at = new Map<string, number>();
  const note = (col: Item[]) => col.forEach((n, i) => at.set(n.id, i / col.length));
  cols.forEach(note);
  for (let pass = 0; pass < 6; pass++) {
    const order = pass % 2 === 0 ? cols : cols.toReversed();
    for (const col of order) {
      const pull = new Map(col.map((n) => [n.id, middle(n.id, near, at)]));
      col.sort((a, b) => (pull.get(a.id) ?? 0) - (pull.get(b.id) ?? 0));
      note(col);
    }
  }

  const tall = cols.map((c) => c.reduce((sum, n) => sum + n.h + GAP_Y, -GAP_Y));
  const most = Math.max(...tall);
  const out: Layout = { boxes: new Map(), lanes: new Map() };
  cols.forEach((col, i) => {
    let y = (most - (tall[i] ?? 0)) / 2;
    for (const n of col) {
      const box = { x: i * (WIDTH + GAP_X), y, w: WIDTH, h: n.h };
      if (n.line === undefined) out.boxes.set(n.id, box);
      else out.lanes.set(n.line, [...(out.lanes.get(n.line) ?? []), box]);
      y += n.h + GAP_Y;
    }
  });
  return out;
}

/** Returns the mean position of the neighbours of id, or its own. */
function middle(id: string, near: Map<string, string[]>, at: Map<string, number>): number {
  const others = near.get(id) ?? [];
  if (others.length === 0) return at.get(id) ?? 0;
  return others.reduce((sum, n) => sum + (at.get(n) ?? 0), 0) / others.length;
}

/**
 * Returns the column of each node: one more than the furthest node that
 * points at it. An edge that closes a loop is left out of the count.
 */
function ranks(nodes: Node[], edges: Edge[]): Map<string, number> {
  const next = new Map<string, string[]>(nodes.map((n) => [n.id, []]));
  for (const e of edges) next.get(e.from)?.push(e.to);
  const state = new Map<string, "open" | "done">();
  const order: string[] = [];
  const back = new Set<string>();
  for (const root of nodes) {
    if (state.has(root.id)) continue;
    const stack: { id: string; i: number }[] = [{ id: root.id, i: 0 }];
    state.set(root.id, "open");
    for (let top = stack.at(-1); top; top = stack.at(-1)) {
      const to = next.get(top.id)?.[top.i++];
      if (to === undefined) {
        state.set(top.id, "done");
        order.push(top.id);
        stack.pop();
      } else if (state.get(to) === "open") {
        back.add(top.id + " " + to);
      } else if (!state.has(to)) {
        state.set(to, "open");
        stack.push({ id: to, i: 0 });
      }
    }
  }
  const rank = new Map<string, number>(nodes.map((n) => [n.id, 0]));
  for (const id of order.reverse()) {
    for (const to of next.get(id) ?? []) {
      if (back.has(id + " " + to)) continue;
      rank.set(to, Math.max(rank.get(to) ?? 0, (rank.get(id) ?? 0) + 1));
    }
  }
  return rank;
}

/** Puts the parts in rows that are about as wide as the whole is tall. */
function pack(parts: Layout[]): Layout {
  const size = (l: Layout) => {
    let w = 0;
    let h = 0;
    for (const b of l.boxes.values()) {
      w = Math.max(w, b.x + b.w);
      h = Math.max(h, b.y + b.h);
    }
    return { w, h };
  };
  const sizes = parts.map(size);
  const area = sizes.reduce((sum, s) => sum + (s.w + GAP_X) * (s.h + GAP_Y * 2), 0);
  const limit = Math.max(Math.sqrt(area * 1.6), ...sizes.map((s) => s.w));
  const out: Layout = { boxes: new Map(), lanes: new Map() };
  let x = 0;
  let y = 0;
  let row = 0;
  parts.forEach((part, i) => {
    const { w, h } = sizes[i] ?? { w: 0, h: 0 };
    if (x > 0 && x + w > limit) {
      x = 0;
      y += row + GAP_Y * 2;
      row = 0;
    }
    const move = (b: Box) => ({ ...b, x: b.x + x, y: b.y + y });
    for (const [id, b] of part.boxes) out.boxes.set(id, move(b));
    for (const [line, bs] of part.lanes) out.lanes.set(line, bs.map(move));
    x += w + GAP_X;
    row = Math.max(row, h);
  });
  return out;
}
