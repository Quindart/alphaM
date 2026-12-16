import { useDensity } from "../density";
import { fmtNum } from "../format";
import type { PriceChartPayload } from "./schemas";
import { BlockFrame } from "./frame";

const W = 640;
const UP = "#22c55e", DOWN = "#ef4444", REF = "#eab308";

/** Static candle snapshot (live charting lands with the market module). */
export function PriceChartBlock({ p }: { p: PriceChartPayload }) {
  const H = useDensity() === "dock" ? 240 : 320;
  const pad = { l: 8, r: 52, t: 8, b: 20 };
  const lo = Math.min(...p.candles.map((c) => c.l));
  const hi = Math.max(...p.candles.map((c) => c.h));
  const iw = W - pad.l - pad.r, ih = H - pad.t - pad.b;
  const y = (v: number) => pad.t + ih - ((v - lo) / (hi - lo || 1)) * ih;
  const band = iw / p.candles.length;
  const last = p.candles[p.candles.length - 1];
  const label = `${p.symbol} ${p.timeframe}: ${p.candles.length} nến, đóng cửa gần nhất ${fmtNum(last.c)}, cao nhất ${fmtNum(hi)}, thấp nhất ${fmtNum(lo)}`;
  return (
    <BlockFrame title={`${p.symbol} · ${p.timeframe}`} source={p.source} asof={p.asof} label={label}>
      <svg role="img" aria-label={label} viewBox={`0 0 ${W} ${H}`} className="block h-auto w-full" fontSize="11" fontFamily="var(--font-mono)">
        {[lo, (lo + hi) / 2, hi].map((t) => (
          <g key={t}>
            <line x1={pad.l} x2={W - pad.r} y1={y(t)} y2={y(t)} stroke="#232323" />
            <text x={W - pad.r + 6} y={y(t) + 4} fill="#8c8c8c">{fmtNum(t)}</text>
          </g>
        ))}
        {p.candles.map((c, i) => {
          const color = c.c > c.o ? UP : c.c < c.o ? DOWN : REF;
          const x = pad.l + band * (i + 0.5);
          const bw = Math.max(band * 0.6, 1);
          return (
            <g key={i}>
              <line x1={x} x2={x} y1={y(c.h)} y2={y(c.l)} stroke={color} />
              <rect x={x - bw / 2} y={y(Math.max(c.o, c.c))} width={bw} height={Math.max(Math.abs(y(c.o) - y(c.c)), 1)} fill={color}>
                <title>{`${c.t} · O ${fmtNum(c.o)} H ${fmtNum(c.h)} L ${fmtNum(c.l)} C ${fmtNum(c.c)}`}</title>
              </rect>
            </g>
          );
        })}
        <text x={pad.l} y={H - 4} fill="#8c8c8c">{p.candles[0].t}</text>
        <text x={W - pad.r} y={H - 4} fill="#8c8c8c" textAnchor="end">{last.t}</text>
      </svg>
    </BlockFrame>
  );
}
