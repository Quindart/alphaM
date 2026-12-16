import { type DragEvent, type KeyboardEvent, useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { DropdownMenu, Switch } from "radix-ui";
import { CircleCheck, CircleDashed, CircleSlash, GripVertical, MoreHorizontal, Plus, TimerReset, Wallet } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { ApiError } from "@/lib/api/fetcher";
import { adminTestLLMKey, getAdminListLLMKeysQueryKey, useAdminDeleteLLMKey, useAdminListLLMKeys, useAdminReorderLLMKeys, useAdminUpdateLLMKey } from "@/lib/api/gen/admin/admin";
import type { LLMKey } from "@/lib/api/gen/model";
import { fmtCompact, fmtShort } from "@/features/chat/format";
import { AddKeysSheet } from "./add-keys-sheet";
import { mask } from "./parse";

const th = "h-8 border-b border-border px-2 text-left text-xs font-normal text-text-muted";
const td = "h-10 border-b border-border px-2 text-sm";
const menuItem = "cursor-pointer rounded-sm px-2 py-1 outline-none data-[highlighted]:bg-border";

const pad = (n: number) => String(n).padStart(2, "0");
const hhmm = (iso: string) => { const d = new Date(iso); return `${pad(d.getHours())}:${pad(d.getMinutes())}`; };

/** Status = icon + words, never colour alone (spec §5). */
export function StatusCell({ k }: { k: LLMKey }) {
  const cooling = k.cooldown_until && new Date(k.cooldown_until) > new Date();
  switch (k.status) {
    case "ok": return <span className="inline-flex items-center gap-1.5"><CircleCheck size={12} /> Hoạt động</span>;
    case "cooldown": return <span className="inline-flex items-center gap-1.5"><TimerReset size={12} /> {cooling ? `Tạm nghỉ đến ${hhmm(k.cooldown_until!)}` : "Tạm nghỉ"}</span>;
    case "quota_exhausted": return <span className="inline-flex items-center gap-1.5"><Wallet size={12} /> Hết hạn mức{cooling ? ` · thử lại ${hhmm(k.cooldown_until!)}` : ""}</span>;
    case "invalid": return <span className="inline-flex items-center gap-1.5 text-text-muted"><CircleSlash size={12} /> Không hợp lệ{k.last_error ? ` (${k.last_error})` : ""}</span>;
    default: return <span className="inline-flex items-center gap-1.5 text-text-muted"><CircleDashed size={12} /> Chưa kiểm tra</span>;
  }
}

export function LLMKeysPage() {
  const qc = useQueryClient();
  const q = useAdminListLLMKeys({ query: { refetchInterval: 30_000 } });
  const refresh = () => qc.invalidateQueries({ queryKey: getAdminListLLMKeysQueryKey() });
  const onError = (e: unknown) => toast.error(e instanceof ApiError ? e.message : "Thao tác thất bại");
  const update = useAdminUpdateLLMKey({ mutation: { onSuccess: refresh, onError } });
  const del = useAdminDeleteLLMKey({ mutation: { onSuccess: refresh, onError } });
  const reorder = useAdminReorderLLMKeys({ mutation: { onSettled: refresh, onError } });
  const [adding, setAdding] = useState(false);
  const [testing, setTesting] = useState<Set<string>>(new Set());
  const [order, setOrder] = useState<string[] | null>(null); // local order while dragging / keyboard-moving
  const [grabbed, setGrabbed] = useState<string | null>(null);
  const [dragId, setDragId] = useState<string | null>(null);
  const [live, setLive] = useState("");

  const keys = q.data?.items ?? [];
  const byId = new Map(keys.map((k) => [k.id, k]));
  const rows = (order ?? keys.map((k) => k.id)).flatMap((id) => (byId.has(id) ? [byId.get(id)!] : []));

  if (q.error instanceof ApiError && q.error.problem.code === "secrets_not_configured") {
    return <div className="p-6 text-sm text-text-muted">Chưa cấu hình INTEGRATIONS_MASTER_KEY trên máy chủ nên chưa thể lưu khóa. Xem deploy/README.md.</div>;
  }

  const commit = (ids: string[]) => {
    setOrder(ids);
    if (ids.join() !== keys.map((k) => k.id).join()) reorder.mutate({ data: { ids } }, { onSettled: () => setOrder(null) });
    else setOrder(null);
  };
  const move = (ids: string[], id: string, to: number) => {
    const next = ids.filter((x) => x !== id);
    next.splice(Math.max(0, Math.min(to, next.length)), 0, id);
    return next;
  };

  async function test(ids: string[]) {
    setTesting((s) => new Set([...s, ...ids]));
    for (const id of ids) {
      try {
        const r = await adminTestLLMKey({ id });
        if (!r.ok && ids.length === 1) toast.error(`Kiểm tra thất bại: ${r.error || r.status}`);
      } catch (e) {
        onError(e);
      } finally {
        setTesting((s) => { const n = new Set(s); n.delete(id); return n; });
      }
    }
    void refresh();
  }

  const rename = (k: LLMKey) => {
    const label = window.prompt("Nhãn mới", k.label)?.trim();
    if (label && label !== k.label) update.mutate({ id: k.id, data: { label: label.slice(0, 60) } });
  };
  const remove = (k: LLMKey) => {
    if (window.confirm(`Xóa khóa "${k.label}" (${mask(k.last4)})? Không thể hoàn tác.`)) del.mutate({ id: k.id });
  };

  // Keyboard reorder: Space picks up, ↑/↓ moves, Space drops, Esc cancels.
  const onHandleKey = (e: KeyboardEvent, k: LLMKey, index: number) => {
    const ids = rows.map((r) => r.id);
    if (e.key === " " || e.key === "Enter") {
      e.preventDefault();
      if (grabbed === k.id) { setGrabbed(null); setLive(`Đã thả ${k.label} ở vị trí ${index + 1}`); commit(ids); }
      else { setGrabbed(k.id); setOrder(ids); setLive(`Đã chọn ${k.label}. Dùng mũi tên lên xuống để di chuyển, Space để thả.`); }
    } else if (grabbed === k.id && (e.key === "ArrowUp" || e.key === "ArrowDown")) {
      e.preventDefault();
      const to = index + (e.key === "ArrowUp" ? -1 : 1);
      setOrder(move(ids, k.id, to));
      setLive(`${k.label}: vị trí ${Math.max(1, Math.min(to + 1, ids.length))}`);
      requestAnimationFrame(() => document.getElementById(`grip-${k.id}`)?.focus());
    } else if (e.key === "Escape" && grabbed) {
      setGrabbed(null); setOrder(null); setLive("Đã hủy đổi thứ tự");
    }
  };
  const onDragOver = (e: DragEvent, overId: string) => {
    e.preventDefault();
    if (!dragId || dragId === overId) return;
    const ids = rows.map((r) => r.id);
    setOrder(move(ids, dragId, ids.indexOf(overId)));
  };

  return (
    <div className="mx-auto max-w-5xl p-6">
      <div className="mb-1 flex items-center gap-2">
        <h1 className="text-base font-medium">Anthropic</h1>
        <Button size="sm" variant="outline" className="ml-auto" disabled={keys.length === 0 || testing.size > 0} onClick={() => test(keys.filter((k) => k.enabled).map((k) => k.id))}>Kiểm tra tất cả</Button>
        <Button size="sm" onClick={() => setAdding(true)}><Plus size={12} /> Thêm khóa</Button>
      </div>
      <p className="mb-6 text-xs text-text-muted">Model trò chuyện <span className="num">claude-opus-5-5</span> · đặt tiêu đề <span className="num">claude-haiku-5-5</span></p>

      <div className="mb-2 flex items-baseline">
        <h2 className="text-sm">Khóa API · {keys.length}</h2>
        <span className="ml-auto text-xs text-text-muted">Thứ tự = ưu tiên. Kéo ⠿ hoặc chọn ⠿ rồi dùng Space, ↑/↓ để đổi thứ tự.</span>
      </div>
      <p aria-live="assertive" className="sr-only">{live}</p>
      <table className="w-full border-collapse">
        <thead><tr>
          <th className={`${th} w-8`}><span className="sr-only">Thứ tự</span></th>
          <th className={th}>Nhãn</th><th className={th}>Khóa</th><th className={th}>Trạng thái</th>
          <th className={`${th} text-right`}>Hôm nay</th><th className={`${th} text-right`}>Lần cuối</th><th className={`${th} w-12`}>Bật</th><th className={`${th} w-8`} />
        </tr></thead>
        <tbody>
          {rows.map((k, i) => (
            <tr key={k.id} draggable onDragStart={() => { setDragId(k.id); setOrder(rows.map((r) => r.id)); }}
              onDragOver={(e) => onDragOver(e, k.id)} onDragEnd={() => { if (dragId) commit(rows.map((r) => r.id)); setDragId(null); }}
              className={`${dragId === k.id || grabbed === k.id ? "bg-surface-raised" : ""} ${k.enabled ? "" : "text-text-muted"}`}>
              <td className={td}>
                <button id={`grip-${k.id}`} aria-label={`Đổi thứ tự ${k.label}`} aria-pressed={grabbed === k.id} onKeyDown={(e) => onHandleKey(e, k, i)}
                  className="cursor-grab rounded-sm p-0.5 text-text-muted hover:text-text focus-visible:outline focus-visible:outline-1 focus-visible:outline-primary">
                  <GripVertical size={14} />
                </button>
              </td>
              <td className={td}>{k.label}</td>
              <td className={`${td} num`}>{mask(k.last4)}</td>
              <td className={td}>{testing.has(k.id) ? <span className="text-text-muted">Đang kiểm tra…</span> : <StatusCell k={k} />}</td>
              <td className={`${td} num text-right`}>{k.requests_today ? `${fmtCompact(k.requests_today)} · ${fmtCompact(k.tokens_today)} tk` : "0"}</td>
              <td className={`${td} num text-right`}>{fmtShort(k.last_used_at) || "—"}</td>
              <td className={td}>
                <Switch.Root checked={k.enabled} aria-label={`Bật ${k.label}`} onCheckedChange={(v) => update.mutate({ id: k.id, data: { enabled: v } })}
                  className="relative h-4 w-7 rounded-sm border border-border-strong data-[state=checked]:bg-primary outline-none focus-visible:ring-1 focus-visible:ring-primary focus-visible:ring-offset-2 focus-visible:ring-offset-bg">
                  <Switch.Thumb className="block h-3 w-3 translate-x-0.5 rounded-[1px] bg-text-muted transition-transform motion-reduce:transition-none data-[state=checked]:translate-x-3 data-[state=checked]:bg-bg" />
                </Switch.Root>
              </td>
              <td className={td}>
                <DropdownMenu.Root>
                  <DropdownMenu.Trigger aria-label={`Tùy chọn ${k.label}`} className="rounded-sm p-1 text-text-muted hover:text-text outline-none focus-visible:ring-1 focus-visible:ring-primary">
                    <MoreHorizontal size={14} />
                  </DropdownMenu.Trigger>
                  <DropdownMenu.Portal>
                    <DropdownMenu.Content align="end" sideOffset={4} className="z-50 min-w-32 rounded-sm border border-border-strong bg-surface-raised p-1 text-sm">
                      <DropdownMenu.Item className={menuItem} onSelect={() => test([k.id])}>Kiểm tra</DropdownMenu.Item>
                      <DropdownMenu.Item className={menuItem} onSelect={() => rename(k)}>Đổi nhãn</DropdownMenu.Item>
                      <DropdownMenu.Item className={menuItem} onSelect={() => remove(k)}>Xóa</DropdownMenu.Item>
                    </DropdownMenu.Content>
                  </DropdownMenu.Portal>
                </DropdownMenu.Root>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      {keys.length === 0 && !q.isLoading && (
        <p className="py-8 text-sm text-text-muted">Chưa có khóa nào. AI sẽ không trả lời cho tới khi có ít nhất một khóa hoạt động.</p>
      )}
      <AddKeysSheet open={adding} onOpenChange={setAdding} onSaved={() => { void refresh(); toast("Đã lưu khóa"); }} />
    </div>
  );
}
