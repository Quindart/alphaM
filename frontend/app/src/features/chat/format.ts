const nf = new Intl.NumberFormat("vi-VN", { maximumFractionDigits: 2 });
const pf = new Intl.NumberFormat("vi-VN", { maximumFractionDigits: 2, minimumFractionDigits: 2 });

export const fmtNum = (n: number) => nf.format(n);
export const fmtPct = (n: number) => `${n > 0 ? "+" : ""}${pf.format(n)}%`;

/** Large counts: 1.234 · 1,8M · 0,3M */
export function fmtCompact(n: number): string {
  if (Math.abs(n) >= 1_000_000) return `${new Intl.NumberFormat("vi-VN", { maximumFractionDigits: 1 }).format(n / 1_000_000)}M`;
  return nf.format(n);
}

export function fmtBytes(n: number): string {
  if (n >= 1 << 20) return `${new Intl.NumberFormat("vi-VN", { maximumFractionDigits: 1 }).format(n / (1 << 20))} MB`;
  if (n >= 1 << 10) return `${Math.round(n / (1 << 10))} KB`;
  return `${n} B`;
}

const pad = (n: number) => String(n).padStart(2, "0");

/** "HH:mm dd.MM.yyyy" in local time; "" for invalid input. */
export function fmtStamp(iso: string | undefined | null): string {
  if (!iso) return "";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  return `${pad(d.getHours())}:${pad(d.getMinutes())} ${pad(d.getDate())}.${pad(d.getMonth() + 1)}.${d.getFullYear()}`;
}

/** "HH:mm" today, otherwise "dd.MM". */
export function fmtShort(iso: string | undefined | null, now = new Date()): string {
  if (!iso) return "";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  return d.toDateString() === now.toDateString() ? `${pad(d.getHours())}:${pad(d.getMinutes())}` : `${pad(d.getDate())}.${pad(d.getMonth() + 1)}`;
}

/** Seconds with a comma: 2,1s */
export const fmtSecs = (ms: number) => `${new Intl.NumberFormat("vi-VN", { maximumFractionDigits: 1 }).format(ms / 1000)}s`;
