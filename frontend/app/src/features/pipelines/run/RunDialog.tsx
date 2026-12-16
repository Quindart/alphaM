import { useState } from "react";
import { Dialog } from "radix-ui";
import { Button } from "@/components/ui/button";
import { SchemaForm } from "../panel/SchemaForm";
import type { JsonSchema } from "../api/catalog";

export type ParamSpec = { name: string; kind: "string" | "int" | "symbol" | "symbols"; default?: unknown; required: boolean; description?: string };

const schemaFor = (params: ParamSpec[]): JsonSchema => ({
  type: "object",
  properties: Object.fromEntries(params.map((p) => [p.name, {
    type: p.kind === "int" ? "integer" : "string",
    title: p.name,
    description: p.description || (p.kind === "symbols" ? "Nhiều mã, ngăn cách bằng dấu phẩy" : undefined),
    default: p.default,
  }])),
});

const coerce = (params: ParamSpec[], v: Record<string, unknown>) => {
  const out: Record<string, unknown> = {};
  for (const p of params) {
    const val = p.name in v ? v[p.name] : p.default;
    if (val === undefined || val === "") continue;
    out[p.name] = p.kind === "symbols" && typeof val === "string"
      ? val.split(",").map((x) => x.trim()).filter(Boolean)
      : val;
  }
  return out;
};

export function RunDialog({ open, params, onSubmit, onClose }: {
  open: boolean; params: ParamSpec[]; onSubmit: (values: Record<string, unknown>) => void; onClose: () => void;
}) {
  const [values, setValues] = useState<Record<string, unknown>>({});
  const missing = params.some((p) => {
    const v = p.name in values ? values[p.name] : p.default;
    return p.required && (v === undefined || v === null || v === "");
  });
  return (
    <Dialog.Root open={open} onOpenChange={(o) => !o && onClose()}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 bg-black/40" />
        <Dialog.Content className="fixed left-1/2 top-1/2 w-96 -translate-x-1/2 -translate-y-1/2 rounded-sm border border-border bg-surface p-4 text-text">
          <Dialog.Title className="mb-3 text-sm font-medium">Chạy pipeline</Dialog.Title>
          <Dialog.Description className="sr-only">Nhập tham số cho lần chạy</Dialog.Description>
          <SchemaForm schema={schemaFor(params)} value={values} onChange={setValues} />
          <div className="mt-4 flex justify-end gap-2">
            <Button size="sm" variant="outline" onClick={onClose}>Hủy</Button>
            <Button size="sm" disabled={missing} onClick={() => onSubmit(coerce(params, values))}>Chạy</Button>
          </div>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
