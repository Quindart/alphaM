import { useEffect, useMemo, useState } from "react";
import { Switch } from "radix-ui";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { ApiError } from "@/lib/api/fetcher";
import { useAdminGetPipeline, useAdminListIntegrations, useAdminPatchPipeline, useAdminUpdatePipeline } from "@/lib/api/gen/admin/admin";
import { ProviderConfigModal } from "../integrations/ProviderConfigModal";
import { useNodeCatalog } from "./api/catalog";
import { Palette } from "./canvas/Palette";
import { PipelineCanvas } from "./canvas/PipelineCanvas";
import { fromApiGraph, issuesByNode, toApiGraph, validateGraph, type GraphIssue } from "./graph/model";
import { usePipelineStore } from "./graph/store";
import { chartSchema } from "../chat/blocks/schemas";
import { ChartBlock } from "../chat/blocks/chart";
import { PropertiesPanel } from "./panel/PropertiesPanel";
import { RunDialog, type ParamSpec } from "./run/RunDialog";
import { useRunPipeline } from "./run/useRunPipeline";

type Block = { type?: string; payload?: Record<string, unknown> };

function BlockView({ block }: { block: Block }) {
  const p = block.payload ?? {};
  if (block.type === "table") {
    const cols = (Array.isArray(p.columns) ? p.columns : []) as string[];
    const rows = (Array.isArray(p.rows) ? p.rows : []) as unknown[][];
    return (
      <table className="border-collapse text-xs">
        <thead><tr>{cols.map((c) => <th key={c} className="border-b border-border px-2 text-left font-normal text-text-muted">{c}</th>)}</tr></thead>
        <tbody>{rows.map((r, i) => <tr key={i}>{r.map((v, j) => <td key={j} className="px-2">{String(v ?? "")}</td>)}</tr>)}</tbody>
      </table>
    );
  }
  if (block.type === "text") return <p className="whitespace-pre-wrap text-sm">{String(p.md ?? "")}</p>;
  if (block.type === "chart") {
    const parsed = chartSchema.safeParse(p);
    if (parsed.success) return <ChartBlock p={parsed.data} />;
  }
  return <pre className="text-xs text-text-muted">{JSON.stringify(p, null, 1)}</pre>;
}

