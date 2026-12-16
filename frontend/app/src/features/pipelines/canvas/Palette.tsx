import { useMemo, useState, type DragEvent } from "react";
import type { NodeTypeDef } from "../api/catalog";

const GROUP_LABEL: Record<NodeTypeDef["group"], string> = {
  input: "Đầu vào", source: "Nguồn dữ liệu", process: "Xử lý", ai: "Claude", output: "Đầu ra",
};
const ORDER = ["input", "source", "process", "ai", "output"] as const;

/** Lowercase and strip Vietnamese diacritics so "loc" finds "Lọc". */
const fold = (s: string) => s.normalize("NFD").replace(/[\u0300-\u036f]/g, "").replace(/đ/g, "d").toLowerCase();

export function Palette({ catalog }: { catalog: NodeTypeDef[] }) {
  const [q, setQ] = useState("");
  const groups = useMemo(() => {
    const needle = fold(q.trim());
    const match = catalog.filter((d) => !needle || fold(d.label).includes(needle) || d.type.includes(needle));
    return ORDER.map((g) => ({ g, items: match.filter((d) => d.group === g) })).filter((x) => x.items.length > 0);
  }, [catalog, q]);

  const onDragStart = (e: DragEvent, type: string) => {
    e.dataTransfer.setData("application/alpham-node", type);
    e.dataTransfer.effectAllowed = "copy";
  };

  return (
    <aside aria-label="Thư viện node" className="flex w-56 flex-col gap-2 border-r border-border p-2 text-sm">
      <input type="search" aria-label="Tìm node" placeholder="Tìm node" value={q} onChange={(e) => setQ(e.target.value)}
        className="h-8 rounded-sm border border-border bg-surface px-2" />
      {groups.map(({ g, items }) => (
        <section key={g} className="flex flex-col gap-1">
          <h3 className="text-xs text-text-muted">{GROUP_LABEL[g]}</h3>
          {items.map((d) => (
            <div key={d.type} draggable onDragStart={(e) => onDragStart(e, d.type)}
              className="flex cursor-grab items-center justify-between rounded-sm border border-border px-2 py-1 active:cursor-grabbing">
              <span>{d.label}</span>
              {d.provider && (
                <span className="text-xs text-text-muted">
                  {d.provider_state?.state === "ready" ? "✓" : "◌ cần key"}
                </span>
              )}
            </div>
          ))}
        </section>
      ))}
    </aside>
  );
}
