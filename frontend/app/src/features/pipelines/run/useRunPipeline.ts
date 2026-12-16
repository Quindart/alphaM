import { useCallback, useEffect, useRef, useState } from "react";
import { streamSSE, type SSEEvent } from "@/lib/sse";
import { customFetch } from "@/lib/api/fetcher";
import type { GraphIssue } from "../graph/model";

export type NodeRun = { status: "running" | "ok" | "error" | "skipped"; ms?: number; error?: string };

export type RunState = {
  nodeRun: Record<string, NodeRun>;
  status: "idle" | "running" | "done" | "error" | "cancelled";
  runId: string | null;
  nodeStatus: Record<string, "running" | "ok" | "error" | "skipped">;
  previews: Record<string, unknown>;
  outputs: Array<{ nodeId: string; block: unknown }>;
  issues: GraphIssue[];
  error: string;
};

export const initialRun = (): RunState => ({ status: "idle", runId: null, nodeRun: {}, nodeStatus: {}, previews: {}, outputs: [], issues: [], error: "" });

type Data = Record<string, unknown>;
const obj = (d: unknown): Data => (typeof d === "object" && d !== null ? (d as Data) : {});

/** Pure reducer for one SSE event. The page feeds every event through here. */
export function applyRunEvent(s: RunState, e: SSEEvent): RunState {
  const d = obj(e.data);
  switch (e.event) {
    case "run": return { ...s, status: "running", runId: String(d.run_id ?? "") };
    case "node_started": {
      const id = String(d.node_id);
      return { ...s, nodeStatus: { ...s.nodeStatus, [id]: "running" }, nodeRun: { ...s.nodeRun, [id]: { status: "running" } } };
    }
    case "node_finished": {
      const id = String(d.node_id);
      const previews = d.preview ? { ...s.previews, [id]: d.preview } : s.previews;
      const status = d.status as NodeRun["status"];
      const run: NodeRun = { status };
      if (typeof d.ms === "number") run.ms = d.ms;
      if (typeof d.error === "string" && d.error) run.error = d.error;
      return { ...s, previews, nodeStatus: { ...s.nodeStatus, [id]: status }, nodeRun: { ...s.nodeRun, [id]: run } };
    }
    case "output": return { ...s, outputs: [...s.outputs, { nodeId: String(d.node_id), block: d.block }] };
    case "invalid": {
      const errs = (Array.isArray(d.errors) ? d.errors : []) as Array<{ node_id: string; port: string; message: string }>;
      return { ...s, status: "error", issues: errs.map((x) => ({ nodeId: x.node_id, port: x.port, message: x.message })) };
    }
    case "done": return { ...s, status: d.status === "cancelled" ? "cancelled" : "done" };
    case "error": return { ...s, status: "error", error: String(d.detail ?? "lỗi khi chạy") };
    default: return s;
  }
}

export function useRunPipeline(pipelineId: string) {
  const [state, setState] = useState<RunState>(initialRun);
  const abort = useRef<AbortController | null>(null);
  const runIdRef = useRef<string | null>(null);

  useEffect(() => () => abort.current?.abort(), []);

  const start = useCallback(async (params: Record<string, unknown>) => {
    abort.current?.abort();
    const ctl = new AbortController();
    abort.current = ctl;
    runIdRef.current = null;
    setState({ ...initialRun(), status: "running" });
    try {
      await streamSSE(`/api/v1/admin/pipelines/${pipelineId}/run`, (ev) => {
        if (ev.event === "run") runIdRef.current = String(obj(ev.data).run_id ?? "");
        setState((s) => applyRunEvent(s, ev));
      }, ctl.signal, { method: "POST", body: JSON.stringify({ params }) });
    } catch (err) {
      if (!ctl.signal.aborted) setState((s) => ({ ...s, status: "error", error: err instanceof Error ? err.message : "lỗi mạng" }));
    }
  }, [pipelineId]);

  const cancel = useCallback(async () => {
    const id = runIdRef.current;
    if (!id) return;
    await customFetch(`/api/v1/admin/pipelines/runs/${id}/cancel`, { method: "POST" }).catch(() => {});
  }, []);

  return { ...state, start, cancel };
}
