import { useQueryClient } from "@tanstack/react-query";
import { AlertTriangle, CheckCircle2, KeyRound, PowerOff } from "lucide-react";
import { useState } from "react";
import { getAdminListIntegrationsQueryKey, useAdminListIntegrations, useAdminPatchIntegration } from "@/lib/api/gen/admin/admin";
import type { Integration } from "@/lib/api/gen/model";
import { ProviderConfigModal } from "./ProviderConfigModal";

const STATE: Record<string, { label: string; Icon: typeof CheckCircle2 }> = {
  ready: { label: "Sẵn sàng", Icon: CheckCircle2 },
  needs_key: { label: "Cần khóa", Icon: KeyRound },
  disabled: { label: "Đang tắt", Icon: PowerOff },
  error: { label: "Lỗi", Icon: AlertTriangle },
};

export function IntegrationsPage() {
  const qc = useQueryClient();
  const { data, isLoading } = useAdminListIntegrations({ query: { refetchInterval: 30_000 } });
  const patch = useAdminPatchIntegration();
  const [editing, setEditing] = useState<Integration | null>(null);
  const toggle = async (p: Integration, enabled: boolean) => {
    await patch.mutateAsync({ id: p.id, data: { enabled } });
    await qc.invalidateQueries({ queryKey: getAdminListIntegrationsQueryKey() });
  };
  return (
    <div className="flex flex-col gap-4 p-6 text-text">
      <h1 className="text-lg font-medium">Nguồn dữ liệu</h1>
      {isLoading && <p className="text-sm text-text-muted">Đang tải…</p>}
      <ul className="grid gap-3 md:grid-cols-2">
        {(data?.items ?? []).map((p) => {
          const s = STATE[p.state] ?? STATE.error;
          return (
            <li key={p.id} className="flex flex-col gap-2 rounded-md border border-border bg-surface p-4">
              <div className="flex items-center gap-2">
                <span className="font-medium">{p.label}</span>
                <span className="text-xs text-text-muted">{p.category}</span>
                <span className={`ml-auto flex items-center gap-1 text-xs ${p.state === "error" ? "text-down" : "text-text-muted"}`}>
                  <s.Icon size={14} strokeWidth={1.5} aria-hidden /> {s.label}
                </span>
              </div>
              <p className="text-xs text-text-muted">{p.capabilities.join(", ")}</p>
              {p.last_error && <p className="text-xs text-down">{p.last_error}</p>}
              <div className="mt-1 flex items-center gap-3">
                <label className="flex items-center gap-1 text-xs">
                  <input type="checkbox" aria-label={`Bật ${p.label}`} checked={p.enabled} onChange={(e) => toggle(p, e.target.checked)} /> Bật
                </label>
                <button type="button" className="ml-auto rounded-sm border border-border px-2 py-1 text-xs hover:bg-bg" onClick={() => setEditing(p)}>Cấu hình</button>
              </div>
            </li>
          );
        })}
      </ul>
      <ProviderConfigModal provider={editing} onClose={() => setEditing(null)} />
    </div>
  );
}
