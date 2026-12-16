import { Handle, Position, type Node, type NodeProps } from "@xyflow/react";
import type { NodeTypeDef, PortDef } from "../api/catalog";
import { PortShape } from "./PortShape";

export type NodeCardData = {
  def: NodeTypeDef;
  wiredInputs: Set<string>;
  wiredOutputs: Set<string>;
  /** Per-port highlight while a wire is being dragged, keyed `in:<port>` / `out:<port>`. */
  portHighlight?: Record<string, "ok" | "dim">;
  runStatus?: "running" | "ok" | "error" | "skipped";
  runMs?: number;
  runError?: string;
  /** Save/run validation message for this node (422 invalid_graph). */
  issue?: string;
  onOpen: () => void;
};

const STATUS_TEXT: Record<NonNullable<NodeCardData["runStatus"]>, string> = {
  running: "đang chạy", ok: "✓", error: "⚠ lỗi", skipped: "bỏ qua",
};

export const MISSING_INPUT_TEXT = "thiếu đầu vào bắt buộc";

function PortRow({ port, side, wired, highlight }: { port: PortDef; side: "in" | "out"; wired: boolean; highlight?: "ok" | "dim" }) {
  const missing = port.required && !wired && side === "in";
  const pos = side === "in" ? Position.Left : Position.Right;
  return (
    <div data-highlight={highlight ?? "none"}
      className={`relative flex items-center gap-1 py-0.5 text-xs ${highlight === "dim" ? "opacity-30" : ""} ${highlight === "ok" ? "rounded-sm outline outline-1 outline-text" : ""}`} style={{ justifyContent: side === "in" ? "flex-start" : "flex-end" }}>
      <Handle type={side === "in" ? "target" : "source"} position={pos} id={port.name}
        className="!size-3 !border-0 !bg-transparent" />
      <PortShape type={port.type} connected={wired} state={missing ? "missing" : "normal"} />
      <span>{port.name}</span>
      {missing && <span className="text-down">{MISSING_INPUT_TEXT}</span>}
    </div>
  );
}

export function NodeCard({ data, selected }: NodeProps<Node<NodeCardData>>) {
  const { def, wiredInputs, wiredOutputs, runStatus, issue } = data;
  const errText = (data.runError ?? "").slice(0, 60);
  const statusText = runStatus === "ok" && data.runMs !== undefined ? `✓ ${data.runMs} ms` : runStatus ? STATUS_TEXT[runStatus] : "";
  const bad = runStatus === "error" || Boolean(issue);
  const missingRequired = def.inputs.some((p) => p.required && !wiredInputs.has(p.name));
  return (
    <div onDoubleClick={data.onOpen}
      className={`min-w-44 rounded-sm border bg-surface p-2 ${selected ? "border-text" : "border-border"} ${missingRequired ? "border-dashed" : ""} ${bad ? "border-2 border-down" : ""} ${runStatus === "running" ? "animate-pulse" : ""} ${runStatus === "skipped" ? "opacity-50" : ""}`}
      title={data.runError || issue}>
      <div className="flex items-center justify-between text-sm">
        <span>{def.label}</span>
        {runStatus && <span className="num text-xs">{statusText}</span>}
      </div>
      {runStatus === "error" && errText && <div className="text-xs text-down">{errText}</div>}
      {issue && <div role="alert" className="text-xs text-down">⚠ {issue}</div>}
      <div className="flex justify-between gap-3">
        <div>{def.inputs.map((p) => <PortRow key={p.name} port={p} side="in" wired={wiredInputs.has(p.name)} highlight={data.portHighlight?.[`in:${p.name}`]} />)}</div>
        <div>{def.outputs.map((p) => <PortRow key={p.name} port={p} side="out" wired={wiredOutputs.has(p.name)} highlight={data.portHighlight?.[`out:${p.name}`]} />)}</div>
      </div>
    </div>
  );
}
