import { useState } from "react";
import { Check, ChevronRight, Circle, X } from "lucide-react";
import type { ToolStep } from "../types";
import { fmtSecs } from "../format";

/** "▸ Đã dùng N công cụ · x,xs" — expands to each step; stays open while a step is running. */
export function ToolsPart({ steps }: { steps: ToolStep[] }) {
  const running = steps.some((s) => s.status === "running");
  const [open, setOpen] = useState(false);
  const total = steps.reduce((a, s) => a + (s.ms ?? 0), 0);
  const expanded = open || running;
  return (
    <div className="text-xs text-text-muted">
      <button aria-expanded={expanded} onClick={() => setOpen((v) => !v)} className="inline-flex items-center gap-1 hover:text-text">
        <ChevronRight size={12} className={`transition-transform motion-reduce:transition-none ${expanded ? "rotate-90" : ""}`} />
        {running ? "Đang dùng công cụ…" : `Đã dùng ${steps.length} công cụ${total ? ` · ${fmtSecs(total)}` : ""}`}
      </button>
      {expanded && (
        <ul className="mt-1 space-y-0.5 pl-4">
          {steps.map((s) => (
            <li key={s.id} className="flex items-center gap-1.5">
              {s.status === "running" ? <Circle size={10} className="motion-safe:animate-pulse" /> : s.status === "done" ? <Check size={10} /> : <X size={10} />}
              <span>{s.status === "running" ? `${s.label}…` : s.label}</span>
              {s.status !== "running" && s.ms ? <span className="num">{fmtSecs(s.ms)}</span> : null}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
