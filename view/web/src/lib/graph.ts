// The data the page is given. view/graph.go and view/detail.go in kiln
// declare the same shapes.

export type Role = "service" | "resource" | "message" | "envelope" | "enum";
export type EdgeKind = "type" | "reference" | "acts" | "carries";

export interface Prop { name: string; value: string }

export interface Fact {
  key: string;
  value: string;
  from: "default" | "derived" | "annotation" | "overlay";
  rule?: string;
  at?: string;
  reads?: string[];
}

export interface Detail {
  id: string;
  name: string;
  full: string;
  comment?: string;
  at?: string;
  source?: string;
  props?: Prop[];
  facts?: Fact[];
}

export interface Row extends Detail { type?: string; tag?: string }
export interface Node extends Detail { role: Role; hint?: string; rows: Row[] }

/** A line from a row of a box, or from the whole box when row is -1. */
export interface Edge { from: string; row: number; to: string; kind: EdgeKind }

export interface Graph { title: string; nodes: Node[]; edges: Edge[] }

/** Returns the part of g to draw: without envelopes, unless they are asked for. */
export function visible(g: Graph, envelopes: boolean): Graph {
  if (envelopes) return g;
  const nodes = g.nodes.filter((n) => n.role !== "envelope");
  const ids = new Set(nodes.map((n) => n.id));
  return { ...g, nodes, edges: g.edges.filter((e) => ids.has(e.from) && ids.has(e.to)) };
}

/** Reports whether n, or one of its rows, matches what was typed. */
export function matches(n: Node, query: string): boolean {
  const q = query.trim().toLowerCase();
  if (!q) return true;
  const has = (s?: string) => s !== undefined && s.toLowerCase().includes(q);
  return has(n.full) || n.rows.some((r) => has(r.name) || has(r.type));
}

/** What an id names: a box, or a row of one. */
export interface Found { node: Node; row?: Row; at: number }

/** Finds boxes and rows by id. */
export function byId(g: Graph): Map<string, Found> {
  const out = new Map<string, Found>();
  for (const node of g.nodes) {
    out.set(node.id, { node, at: -1 });
    node.rows.forEach((row, at) => out.set(row.id, { node, row, at }));
  }
  return out;
}

/** Returns the ids of the boxes at the ends of the edges that touch f. */
export function neighbours(g: Graph, f: Found): Set<string> {
  const out = new Set([f.node.id]);
  for (const e of g.edges) if (touches(e, f)) out.add(e.from).add(e.to);
  return out;
}

/** Reports whether e leaves the row f, or has the box f at either end. */
export function touches(e: Edge, f: Found): boolean {
  if (f.at >= 0) return e.from === f.node.id && e.row === f.at;
  return e.from === f.node.id || e.to === f.node.id;
}

/** Joins the lines of each paragraph. Lists and indented lines keep their breaks. */
export function unwrap(comment: string): string {
  return comment.replace(/(\S)[ \t]*\n(?=[^\s\-*•\d])/g, "$1 ");
}
