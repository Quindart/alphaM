import { useQueryClient } from "@tanstack/react-query";
import { X } from "lucide-react";
import { Dialog } from "radix-ui";
import { useState } from "react";
import { getAdminListIntegrationsQueryKey, useAdminSaveIntegration, useAdminTestIntegration } from "@/lib/api/gen/admin/admin";
import type { Integration, IntegrationField, TestIntegrationResult } from "@/lib/api/gen/model";
import { ApiError } from "@/lib/api/fetcher";
import type { JsonSchema, JsonSchemaProp } from "../pipelines/api/catalog";
import { SchemaForm } from "../pipelines/panel/SchemaForm";
import { buildSavePayload, type SecretEdit } from "./payload";

const isSecret = (f: IntegrationField) => f.type === "secret" || f.type === "secret_multiline";
const input = "h-8 w-full rounded-sm border border-border bg-surface px-2 text-sm";
const btn = "rounded-sm border border-border px-2 py-1 text-xs text-text hover:bg-surface";

function toProp(f: IntegrationField): JsonSchemaProp {
  const base: JsonSchemaProp = { title: f.label, description: f.help, default: f.default };
  switch (f.type) {
    case "int": return { ...base, type: "integer" };
    case "enum": return { ...base, type: "string", enum: f.options ?? [] };
    case "list": return { ...base, type: "array", items: { type: "string" } };
    default: return { ...base, type: "string" };
  }
}

export function ProviderConfigModal({ provider, onClose }: { provider: Integration | null; onClose: () => void }) {
  return (
    <Dialog.Root open={provider !== null} onOpenChange={(v) => { if (!v) onClose(); }}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-40 bg-bg/70" />
        <Dialog.Content className="fixed left-1/2 top-1/2 z-50 flex max-h-[85vh] w-full max-w-md -translate-x-1/2 -translate-y-1/2 flex-col overflow-y-auto rounded-md border border-border bg-surface p-5 text-text outline-none">
          {provider && <ModalBody key={provider.id} provider={provider} onClose={onClose} />}
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}

function ModalBody({ provider, onClose }: { provider: Integration; onClose: () => void }) {
  const qc = useQueryClient();
  const [form, setForm] = useState<Record<string, unknown>>({ ...provider.config });
  const [modes, setModes] = useState<Record<string, "keep" | "clear" | "change">>({});
  const [typed, setTyped] = useState<Record<string, string>>({});
  const [enabled, setEnabled] = useState(provider.enabled);
  const [result, setResult] = useState<TestIntegrationResult | null>(null);
  const [error, setError] = useState("");
  const save = useAdminSaveIntegration();
  const test = useAdminTestIntegration();

  const plain = provider.fields.filter((f) => !isSecret(f));
  const schema: JsonSchema = { type: "object", properties: Object.fromEntries(plain.map((f) => [f.key, toProp(f)])) };

  const payload = () => {
    const edits: Record<string, SecretEdit> = {};
    for (const f of provider.fields.filter(isSecret)) {
      const m = modes[f.key] ?? "keep";
      edits[f.key] = m === "change" ? { kind: "set", value: typed[f.key] ?? "" } : { kind: m };
    }
    return buildSavePayload(provider.fields, form, edits, enabled);
  };
  const message = (e: unknown) => (e instanceof ApiError ? e.problem.detail || e.message : e instanceof Error ? e.message : "Lỗi không xác định");

  const onTest = async () => {
    setResult(null); setError("");
    try { setResult(await test.mutateAsync({ id: provider.id, data: payload() })); } catch (e) { setError(message(e)); }
  };
  const onSave = async () => {
    setError("");
    try {
      await save.mutateAsync({ id: provider.id, data: payload() });
      await qc.invalidateQueries({ queryKey: getAdminListIntegrationsQueryKey() });
      onClose();
    } catch (e) { setError(message(e)); }
  };

  return (
    <>
      <div className="mb-3 flex items-center">
        <Dialog.Title className="text-base font-medium">{provider.label}</Dialog.Title>
        <Dialog.Close aria-label="Đóng" className="ml-auto text-text-muted hover:text-text"><X size={16} strokeWidth={1.5} /></Dialog.Close>
      </div>
      <Dialog.Description className="mb-4 text-xs text-text-muted">Cấu hình khóa và tham số kết nối cho nguồn dữ liệu này.</Dialog.Description>
      <div className="flex flex-col gap-3">
        {provider.fields.filter(isSecret).map((f) => {
          const last4 = provider.secrets[f.key];
          const mode = modes[f.key] ?? "keep";
          const setMode = (m: "keep" | "clear" | "change") => setModes({ ...modes, [f.key]: m });
          return (
            <div key={f.key} className="flex flex-col gap-1 text-sm">
              <span>{f.label}{f.required ? " *" : ""}</span>
              {f.help && <span className="text-xs text-text-muted">{f.help}</span>}
              {mode === "change" || (!last4 && mode !== "clear") ? (
                f.type === "secret_multiline"
                  ? <textarea aria-label={f.label} className={`${input} h-24 py-1`} value={typed[f.key] ?? ""} onChange={(e) => { setTyped({ ...typed, [f.key]: e.target.value }); if (mode !== "change") setMode("change"); }} />
                  : <input aria-label={f.label} type="password" autoComplete="off" className={input} value={typed[f.key] ?? ""} onChange={(e) => { setTyped({ ...typed, [f.key]: e.target.value }); if (mode !== "change") setMode("change"); }} />
              ) : (
                <div className="flex items-center gap-2">
                  <span className="text-xs text-text-muted">{mode === "clear" ? "Sẽ xóa khi lưu" : `Đã lưu: ••••${last4}`}</span>
                  <button type="button" className={btn} onClick={() => setMode("change")}>Đổi</button>
                  {mode !== "clear" && <button type="button" className={btn} onClick={() => setMode("clear")}>Xóa</button>}
                  {mode === "clear" && <button type="button" className={btn} onClick={() => setMode("keep")}>Hoàn tác</button>}
                </div>
              )}
            </div>
          );
        })}
        <SchemaForm schema={schema} value={form} onChange={setForm} />
        <label className="flex items-center gap-2 text-sm">
          <input type="checkbox" checked={enabled} onChange={(e) => setEnabled(e.target.checked)} /> Bật nguồn này
        </label>
      </div>
      <div aria-live="polite" className="mt-3 min-h-5 text-sm">
        {result?.ok && <span>{`✓ Kết nối được · ${result.latency_ms ?? 0} ms`}</span>}
        {result && !result.ok && <span className="text-down">{`✗ ${result.error ?? "Không kết nối được"}`}</span>}
        {error && <span className="text-down">{error}</span>}
      </div>
      <div className="mt-3 flex justify-end gap-2">
        <button type="button" className={btn} disabled={test.isPending} onClick={onTest}>Kiểm tra kết nối</button>
        <button type="button" className="rounded-sm bg-text px-3 py-1 text-xs text-bg" disabled={save.isPending} onClick={onSave}>Lưu</button>
      </div>
    </>
  );
}
