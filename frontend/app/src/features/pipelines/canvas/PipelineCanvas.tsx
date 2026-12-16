import "@xyflow/react/dist/style.css";
import { useMemo, type DragEvent } from "react";
import { Controls, MiniMap, ReactFlow, ReactFlowProvider, useReactFlow, type Connection, type Edge, type Node } from "@xyflow/react";
import { toast } from "sonner";
import type { NodeTypeDef } from "../api/catalog";
import { usePipelineStore } from "../graph/store";
import { NodeCard, type NodeCardData } from "./NodeCard";

const nodeTypes = { pipeline: NodeCard };
const MIME = "application/alpham-node";

function Inner({ catalog, onNodeOpen }: { catalog: NodeTypeDef[]; onNodeOpen: (id: string) => void }) {
  const { nodes, edges, addNode, moveNode, removeNode, removeEdge, connect, select } = usePipelineStore();
  const { screenToFlowPosition } = useReactFlow();
  const catalogMap = useMemo(() => new Map(catalog.map((d) => [d.type, d])), [catalog]);

  const rfNodes = useMemo<Node<NodeCardData>[]>(() => {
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
      return [{
        id: n.id, type: "pipeline", position: n.position,
        data: { def, wiredInputs: ins.get(n.id) ?? new Set(), wiredOutputs: outs.get(n.id) ?? new Set(), onOpen: () => onNodeOpen(n.id) },
      }];
    });
  }, [nodes, edges, catalogMap, onNodeOpen]);

  const rfEdges = useMemo<Edge[]>(
    () => edges.map((e) => ({ id: e.id, source: e.from.node, target: e.to.node, sourceHandle: e.from.port, targetHandle: e.to.port })),
    [edges],
  );

  const onConnect = (c: Connection) => {
    if (!c.sourceHandle || !c.targetHandle) return;
    const res = connect(catalogMap, { node: c.source, port: c.sourceHandle }, { node: c.target, port: c.targetHandle }, crypto.randomUUID());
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
      onConnect={onConnect} onDragOver={onDragOver} onDrop={onDrop}
      onNodeDragStop={(_, n) => moveNode(n.id, n.position)}
      onNodesDelete={(ns) => ns.forEach((n) => removeNode(n.id))}
      onEdgesDelete={(es) => es.forEach((x) => removeEdge(x.id))}
      onNodeClick={(_, n) => select(n.id)} onPaneClick={() => select(null)}>
      <MiniMap pannable zoomable />
      <Controls />
    </ReactFlow>
  );
}

export function PipelineCanvas(props: { catalog: NodeTypeDef[]; onNodeOpen: (id: string) => void }) {
  return <ReactFlowProvider><Inner {...props} /></ReactFlowProvider>;
}
