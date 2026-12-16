import "@xyflow/react/dist/style.css";
import { useMemo, useState, type DragEvent } from "react";
import {
  Controls, MiniMap, ReactFlow, ReactFlowProvider, useReactFlow,
  type Connection, type Edge, type EdgeChangeset, type Node, type NodeChangeset,
} from "@xyflow/react";
import { toast } from "sonner";
import type { NodeTypeDef } from "../api/catalog";
import { usePipelineStore } from "../graph/store";
import { NodeCard, type NodeCardData } from "./NodeCard";
import { portHighlight, type Connecting } from "./connectHighlight";

type ViewState = Pick<Node, "measured" | "width" | "height" | "selected"> & { dragPos?: { x: number; y: number } };
type CanvasProps = {
  catalog: NodeTypeDef[]; onNodeOpen: (id: string) => void;
  nodeRun?: Record<string, { status: "running" | "ok" | "error" | "skipped"; ms?: number; error?: string }>;
  issues?: Record<string, string>;
};
const nodeTypes = { pipeline: NodeCard };
const MIME = "application/alpham-node";

function Inner({ catalog, onNodeOpen, nodeRun, issues }: CanvasProps) {
  const { nodes, edges, addNode, moveNode, removeSelection, connect, reconnect, select } = usePipelineStore();
  const [connecting, setConnecting] = useState<(Connecting & { ignoreEdge?: string }) | null>(null);
  const { screenToFlowPosition } = useReactFlow();
  const catalogMap = useMemo(() => new Map(catalog.map((d) => [d.type, d])), [catalog]);

  const baseNodes = useMemo<Node<NodeCardData>[]>(() => {
    const ins = new Map<string, Set<string>>();
    const outs = new Map<string, Set<string>>();
    for (const e of edges) {
      if (!ins.has(e.to.node)) ins.set(e.to.node, new Set());
      ins.get(e.to.node)!.add(e.to.port);
      if (!outs.has(e.from.node)) outs.set(e.from.node, new Set());
      outs.get(e.from.node)!.add(e.from.port);
    }
    return nodes.flatMap((n) => {
      const def = catalogMap.get(n.type);
      if (!def) return [];
      let hl: Record<string, "ok" | "dim"> | undefined;
      if (connecting) {
        const liveEdges = connecting.ignoreEdge ? edges.filter((e) => e.id !== connecting.ignoreEdge) : edges;
        hl = {};
        for (const p of def.inputs) hl[`in:${p.name}`] = portHighlight(connecting, catalogMap, nodes, liveEdges, { node: n.id, port: p.name, side: "in" })!;
        for (const p of def.outputs) hl[`out:${p.name}`] = portHighlight(connecting, catalogMap, nodes, liveEdges, { node: n.id, port: p.name, side: "out" })!;
      }
      return [{
        id: n.id, type: "pipeline", position: n.position,
        data: { def, wiredInputs: ins.get(n.id) ?? new Set(), wiredOutputs: outs.get(n.id) ?? new Set(), portHighlight: hl, onOpen: () => onNodeOpen(n.id),
          runStatus: nodeRun?.[n.id]?.status, runMs: nodeRun?.[n.id]?.ms, runError: nodeRun?.[n.id]?.error, issue: issues?.[n.id] },
      }];
    });
  }, [nodes, edges, catalogMap, onNodeOpen, connecting, nodeRun, issues]);

  const baseEdges = useMemo<Edge[]>(
    () => edges.map((e) => ({ id: e.id, source: e.from.node, target: e.to.node, sourceHandle: e.from.port, targetHandle: e.to.port })),
    [edges],
  );

  // The store is the source of truth for graph content. React Flow's own view state (measured size,
  // selection, in-flight drag position) is a small overlay on top of it, never a copy of the graph.
  const [view, setView] = useState<Map<string, ViewState>>(new Map());
  const [edgeSel, setEdgeSel] = useState<Set<string>>(new Set());
  const rfNodes = useMemo(() => baseNodes.map((b) => {
    const v = view.get(b.id);
    return v ? { ...b, measured: v.measured, width: v.width, height: v.height, selected: v.selected, position: v.dragPos ?? b.position } : b;
  }), [baseNodes, view]);
  const rfEdges = useMemo(() => baseEdges.map((e) => (edgeSel.has(e.id) ? { ...e, selected: true } : e)), [baseEdges, edgeSel]);

  const onNodesChange = (changes: NodeChangeset<Node<NodeCardData>>) => {
    const next = changes.applyTo(rfNodes);
    setView(new Map(next.map((n) => [n.id, { measured: n.measured, width: n.width, height: n.height, selected: n.selected, dragPos: n.dragging ? n.position : undefined }])));
    for (const c of changes.toArray()) {
      // Commit a move once, when the drag ends, so one drag is one undo entry.
      if (c.type === "position" && c.dragging === false) {
        const pos = c.position ?? next.find((n) => n.id === c.id)?.position;
        if (pos) moveNode(c.id, pos);
      } else if (c.type === "select") {
        if (c.selected) select(c.id);
        else if (usePipelineStore.getState().selectedId === c.id) select(null);
      }
      // "remove" changes are not applied one by one: onDelete batches them into a single store action.
    }
  };
  const onEdgesChange = (changes: EdgeChangeset) =>
    setEdgeSel(new Set(changes.applyTo(rfEdges).filter((e) => e.selected).map((e) => e.id)));

  const onConnect = (c: Connection) => {
    if (!c.sourceHandle || !c.targetHandle) return;
    const res = connect(catalogMap, { node: c.source, port: c.sourceHandle }, { node: c.target, port: c.targetHandle }, crypto.randomUUID());
    if (!res.ok) toast.error(res.reason);
  };
  const onReconnect = (old: Edge, c: Connection) => {
    if (!c.sourceHandle || !c.targetHandle) return;
    const res = reconnect(catalogMap, old.id, { node: c.source, port: c.sourceHandle }, { node: c.target, port: c.targetHandle });
    if (!res.ok) toast.error(res.reason);
  };
  const onDragOver = (e: DragEvent) => {
    if (e.dataTransfer.types.includes(MIME)) { e.preventDefault(); e.dataTransfer.dropEffect = "copy"; }
  };
  const onDrop = (e: DragEvent) => {
    const type = e.dataTransfer.getData(MIME);
    if (!type) return;
    e.preventDefault();
    addNode(type, screenToFlowPosition({ x: e.clientX, y: e.clientY }), crypto.randomUUID());
  };

  return (
    <ReactFlow nodes={rfNodes} edges={rfEdges} nodeTypes={nodeTypes} fitView
      onNodesChange={onNodesChange} onEdgesChange={onEdgesChange}
      onConnect={onConnect} onReconnect={onReconnect} onDragOver={onDragOver} onDrop={onDrop}
      onConnectStart={(_, p) => p.nodeId && p.handleId && p.handleType && setConnecting({ nodeId: p.nodeId, handleId: p.handleId, handleType: p.handleType })}
      onConnectEnd={() => setConnecting(null)}
      onReconnectStart={(_, edge, end) => setConnecting(end === "target"
        ? { nodeId: edge.source, handleId: edge.sourceHandle ?? "", handleType: "source", ignoreEdge: edge.id }
        : { nodeId: edge.target, handleId: edge.targetHandle ?? "", handleType: "target", ignoreEdge: edge.id })}
      onReconnectEnd={() => setConnecting(null)}
      onDelete={({ nodes: ns, edges: es }) => removeSelection(ns.map((n) => n.id), es.map((e) => e.id))}
      onNodeClick={(_, n) => select(n.id)} onPaneClick={() => select(null)}>
      <MiniMap pannable zoomable />
      <Controls />
    </ReactFlow>
  );
}

export function PipelineCanvas(props: CanvasProps) {
  return <ReactFlowProvider><Inner {...props} /></ReactFlowProvider>;
}
