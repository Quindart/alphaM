import { type ReactNode, useState } from "react";
import { DropdownMenu } from "radix-ui";
import { Maximize2, MoreHorizontal, X } from "lucide-react";
import { fmtStamp } from "../format";

export type FrameAction = { label: string; onSelect: () => void };

/** Bordered block: 32px header (title + ⋯), body, 12px muted footer "Nguồn: … · HH:mm dd.MM.yyyy". */
export function BlockFrame({ title, source, asof, actions = [], children, label }: {
  title?: string; source?: string; asof?: string; actions?: FrameAction[]; children: ReactNode; label?: string;
}) {
  const [zoom, setZoom] = useState(false);
  const stamp = fmtStamp(asof);
  const body = (
    <section aria-label={label ?? title} className="motion-safe:animate-in motion-safe:fade-in rounded-sm border border-border bg-bg duration-150">
      {(title || actions.length > 0) && (
        <header className="flex h-8 items-center gap-2 border-b border-border px-3">
          <span className="truncate text-xs font-medium">{title}</span>
          <DropdownMenu.Root>
            <DropdownMenu.Trigger aria-label="Tùy chọn khối" className="ml-auto rounded-sm p-1 text-text-muted hover:text-text focus-visible:ring-1 focus-visible:ring-primary outline-none">
              <MoreHorizontal size={14} strokeWidth={1.5} />
            </DropdownMenu.Trigger>
            <DropdownMenu.Portal>
              <DropdownMenu.Content align="end" sideOffset={4} className="z-50 min-w-40 rounded-sm border border-border-strong bg-surface-raised p-1 text-sm">
                <DropdownMenu.Item onSelect={() => setZoom(true)} className="flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1 outline-none data-[highlighted]:bg-border">
                  <Maximize2 size={12} strokeWidth={1.5} /> Phóng to
                </DropdownMenu.Item>
                {actions.map((a) => (
                  <DropdownMenu.Item key={a.label} onSelect={a.onSelect} className="cursor-pointer rounded-sm px-2 py-1 outline-none data-[highlighted]:bg-border">
                    {a.label}
                  </DropdownMenu.Item>
                ))}
              </DropdownMenu.Content>
            </DropdownMenu.Portal>
          </DropdownMenu.Root>
        </header>
      )}
      <div className="p-3">{children}</div>
      {(source || stamp) && (
        <footer className="border-t border-border px-3 py-1.5 text-xs text-text-muted">
          {source ? `Nguồn: ${source}` : ""}{source && stamp ? " · " : ""}{stamp}
        </footer>
      )}
    </section>
  );
  return (
    <>
      {body}
      {zoom && (
        <div role="dialog" aria-modal="true" aria-label={title ?? "Khối"} className="fixed inset-0 z-50 flex items-center justify-center bg-bg/80 p-8"
          onKeyDown={(e) => e.key === "Escape" && setZoom(false)}>
          <div className="relative w-full max-w-5xl">
            <button autoFocus aria-label="Đóng" onClick={() => setZoom(false)} className="absolute -top-7 right-0 text-text-muted hover:text-text">
              <X size={16} strokeWidth={1.5} />
            </button>
            {body}
          </div>
        </div>
      )}
    </>
  );
}

export function downloadCSV(filename: string, header: string[], rows: unknown[][]) {
  const esc = (v: unknown) => {
    const s = v == null ? "" : String(v);
    return /[",\n]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s;
  };
  const csv = [header, ...rows].map((r) => r.map(esc).join(",")).join("\n");
  const url = URL.createObjectURL(new Blob(["﻿" + csv], { type: "text/csv;charset=utf-8" }));
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  a.click();
  URL.revokeObjectURL(url);
}

export const slug = (s: string) => s.normalize("NFD").replace(/[̀-ͯ]/g, "").replace(/đ/gi, "d").replace(/[^a-z0-9]+/gi, "-").replace(/^-|-$/g, "").toLowerCase() || "du-lieu";
