import { TriangleAlert } from "lucide-react";
import { Button } from "@/components/ui/button";
import { fmtNum } from "../format";
import type { PlanPayload } from "./schemas";
import { BlockFrame } from "./frame";

export function PlanBlock({ p }: { p: PlanPayload }) {
  const cells: [string, string][] = [
    ["Vùng mua", `${fmtNum(p.entry_lo)} – ${fmtNum(p.entry_hi)}`],
    ["Cắt lỗ", fmtNum(p.stop)],
    ["Chốt lời 1", fmtNum(p.tp1)],
    ["Chốt lời 2", p.tp2 !== undefined ? fmtNum(p.tp2) : "—"],
  ];
  return (
    <BlockFrame title={`Kế hoạch · ${p.symbol}`}>
      <dl className="grid grid-cols-2 gap-px bg-border sm:grid-cols-4">
        {cells.map(([k, v]) => (
          <div key={k} className="bg-bg px-2 py-1.5">
            <dt className="text-xs text-text-muted">{k}</dt>
            <dd className="num">{v}</dd>
          </div>
        ))}
      </dl>
      {(p.qty !== undefined || p.expected) && (
        <p className="mt-2 text-xs text-text-muted">
          {p.qty !== undefined && <>Khối lượng <span className="num">{fmtNum(p.qty)}</span></>}
          {p.qty !== undefined && p.expected ? " · " : ""}{p.expected}
        </p>
      )}
      {p.warnings.length > 0 && (
        <ul className="mt-2 space-y-1 text-xs text-text-muted">
          {p.warnings.map((w) => <li key={w} className="flex gap-1.5"><TriangleAlert size={12} className="mt-0.5 shrink-0" />{w}</li>)}
        </ul>
      )}
      <Button size="sm" variant="outline" className="mt-3" disabled title="Lưu kế hoạch sẽ có cùng module Kế hoạch">Lưu kế hoạch</Button>
    </BlockFrame>
  );
}
