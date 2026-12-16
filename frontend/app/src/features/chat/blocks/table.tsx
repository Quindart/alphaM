import { useMemo, useState } from "react";
import { ArrowDown, ArrowUp } from "lucide-react";
import { fmtNum, fmtPct } from "../format";
import type { TablePayload } from "./schemas";
import { BlockFrame, downloadCSV, slug } from "./frame";

const LIMIT = 50;
type Col = TablePayload["columns"][number];

function cell(col: Col, v: unknown) {
  if (v == null || v === "") return "—";
  if (typeof v === "number") return col.type === "pct" ? fmtPct(v) : fmtNum(v);
  return String(v);
}

export function TableBlock({ p, onSymbol }: { p: TablePayload; onSymbol?: (s: string) => void }) {
  const [sort, setSort] = useState<{ key: string; dir: 1 | -1 } | null>(null);
  const [all, setAll] = useState(false);
  const rows = useMemo(() => {
    if (!sort) return p.rows;
    return [...p.rows].sort((a, b) => {
      const x = a[sort.key], y = b[sort.key];
      if (typeof x === "number" && typeof y === "number") return (x - y) * sort.dir;
      return String(x ?? "").localeCompare(String(y ?? ""), "vi") * sort.dir;
    });
  }, [p.rows, sort]);
  const shown = all ? rows : rows.slice(0, LIMIT);
  const numeric = (c: Col) => c.type !== "text" && c.type !== "symbol";
  const toggle = (key: string) => setSort((s) => (s?.key === key ? (s.dir === 1 ? { key, dir: -1 } : null) : { key, dir: 1 }));
  const csv = () => downloadCSV(`${slug(p.title ?? "bang")}.csv`, p.columns.map((c) => c.label), p.rows.map((r) => p.columns.map((c) => r[c.key])));

  return (
    <BlockFrame title={p.title ?? "Bảng"} source={p.source} asof={p.asof} actions={[{ label: "Tải CSV", onSelect: csv }]}>
      <div className="max-h-96 overflow-auto">
        <table className="w-full border-collapse text-sm">
          <thead className="sticky top-0 bg-bg">
            <tr>{p.columns.map((c) => {
              const active = sort?.key === c.key;
              return (
                <th key={c.key} scope="col" aria-sort={active ? (sort.dir === 1 ? "ascending" : "descending") : "none"}
                  className={`h-6 border-b border-border px-2 text-xs font-normal text-text-muted ${numeric(c) ? "text-right" : "text-left"}`}>
                  <button onClick={() => toggle(c.key)} className="inline-flex items-center gap-1 hover:text-text">
                    {c.label}
                    {active && (sort.dir === 1 ? <ArrowUp size={10} /> : <ArrowDown size={10} />)}
                  </button>
                </th>
              );
            })}</tr>
          </thead>
          <tbody>{shown.map((r, i) => (
            <tr key={i}>{p.columns.map((c) => (
              <td key={c.key} className={`h-6 border-b border-border px-2 ${numeric(c) ? "num text-right" : ""}`}>
                {c.type === "symbol" && typeof r[c.key] === "string" && onSymbol
                  ? <button className="underline decoration-border-strong underline-offset-2 hover:decoration-text" onClick={() => onSymbol(r[c.key] as string)}>{r[c.key] as string}</button>
                  : cell(c, r[c.key])}
              </td>
            ))}</tr>
          ))}</tbody>
        </table>
      </div>
      {rows.length > LIMIT && (
        <button onClick={() => setAll((v) => !v)} className="mt-2 text-xs text-text-muted hover:text-text">
          {all ? "Thu gọn" : `Xem tất cả (${rows.length})`}
        </button>
      )}
    </BlockFrame>
  );
}
