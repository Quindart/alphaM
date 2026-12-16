import { fmtCompact, fmtNum, fmtPct, fmtStamp } from "../format";
import { priceTone } from "./price";
import type { SymbolCardPayload } from "./schemas";

export function SymbolCardBlock({ p, onSymbol }: { p: SymbolCardPayload; onSymbol?: (s: string) => void }) {
  const tone = priceTone(p.price, p.ref, p.ceil, p.floor);
  return (
    <button type="button" onClick={() => onSymbol?.(p.symbol)} disabled={!onSymbol}
      aria-label={`${p.symbol} giá ${fmtNum(p.price)}, thay đổi ${fmtPct(p.pct)}`}
      className="flex w-full items-center gap-4 rounded-sm border border-border px-3 py-2 text-left enabled:hover:bg-surface-raised">
      <span className="font-medium">{p.symbol}</span>
      {p.name && <span className="truncate text-xs text-text-muted">{p.name}</span>}
      <span className={`num ml-auto ${tone}`}>{fmtNum(p.price)}</span>
      <span className={`num ${tone}`}>{p.change > 0 ? "+" : ""}{fmtNum(p.change)} ({fmtPct(p.pct)})</span>
      <span className="num hidden text-xs text-text-muted sm:inline">TC {fmtNum(p.ref)} · Trần <span className="text-ceiling">{fmtNum(p.ceil)}</span> · Sàn <span className="text-floor">{fmtNum(p.floor)}</span></span>
      {p.volume !== undefined && <span className="num text-xs text-text-muted">KL {fmtCompact(p.volume)}</span>}
      {p.asof && <span className="text-xs text-text-muted">{fmtStamp(p.asof)}</span>}
    </button>
  );
}
