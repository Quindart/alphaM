import { useState } from "react";
import { useDensity } from "../density";
import { fmtNum } from "../format";
import type { ChartPayload } from "./schemas";
import { BlockFrame, downloadCSV, slug } from "./frame";

// Monochrome series scale (colour is reserved for price data).
const GRAYS = ["#ededed", "#8c8c8c", "#b8b8b8", "#5c5c5c", "#d6d6d6", "#3d3d3d"];
const W = 640;
const PAD = { l: 48, r: 12, t: 8, b: 24 };

function ticks(min: number, max: number, n = 4): number[] {
  if (min === max) return [min];
  const step = (max - min) / n;
  return Array.from({ length: n + 1 }, (_, i) => min + step * i);
}

export function ChartBlock({ p }: { p: ChartPayload }) {
  const density = useDensity();
  const [asTable, setAsTable] = useState(false);
  const H = density === "dock" ? 200 : 280;
  const xs = p.series[0].points.map((pt) => pt.x);
  const all = p.series.flatMap((s) => s.points.map((pt) => pt.y));
  const unit = p.y?.unit ? ` ${p.y.unit}` : "";
  const summary = `${p.title}: biểu đồ ${p.kind}, ${p.series.length} chuỗi, ${xs.length} điểm, từ ${fmtNum(Math.min(...all))} đến ${fmtNum(Math.max(...all))}${unit}`;

  const csv = () => downloadCSV(`${slug(p.title)}.csv`, [p.x?.label ?? "x", ...p.series.map((s) => s.name)],
    xs.map((x, i) => [x, ...p.series.map((s) => s.points[i]?.y ?? "")]));

  return (
    <BlockFrame title={p.title} source={p.source} asof={p.asof} label={summary}
      actions={[{ label: asTable ? "Xem dạng biểu đồ" : "Xem dạng bảng", onSelect: () => setAsTable((v) => !v) }, { label: "Tải CSV", onSelect: csv }]}>
      {asTable ? (
        <table className="w-full text-sm">
          <thead><tr>
            <th className="h-6 border-b border-border px-2 text-left text-xs font-normal text-text-muted">{p.x?.label ?? ""}</th>
            {p.series.map((s) => <th key={s.name} className="h-6 border-b border-border px-2 text-right text-xs font-normal text-text-muted">{s.name}</th>)}
          </tr></thead>
          <tbody>{xs.map((x, i) => (
            <tr key={i}>
              <td className="h-6 border-b border-border px-2">{x}</td>
              {p.series.map((s) => <td key={s.name} className="num h-6 border-b border-border px-2 text-right">{fmtNum(s.points[i]?.y ?? NaN)}</td>)}
            </tr>
          ))}</tbody>
        </table>
      ) : (
        <>
          <svg role="img" aria-label={summary} viewBox={`0 0 ${W} ${H}`} className="block h-auto w-full">
            {p.kind === "pie" ? <Pie p={p} H={H} /> : <Cartesian p={p} H={H} />}
          </svg>
          {p.series.length > 1 || p.kind === "pie" ? (
            <ul className="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-xs text-text-muted">
              {(p.kind === "pie" ? p.series[0].points.map((pt) => String(pt.x)) : p.series.map((s) => s.name)).map((name, i) => (
                <li key={name} className="flex items-center gap-1.5">
                  <span aria-hidden className="inline-block h-2 w-2" style={{ background: GRAYS[i % GRAYS.length] }} />{name}
                </li>
              ))}
            </ul>
          ) : null}
        </>
      )}
    </BlockFrame>
  );
}

function Cartesian({ p, H }: { p: ChartPayload; H: number }) {
  const xs = p.series[0].points.map((pt) => pt.x);
  const ys = p.series.flatMap((s) => s.points.map((pt) => pt.y));
  const lo = Math.min(0, ...ys);
  const hi = Math.max(...ys, lo + 1);
  const iw = W - PAD.l - PAD.r;
  const ih = H - PAD.t - PAD.b;
  const y = (v: number) => PAD.t + ih - ((v - lo) / (hi - lo)) * ih;
  const n = xs.length;
  const band = iw / Math.max(n, 1);
  const cx = (i: number) => (p.kind === "bar" ? PAD.l + band * (i + 0.5) : PAD.l + (n === 1 ? iw / 2 : (iw * i) / (n - 1)));
  const labelEvery = Math.max(1, Math.ceil(n / 8));
  return (
    <g fontSize="11" fontFamily="var(--font-mono)">
      {ticks(lo, hi).map((t) => (
        <g key={t}>
          <line x1={PAD.l} x2={W - PAD.r} y1={y(t)} y2={y(t)} stroke="#232323" />
          <text x={PAD.l - 6} y={y(t) + 4} textAnchor="end" fill="#8c8c8c">{fmtNum(t)}</text>
        </g>
      ))}
      {xs.map((x, i) => (i % labelEvery === 0 || i === n - 1 ? (
        <text key={i} x={cx(i)} y={H - 6} textAnchor="middle" fill="#8c8c8c">{String(x)}</text>
      ) : null))}
      {p.series.map((s, si) => {
        const color = GRAYS[si % GRAYS.length];
        if (p.kind === "bar") {
          const bw = (band * 0.7) / p.series.length;
          return s.points.map((pt, i) => {
            const x0 = PAD.l + band * i + band * 0.15 + bw * si;
            const top = Math.min(y(pt.y), y(0));
            return <rect key={`${si}-${i}`} x={x0} y={top} width={Math.max(bw - 1, 1)} height={Math.max(Math.abs(y(pt.y) - y(0)), 1)} fill={color}><title>{`${s.name} · ${pt.x}: ${fmtNum(pt.y)}`}</title></rect>;
          });
        }
        const d = s.points.map((pt, i) => `${i ? "L" : "M"}${cx(i)},${y(pt.y)}`).join(" ");
        return (
          <g key={si}>
            {p.kind === "area" && <path d={`${d} L${cx(n - 1)},${y(lo)} L${cx(0)},${y(lo)} Z`} fill={color} opacity={0.15} />}
            <path d={d} fill="none" stroke={color} strokeWidth={1.5} />
          </g>
        );
      })}
    </g>
  );
}

function Pie({ p, H }: { p: ChartPayload; H: number }) {
  const pts = p.series[0].points.filter((pt) => pt.y > 0);
  const total = pts.reduce((a, pt) => a + pt.y, 0) || 1;
  const r = H / 2 - 12;
  const c = { x: W / 2, y: H / 2 };
  const angles = pts.reduce<number[]>((acc, pt) => [...acc, acc[acc.length - 1] + (pt.y / total) * Math.PI * 2], [-Math.PI / 2]);
  return (
    <g>
      {pts.map((pt, i) => {
        const a0 = angles[i], a1 = angles[i + 1];
        const large = a1 - a0 > Math.PI ? 1 : 0;
        const d = pts.length === 1
          ? `M${c.x - r},${c.y} a${r},${r} 0 1,0 ${2 * r},0 a${r},${r} 0 1,0 ${-2 * r},0`
          : `M${c.x},${c.y} L${c.x + r * Math.cos(a0)},${c.y + r * Math.sin(a0)} A${r},${r} 0 ${large} 1 ${c.x + r * Math.cos(a1)},${c.y + r * Math.sin(a1)} Z`;
        return <path key={i} d={d} fill={GRAYS[i % GRAYS.length]} stroke="#0b0b0b"><title>{`${pt.x}: ${fmtNum(pt.y)}`}</title></path>;
      })}
    </g>
  );
}
