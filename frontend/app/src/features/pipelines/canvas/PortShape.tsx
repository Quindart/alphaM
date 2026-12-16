import type { PortType } from "../api/catalog";

/** Shape carries the type; colour is never used (spec §9). Filled when wired, outlined when free. */
export function PortShape({ type, connected, state = "normal" }: { type: PortType; connected: boolean; state?: "normal" | "missing" }) {
  const fill = connected ? "currentColor" : "none";
  const common = { fill, stroke: "currentColor", strokeWidth: 1.5 };
  const shape = (() => {
    switch (type) {
      case "symbols": return <polygon points="8,2 14,13 2,13" {...common} />;
      case "quotes": return <circle cx="8" cy="8" r="5.5" {...common} />;
      case "candles": return <rect x="2.5" y="2.5" width="11" height="11" {...common} />;
      case "fundamentals": return <rect x="2.5" y="2.5" width="11" height="11" rx="3" {...common} />;
      case "news": return <polygon points="8,1.5 14.5,8 8,14.5 1.5,8" {...common} />;
      case "table": return <polygon points="4.5,2 11.5,2 15,8 11.5,14 4.5,14 1,8" {...common} />;
      case "text": return <line x1="1.5" y1="8" x2="14.5" y2="8" strokeWidth={3} stroke="currentColor" />;
      case "params": return <circle cx="8" cy="8" r="2" fill="currentColor" />;
      case "any": return <g><circle cx="8" cy="8" r="6" {...common} /><circle cx="8" cy="8" r="2.5" {...common} /></g>;
    }
  })();
  return (
    <svg role="img" aria-label={type} width="16" height="16" viewBox="0 0 16 16"
      className={state === "missing" ? "text-down" : "text-text"} data-port-type={type}>
      {shape}
    </svg>
  );
}
