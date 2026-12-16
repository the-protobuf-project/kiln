import assert from "node:assert/strict";
import { test } from "node:test";

import { byId, type Edge, type Graph, matches, neighbours, type Node, unwrap, visible } from "./graph.ts";
import { lane, layout } from "./layout.ts";

const node = (id: string, rows = 1, role: Node["role"] = "message"): Node => ({
  id, name: id, full: "acme." + id, role, rows: Array.from({ length: rows }, (_, i) => ({ id: id + i, name: "f" + i, full: "" })),
});
const edge = (from: string, to: string): Edge => ({ from, row: 0, to, kind: "type" });
const graph = (nodes: Node[], edges: Edge[]): Graph => ({ title: "t", nodes, edges });

test("edges point right", () => {
  const l = layout(graph([node("c"), node("b"), node("a")], [edge("a", "b"), edge("b", "c"), edge("a", "c")])).boxes;
  assert.ok(l.get("a")!.x < l.get("b")!.x && l.get("b")!.x < l.get("c")!.x);
});

test("a line over a column gets a lane clear of the boxes", () => {
  const l = layout(graph([node("a"), node("b"), node("c")], [edge("a", "b"), edge("b", "c"), edge("a", "c")]));
  const [through, ...more] = l.lanes.get(lane("a", "c")) ?? [];
  const b = l.boxes.get("b")!;
  assert.ok(through && more.length === 0 && through.x === b.x);
  assert.ok(through.y + through.h <= b.y || through.y >= b.y + b.h);
});

test("loops end", () => {
  const l = layout(graph([node("a"), node("b")], [edge("a", "b"), edge("b", "a"), edge("a", "a")])).boxes;
  assert.equal(l.size, 2);
  assert.notEqual(l.get("a")!.x, l.get("b")!.x);
});

test("no two boxes overlap", () => {
  const nodes = Array.from({ length: 60 }, (_, i) => node("n" + i, (i * 7) % 40));
  const edges = nodes.flatMap((_, i) => (i % 5 === 0 ? [] : [edge("n" + i, "n" + ((i * 13 + 7) % 60))]));
  const boxes = [...layout(graph(nodes, edges)).boxes.values()];
  assert.equal(boxes.length, 60);
  boxes.forEach((a, i) => boxes.slice(i + 1).forEach((b) => {
    assert.ok(a.x + a.w <= b.x || b.x + b.w <= a.x || a.y + a.h <= b.y || b.y + b.h <= a.y);
  }));
});

test("an empty graph has no layout", () => assert.equal(layout(graph([], [])).boxes.size, 0));

test("envelopes are hidden with their edges", () => {
  const g = graph([node("a"), node("r", 1, "envelope")], [edge("a", "r")]);
  assert.deepEqual([visible(g, false).nodes.length, visible(g, false).edges.length], [1, 0]);
  assert.equal(visible(g, true), g);
});

test("search looks at names and rows", () => {
  assert.ok(matches(node("Book"), "BOO") && matches(node("Book"), "f0") && !matches(node("Book"), "shelf"));
});

test("a row is near only what its own lines reach", () => {
  const g = graph([node("a", 2), node("b"), node("c")], [edge("a", "b"), { ...edge("a", "c"), row: 1 }]);
  const ids = byId(g);
  assert.deepEqual([...neighbours(g, ids.get("a1")!)], ["a", "c"]);
  assert.equal(neighbours(g, ids.get("a")!).size, 3);
});

test("a comment loses only the breaks inside a paragraph", () => {
  assert.equal(unwrap("One\ntwo.\n\nThree:\n- a\n- b"), "One two.\n\nThree:\n- a\n- b");
});
