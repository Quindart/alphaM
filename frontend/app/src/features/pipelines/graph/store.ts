import { create } from "zustand";
import type { NodeTypeDef } from "../api/catalog";
import { canConnect, type NodeInstance, type PortRef, type WireEdge } from "./model";

type Snapshot = { nodes: NodeInstance[]; edges: WireEdge[] };
type State = Snapshot & {
  selectedId: string | null;
  dirty: boolean;
  past: Snapshot[];
  future: Snapshot[];
  load: (nodes: NodeInstance[], edges: WireEdge[]) => void;
  addNode: (type: string, position: { x: number; y: number }, id: string) => void;
  moveNode: (id: string, position: { x: number; y: number }) => void;
  updateConfig: (id: string, config: Record<string, unknown>) => void;
  removeNode: (id: string) => void;
  removeEdge: (id: string) => void;
  /** Removes nodes (and their wires) and edges as ONE undo entry; a no-op pushes nothing. */
  removeSelection: (nodeIds: string[], edgeIds: string[]) => void;
  /** Re-plugs an edge: validates the new wire without the old one, then swaps them as ONE undo entry. */
  reconnect: (catalog: Map<string, NodeTypeDef>, edgeId: string, from: PortRef, to: PortRef) => { ok: boolean; reason: string };
  connect: (catalog: Map<string, NodeTypeDef>, from: PortRef, to: PortRef, id: string) => { ok: boolean; reason: string };
  select: (id: string | null) => void;
  undo: () => void;
  redo: () => void;
  markSaved: () => void;
};

const snap = (s: Snapshot): Snapshot => ({ nodes: s.nodes, edges: s.edges });

/** Every mutating action pushes the previous graph onto `past`, so undo/redo cover the whole edit. */
function mutate(set: (p: Partial<State>) => void, get: () => State, next: (s: State) => Partial<State> & Snapshot) {
  const s = get();
  const n = next(s);
  set({ ...n, past: [...s.past, snap(s)].slice(-100), future: [], dirty: true });
}

export const usePipelineStore = create<State>()((set, get) => ({
  nodes: [], edges: [], selectedId: null, dirty: false, past: [], future: [],
  load: (nodes, edges) => set({ nodes, edges, past: [], future: [], dirty: false, selectedId: null }),
  addNode: (type, position, id) => mutate(set, get, (s) => ({
    nodes: [...s.nodes, { id, type, config: {}, position }], edges: s.edges,
  })),
  moveNode: (id, position) => mutate(set, get, (s) => ({
    nodes: s.nodes.map((n) => (n.id === id ? { ...n, position } : n)), edges: s.edges,
  })),
  updateConfig: (id, config) => mutate(set, get, (s) => ({
    nodes: s.nodes.map((n) => (n.id === id ? { ...n, config } : n)), edges: s.edges,
  })),
  removeNode: (id) => mutate(set, get, (s) => ({
    nodes: s.nodes.filter((n) => n.id !== id),
    edges: s.edges.filter((e) => e.from.node !== id && e.to.node !== id),
    selectedId: s.selectedId === id ? null : s.selectedId,
  })),
  removeEdge: (id) => mutate(set, get, (s) => ({ nodes: s.nodes, edges: s.edges.filter((e) => e.id !== id) })),
  removeSelection: (nodeIds, edgeIds) => {
    const s = get();
    const ns = new Set(nodeIds), es = new Set(edgeIds);
    const nodes = s.nodes.filter((n) => !ns.has(n.id));
    const edges = s.edges.filter((e) => !es.has(e.id) && !ns.has(e.from.node) && !ns.has(e.to.node));
    if (nodes.length === s.nodes.length && edges.length === s.edges.length) return;
    mutate(set, get, (cur) => ({ nodes, edges, selectedId: cur.selectedId && ns.has(cur.selectedId) ? null : cur.selectedId }));
  },
  reconnect: (catalog, edgeId, from, to) => {
    const s = get();
    const old = s.edges.find((e) => e.id === edgeId);
    if (!old) return { ok: false, reason: "dây không tồn tại" };
    const rest = s.edges.filter((e) => e.id !== edgeId);
    const verdict = canConnect(catalog, s.nodes, rest, from, to);
    if (!verdict.ok) return verdict;
    mutate(set, get, (cur) => ({ nodes: cur.nodes, edges: [...rest, { id: edgeId, from, to }] }));
    return verdict;
  },
  connect: (catalog, from, to, id) => {
    const s = get();
    const verdict = canConnect(catalog, s.nodes, s.edges, from, to);
    if (!verdict.ok) return verdict;
    mutate(set, get, (cur) => ({ nodes: cur.nodes, edges: [...cur.edges, { id, from, to }] }));
    return verdict;
  },
  select: (id) => set({ selectedId: id }),
  undo: () => {
    const s = get();
    const prev = s.past[s.past.length - 1];
    if (!prev) return;
    set({ ...prev, past: s.past.slice(0, -1), future: [snap(s), ...s.future], dirty: true });
  },
  redo: () => {
    const s = get();
    const next = s.future[0];
    if (!next) return;
    set({ ...next, past: [...s.past, snap(s)], future: s.future.slice(1), dirty: true });
  },
  markSaved: () => set({ dirty: false }),
}));
