import { useState } from "react";
import { Dialog, Tabs } from "radix-ui";
import { Check, Loader2, X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { ApiError } from "@/lib/api/fetcher";
import { adminCreateLLMKeys, adminTestLLMKey } from "@/lib/api/gen/admin/admin";
import type { TestLLMKeyResult } from "@/lib/api/gen/model";
import { type DraftKey, keyFormatError, parseBulk } from "./parse";

type Result = { state: "testing" } | { state: "done"; res: TestLLMKeyResult } | { state: "error"; message: string };

const tab = "h-8 border-b px-1 text-sm text-text-muted data-[state=active]:border-primary data-[state=active]:text-text border-transparent";
const input = "h-8 w-full rounded-sm border border-border bg-transparent px-2 text-sm outline-none focus:border-border-strong";

export const STATUS_TEXT: Record<string, string> = {
  ok: "Hoạt động", invalid: "Không hợp lệ", quota_exhausted: "Hết hạn mức", cooldown: "Tạm nghỉ", error: "Không kết nối được", untested: "Chưa kiểm tra",
};

export function AddKeysSheet({ open, onOpenChange, onSaved }: { open: boolean; onOpenChange: (v: boolean) => void; onSaved: () => void }) {
  const [mode, setMode] = useState<"one" | "bulk">("one");
  const [label, setLabel] = useState("");
  const [key, setKey] = useState("");
  const [bulk, setBulk] = useState("");
  const [results, setResults] = useState<Record<string, Result>>({});
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const drafts: DraftKey[] = mode === "one"
    ? (key.trim() ? [{ line: 1, label: label.trim(), key: key.trim(), error: keyFormatError(key.trim()) }] : [])
    : parseBulk(bulk);
  // A draft is saveable when its format is valid and it did not fail a test (untested drafts are allowed).
  const failed = (d: DraftKey) => { const r = results[d.key]; return r?.state === "done" && !r.res.ok; };
  const saveable = drafts.filter((d) => !d.error && !failed(d));
  const testing = Object.values(results).some((r) => r.state === "testing");

  const reset = () => { setLabel(""); setKey(""); setBulk(""); setResults({}); setError(null); };

  async function testAll() {
    for (const d of drafts.filter((x) => !x.error)) {
      setResults((r) => ({ ...r, [d.key]: { state: "testing" } }));
      try {
        const res = await adminTestLLMKey({ key: d.key });
        setResults((r) => ({ ...r, [d.key]: { state: "done", res } }));
      } catch (e) {
        setResults((r) => ({ ...r, [d.key]: { state: "error", message: e instanceof ApiError ? e.message : "Lỗi kiểm tra" } }));
      }
    }
  }

  async function save() {
    setSaving(true);
    setError(null);
    try {
      await adminCreateLLMKeys({ keys: saveable.map((d) => ({ key: d.key, ...(d.label ? { label: d.label } : {}) })) });
      reset();
      onSaved();
      onOpenChange(false);
    } catch (e) {
      setError(e instanceof ApiError ? e.message : "Không lưu được khóa");
    } finally {
      setSaving(false);
    }
  }

  return (
    <Dialog.Root open={open} onOpenChange={(v) => { if (!v) reset(); onOpenChange(v); }}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-40 bg-bg/70" />
        <Dialog.Content className="fixed inset-y-0 right-0 z-50 flex w-full max-w-md flex-col border-l border-border bg-surface p-5 outline-none">
          <div className="mb-4 flex items-center">
            <Dialog.Title className="text-base font-medium">Thêm khóa Anthropic</Dialog.Title>
            <Dialog.Close aria-label="Đóng" className="ml-auto text-text-muted hover:text-text"><X size={16} strokeWidth={1.5} /></Dialog.Close>
          </div>
          <Dialog.Description className="mb-4 text-xs text-text-muted">
            Khóa được mã hóa khi lưu và không bao giờ hiển thị lại đầy đủ. Thứ tự thêm là thứ tự ưu tiên.
          </Dialog.Description>
          <Tabs.Root value={mode} onValueChange={(v) => { setMode(v as "one" | "bulk"); setResults({}); }} className="flex min-h-0 flex-1 flex-col">
            <Tabs.List aria-label="Cách thêm" className="mb-4 flex gap-4 border-b border-border">
              <Tabs.Trigger value="one" className={tab}>Một khóa</Tabs.Trigger>
              <Tabs.Trigger value="bulk" className={tab}>Nhiều khóa</Tabs.Trigger>
            </Tabs.List>
            <Tabs.Content value="one" className="space-y-3">
              <label className="block space-y-1 text-xs text-text-muted">Nhãn
                <input value={label} onChange={(e) => setLabel(e.target.value)} maxLength={60} placeholder="Ví dụ: Chính" className={`${input} text-text`} />
              </label>
              <label className="block space-y-1 text-xs text-text-muted">Khóa
                <input type="password" autoComplete="off" spellCheck={false} value={key} onChange={(e) => { setKey(e.target.value); setResults({}); }}
                  placeholder="sk-ant-…" className={`${input} num text-text`} aria-invalid={!!drafts[0]?.error} />
              </label>
              {drafts[0]?.error && <p className="text-xs text-text-muted">✕ {drafts[0].error}</p>}
              {drafts[0] && <ResultLine r={results[drafts[0].key]} />}
            </Tabs.Content>
            <Tabs.Content value="bulk" className="flex min-h-0 flex-1 flex-col gap-3">
              <textarea value={bulk} onChange={(e) => { setBulk(e.target.value); setResults({}); }} rows={6} spellCheck={false} aria-label="Danh sách khóa"
                placeholder={"Mỗi dòng: nhãn, khóa  hoặc chỉ  khóa\nChính, sk-ant-…\nsk-ant-…"}
                className="num w-full resize-y rounded-sm border border-border bg-transparent p-2 text-xs outline-none focus:border-border-strong" />
              <ul aria-label="Kết quả từng dòng" className="min-h-0 flex-1 space-y-1 overflow-y-auto text-xs">
                {drafts.map((d) => (
                  <li key={`${d.line}-${d.key}`} className="flex items-center gap-2">
                    <span className="num w-8 text-text-muted">#{d.line}</span>
                    <span className="truncate">{d.label || "(tự đặt nhãn)"}</span>
                    <span className="num text-text-muted">••••{d.key.slice(-4)}</span>
                    <span className="ml-auto">{d.error ? <span className="text-text-muted">✕ {d.error}</span> : <ResultLine r={results[d.key]} />}</span>
                  </li>
                ))}
              </ul>
            </Tabs.Content>
          </Tabs.Root>
          {error && <p role="alert" className="mt-3 text-xs text-text-muted">✕ {error}</p>}
          <div className="mt-4 flex items-center gap-2 border-t border-border pt-4">
            <span className="text-xs text-text-muted">{saveable.length} khóa sẽ được lưu</span>
            <Button variant="outline" size="sm" className="ml-auto" disabled={testing || drafts.every((d) => d.error)} onClick={testAll}>Kiểm tra</Button>
            <Button size="sm" disabled={saving || testing || saveable.length === 0} onClick={save}>Lưu</Button>
          </div>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}

function ResultLine({ r }: { r?: Result }) {
  if (!r) return null;
  if (r.state === "testing") return <span className="inline-flex items-center gap-1 text-xs text-text-muted"><Loader2 size={12} className="motion-safe:animate-spin" /> Đang kiểm tra</span>;
  if (r.state === "error") return <span className="text-xs text-text-muted">✕ {r.message}</span>;
  return r.res.ok
    ? <span className="inline-flex items-center gap-1 text-xs"><Check size={12} /> Hợp lệ</span>
    : <span className="text-xs text-text-muted">✕ {STATUS_TEXT[r.res.status] ?? r.res.status}{r.res.error ? ` (${r.res.error})` : ""}</span>;
}