export function PipelineEditorPage({ id }: { id: string }) {
  const q = useAdminGetPipeline(id);
  const catalogQ = useNodeCatalog();
  const catalog = useMemo(() => catalogQ.data ?? [], [catalogQ.data]);
  const catalogMap = useMemo(() => new Map(catalog.map((d) => [d.type, d])), [catalog]);
  const nodes = usePipelineStore((s) => s.nodes);
  const edges = usePipelineStore((s) => s.edges);
  const dirty = usePipelineStore((s) => s.dirty);
  const [savedVersion, setVersion] = useState<number | null>(null);
  const [chatOverride, setChat] = useState<boolean | null>(null);
  const version = savedVersion ?? q.data?.version ?? 0;
  const meta = { slug: q.data?.slug ?? "", title: q.data?.title ?? "", description: q.data?.description ?? "", chat: chatOverride ?? q.data?.enabled_for_chat ?? false };
  const [serverIssues, setServerIssues] = useState<GraphIssue[]>([]);
  const [runOpen, setRunOpen] = useState(false);
  const [providerId, setProviderOpen] = useState<string | null>(null);
  const integrationsQ = useAdminListIntegrations();
  const provider = providerId ? integrationsQ.data?.items.find((i) => i.id === providerId) ?? null : null;
  const openNode = (nodeId: string) => {
    const n = usePipelineStore.getState().nodes.find((x) => x.id === nodeId);
    const pid = n ? catalogMap.get(n.type)?.provider : null;
    if (pid) setProviderOpen(pid);
  };
  const run = useRunPipeline(id);

  useEffect(() => {
    const p = q.data;
    if (!p) return;
    const g = fromApiGraph(p.graph);
    usePipelineStore.getState().load(g.nodes, g.edges);
  }, [q.data]);

  const patch = useAdminPatchPipeline({ mutation: { onError: (e) => toast.error(e instanceof Error ? e.message : "Thao tác thất bại") } });
  const update = useAdminUpdatePipeline({
    mutation: {
      onSuccess: (p) => { usePipelineStore.getState().markSaved(); setVersion(p.version); setServerIssues([]); toast.success("Đã lưu"); },
      onError: (e) => {
        if (e instanceof ApiError && e.problem.code === "version_conflict") { toast.error("Pipeline đã bị sửa ở nơi khác, hãy tải lại"); return; }
        if (e instanceof ApiError && e.problem.code === "invalid_graph") {
          // The fetcher keeps the whole problem body, so the errors list is reachable here.
          const errs = ((e.problem as { errors?: Array<{ node_id: string; port: string; message: string }> }).errors ?? []);
          setServerIssues(errs.map((x) => ({ nodeId: x.node_id, port: x.port, message: x.message })));
          return;
        }
        toast.error(e instanceof Error ? e.message : "Lưu thất bại");
      },
    },
  });

  const issues = useMemo(() => validateGraph(catalogMap, nodes, edges), [catalogMap, nodes, edges]);
  const params = useMemo<ParamSpec[]>(() => nodes.filter((n) => n.type === "param").map((n) => ({
    name: String(n.config.name ?? ""), kind: (n.config.kind as ParamSpec["kind"]) ?? "string",
    default: n.config.default, required: Boolean(n.config.required), description: n.config.description as string | undefined,
  })).filter((p) => p.name), [nodes]);

  const save = () => update.mutate({ id, data: { version, slug: meta.slug, title: meta.title, description: meta.description, graph: toApiGraph(nodes, edges) } });
  const running = run.status === "running";
  const loading = q.isLoading || catalogQ.isLoading;
  const runIssues = useMemo(() => (run.status === "error" ? run.issues : []), [run.status, run.issues]);
  const shownIssues = useMemo(() => [...serverIssues, ...runIssues], [serverIssues, runIssues]);
  const canvasIssues = useMemo(() => issuesByNode(shownIssues.map((i) => ({ node_id: i.nodeId, port: i.port, message: i.message }))), [shownIssues]);
  const nodeLabel = (nid: string) => { const n = nodes.find((x) => x.id === nid); return n ? catalogMap.get(n.type)?.label ?? n.type : nid; };

  if (q.isError) return <div className="p-6 text-sm text-down">Không tải được pipeline</div>;
  return (
    <div className="flex h-full min-h-0 flex-col text-text">
      <header className="flex items-center gap-3 border-b border-border px-3 py-2">
        <h1 className="text-sm font-medium">{meta.title}</h1>
        <span className="num text-xs text-text-muted">v{version} · {dirty ? "chưa lưu" : "đã lưu"}</span>
        <label className="ml-auto flex items-center gap-2 text-xs">
          Dùng trong chat
          <Switch.Root checked={meta.chat} aria-label="Dùng trong chat"
            onCheckedChange={(v) => patch.mutate({ id, data: { enabled_for_chat: v } }, { onSuccess: () => setChat(v) })}
            className="relative h-4 w-7 rounded-sm border border-border-strong data-[state=checked]:bg-primary">
            <Switch.Thumb className="block h-3 w-3 translate-x-0.5 rounded-[1px] bg-text-muted transition-transform data-[state=checked]:translate-x-3 data-[state=checked]:bg-bg" />
          </Switch.Root>
        </label>
        {running
          ? <Button size="sm" variant="outline" onClick={() => void run.cancel()}>Dừng</Button>
          : <Button size="sm" disabled={loading || issues.length > 0 || dirty} title={dirty ? "Lưu trước khi chạy" : issues[0]?.message} onClick={() => (params.length ? setRunOpen(true) : void run.start({}))}>Chạy</Button>}
        {dirty && !running && <span className="text-xs text-text-muted">Lưu trước khi chạy</span>}
        <Button size="sm" variant="outline" disabled={!dirty || update.isPending} onClick={save}>Lưu</Button>
      </header>
      {issues.length > 0 && <div className="border-b border-border px-3 py-1 text-xs text-down">{issues[0].message}</div>}
      {shownIssues.length > 0 && (
        <ul className="border-b border-border px-3 py-1 text-xs text-down">
          {shownIssues.map((i, k) => <li key={k}>{nodeLabel(i.nodeId)} ({i.nodeId}): {i.message}</li>)}
        </ul>
      )}
      <div className="flex min-h-0 flex-1">
        <Palette catalog={catalog} />
        <div className="min-w-0 flex-1"><PipelineCanvas catalog={catalog} onNodeOpen={openNode} nodeRun={run.nodeRun} issues={canvasIssues} /></div>
        <div className="w-72 border-l border-border"><PropertiesPanel catalog={catalog} onOpenProvider={setProviderOpen} /></div>
      </div>
      <section aria-label="Kết quả" className="max-h-60 overflow-auto border-t border-border p-3">
        {run.status !== "idle" && (
          <div className="mb-2 flex flex-wrap gap-2 text-xs text-text-muted">
            <span>Trạng thái: {run.status}</span>
            {Object.entries(run.nodeStatus).map(([nid, st]) => <span key={nid}>{nodeLabel(nid)}: {st}</span>)}
            {run.error && <span className="text-down">{run.error}</span>}
          </div>
        )}
        {run.outputs.map((o, i) => <div key={i} className="mb-3"><BlockView block={o.block as Block} /></div>)}
      </section>
      <ProviderConfigModal provider={provider} onClose={() => setProviderOpen(null)} />
      <RunDialog open={runOpen} params={params} onClose={() => setRunOpen(false)} onSubmit={(v) => { setRunOpen(false); void run.start(v); }} />
    </div>
  );
}
