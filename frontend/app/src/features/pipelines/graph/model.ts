// frontend/app/src/features/pipelines/graph/model.ts
import type { NodeTypeDef, PortType } from "../api/catalog";

export const MAX_NODES = 30;
export const MAX_MULTI = 8;
const TABULAR: ReadonlySet<PortType> = new Set(["quotes", "candles", "fundamentals", "news", "table"]);

export type NodeInstance = { id: string; type: string; config: Record<string, unknown>; position: { x: number; y: number } };
export type PortRef = { node: string; port: string };
export type WireEdge = { id: string; from: PortRef; to: PortRef };
export type GraphIssue = { nodeId: string; port: string; message: string };

/** Mirrors backend/analysis/app/pipeline/spec.py compatible(). Keep the two in sync. */
export function compatible(out: PortType, input: PortType): boolean {
  if (input === "any") return true; // ruling R7: any input accepts every output type
  if (input === "table") return TABULAR.has(out);
  return out === input;
}

const findPort = <T extends { name: string }>(defs: T[], name: string): T | undefined => defs.find((p) => p.name === name);

function reachable(edges: WireEdge[], from: string, target: string): boolean {
  const stack = [from];
  const seen = new Set<string>();
  while (stack.length) {
    const cur = stack.pop()!;
    if (cur === target) return true;
    if (seen.has(cur)) continue;
    seen.add(cur);
    for (const e of edges) if (e.from.node === cur) stack.push(e.to.node);
  }
  return false;
}

export function canConnect(
  catalog: Map<string, NodeTypeDef>, nodes: NodeInstance[], edges: WireEdge[], from: PortRef, to: PortRef,
): { ok: boolean; reason: string } {
  const byId = new Map(nodes.map((n) => [n.id, n]));
  const src = byId.get(from.node), dst = byId.get(to.node);
  if (!src || !dst) return { ok: false, reason: "node không tồn tại" };
  const out = findPort(catalog.get(src.type)?.outputs ?? [], from.port);
  const inp = findPort(catalog.get(dst.type)?.inputs ?? [], to.port);
  if (!out) return { ok: false, reason: "cổng ra không tồn tại" };
  if (!inp) return { ok: false, reason: "cổng vào không tồn tại" };
  if (!compatible(out.type, inp.type)) return { ok: false, reason: `không cắm được ${out.type} vào ${inp.type}` };
  const wires = edges.filter((e) => e.to.node === to.node && e.to.port === to.port).length;
  if (inp.multi ? wires >= MAX_MULTI : wires >= 1) {
    return { ok: false, reason: inp.multi ? `tối đa ${MAX_MULTI} dây vào cổng này` : "cổng chỉ nhận một dây" };
  }
  if (from.node === to.node || reachable(edges, to.node, from.node)) return { ok: false, reason: "dây này tạo vòng" };
  return { ok: true, reason: "" };
}

export function validateGraph(catalog: Map<string, NodeTypeDef>, nodes: NodeInstance[], edges: WireEdge[]): GraphIssue[] {
  const issues: GraphIssue[] = [];
  if (nodes.length > MAX_NODES) issues.push({ nodeId: "", port: "", message: `tối đa ${MAX_NODES} node` });
  let hasOutput = false;
  for (const n of nodes) {
    const def = catalog.get(n.type);
    if (!def) { issues.push({ nodeId: n.id, port: "", message: `loại node không tồn tại: ${n.type}` }); continue; }
    if (def.group === "output") hasOutput = true;
    for (const p of def.inputs) {
      const wired = edges.some((e) => e.to.node === n.id && e.to.port === p.name);
      if (p.required && !wired) issues.push({ nodeId: n.id, port: p.name, message: "thiếu đầu vào bắt buộc" });
    }
  }
  if (!hasOutput) issues.push({ nodeId: "", port: "", message: "cần ít nhất một node đầu ra" });
  return issues;
}

export function toApiGraph(nodes: NodeInstance[], edges: WireEdge[]) {
  return {
    nodes: nodes.map((n) => ({ id: n.id, type: n.type, config: n.config, position: n.position })),
    edges: edges.map((e) => ({ id: e.id, from: e.from, to: e.to })),
  };
}

type RawGraph = { nodes?: Array<{ id: string; type: string; config?: Record<string, unknown>; position?: { x: number; y: number } }>;
  edges?: Array<{ id: string; from: PortRef; to: PortRef }> };

export function fromApiGraph(raw: unknown): { nodes: NodeInstance[]; edges: WireEdge[] } {
  const g = (raw ?? {}) as RawGraph;
  return {
    nodes: (g.nodes ?? []).map((n) => ({ id: n.id, type: n.type, config: n.config ?? {}, position: n.position ?? { x: 0, y: 0 } })),
    edges: (g.edges ?? []).map((e) => ({ id: e.id, from: e.from, to: e.to })),
  };
}

/** Maps a 422 invalid_graph `errors` array to one message per node id (first message wins, extras are appended). */
export function issuesByNode(errs: Array<{ node_id: string; port?: string; message: string }>): Record<string, string> {
  const out: Record<string, string> = {};
  for (const e of errs) out[e.node_id] = out[e.node_id] ? `${out[e.node_id]}; ${e.message}` : e.message;
  return out;
}
