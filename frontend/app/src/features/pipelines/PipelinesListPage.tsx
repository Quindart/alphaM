import { useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { Switch } from "radix-ui";
import { Pencil, Plus, Trash2 } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { ApiError } from "@/lib/api/fetcher";
import { getAdminListPipelinesQueryKey, useAdminCreatePipeline, useAdminDeletePipeline, useAdminListPipelines, useAdminPatchPipeline } from "@/lib/api/gen/admin/admin";
import type { Pipeline } from "@/lib/api/gen/model";
import { fmtShort } from "@/features/chat/format";

const th = "h-8 border-b border-border px-2 text-left text-xs font-normal text-text-muted";
const td = "h-10 border-b border-border px-2 text-sm";

export function PipelinesListPage() {
  const qc = useQueryClient();
  const navigate = useNavigate();
  const openEditor = (id: string) => void navigate({ to: "/admin/pipelines/$id", params: { id } });
  const q = useAdminListPipelines({ query: { refetchInterval: 30_000 } });
  const refresh = () => qc.invalidateQueries({ queryKey: getAdminListPipelinesQueryKey() });
  const onError = (e: unknown) => toast.error(e instanceof ApiError ? e.message : "Thao tác thất bại");
  const create = useAdminCreatePipeline({ mutation: { onSuccess: (p) => { void refresh(); openEditor(p.id); }, onError } });
  const patch = useAdminPatchPipeline({ mutation: { onSuccess: refresh, onError } });
  const del = useAdminDeletePipeline({ mutation: { onSuccess: refresh, onError } });

  const items: Pipeline[] = q.data?.items ?? [];
  const remove = (p: Pipeline) => {
    if (window.confirm(`Xóa pipeline "${p.title}"? Không thể hoàn tác.`)) del.mutate({ id: p.id });
  };

  return (
    <div className="mx-auto max-w-5xl p-6">
      <div className="mb-4 flex items-center gap-2">
        <h1 className="text-base font-medium">Pipeline</h1>
        <Button size="sm" variant="outline" className="ml-auto" disabled={create.isPending} onClick={() => create.mutate({ data: { template: "market_overview" } })}><Plus size={12} /> Tạo từ Tổng quan thị trường</Button>
        <Button size="sm" disabled={create.isPending} onClick={() => create.mutate({ data: { template: "symbol_analysis" } })}><Plus size={12} /> Tạo pipeline</Button>
      </div>
      <table className="w-full border-collapse">
        <thead><tr>
          <th className={th}>Tên</th><th className={th}>Slug</th><th className={th}>Dùng trong chat</th>
          <th className={th}>Lần chạy cuối</th><th className={`${th} w-20`}><span className="sr-only">Thao tác</span></th>
        </tr></thead>
        <tbody>
          {items.map((p) => (
            <tr key={p.id}>
              <td className={td}>{p.title}</td>
              <td className={`${td} num text-text-muted`}>{p.slug}</td>
              <td className={td}>
                <Switch.Root checked={p.enabled_for_chat} aria-label={`Dùng trong chat: ${p.title}`} onCheckedChange={(v) => patch.mutate({ id: p.id, data: { enabled_for_chat: v } })}
                  className="relative h-4 w-7 rounded-sm border border-border-strong data-[state=checked]:bg-primary outline-none focus-visible:ring-1 focus-visible:ring-primary focus-visible:ring-offset-2 focus-visible:ring-offset-bg">
                  <Switch.Thumb className="block h-3 w-3 translate-x-0.5 rounded-[1px] bg-text-muted transition-transform motion-reduce:transition-none data-[state=checked]:translate-x-3 data-[state=checked]:bg-bg" />
                </Switch.Root>
              </td>
              <td className={`${td} text-text-muted`}>{p.last_run_status ? `${p.last_run_status}${p.last_run_at ? ` · ${fmtShort(p.last_run_at)}` : ""}` : "—"}</td>
              <td className={td}>
                <div className="flex gap-1">
                  <button aria-label={`Mở trình chỉnh sửa: ${p.title}`} onClick={() => openEditor(p.id)} className="rounded-sm p-1 text-text-muted hover:text-text outline-none focus-visible:ring-1 focus-visible:ring-primary"><Pencil size={14} /></button>
                  <button aria-label={`Xóa: ${p.title}`} onClick={() => remove(p)} className="rounded-sm p-1 text-text-muted hover:text-down outline-none focus-visible:ring-1 focus-visible:ring-primary"><Trash2 size={14} /></button>
                </div>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      {items.length === 0 && !q.isLoading && <p className="py-8 text-sm text-text-muted">Chưa có pipeline nào.</p>}
    </div>
  );
}
