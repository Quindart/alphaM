import type { NodeTypeDef } from "../api/catalog";
import { canConnect, type NodeInstance, type WireEdge } from "../graph/model";

export type Connecting = { nodeId: string; handleId: string; handleType: "source" | "target" };

/**
 * While a wire is dragged from `connecting`, decide how a port is shown:
 * "ok" if dropping there would pass canConnect, "dim" otherwise, undefined when nothing is being dragged.
 */
export function portHighlight(
  connecting: Connecting | null, catalog: Map<string, NodeTypeDef>, nodes: NodeInstance[], edges: WireEdge[],
  port: { node: string; port: string; side: "in" | "out" },
): "ok" | "dim" | undefined {
  if (!connecting) return undefined;
  const fromOutput = connecting.handleType === "source";
  if ((port.side === "in") !== fromOutput) return "dim"; // same side as the drag origin
  const start = { node: connecting.nodeId, port: connecting.handleId };
  const target = { node: port.node, port: port.port };
  const verdict = fromOutput ? canConnect(catalog, nodes, edges, start, target) : canConnect(catalog, nodes, edges, target, start);
  return verdict.ok ? "ok" : "dim";
}
