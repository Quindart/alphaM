import type { Part, ToolStep } from "../types";

/**
 * Applies one SSE event to a message's parts. Must match the api's chat.Parts rules
 * (backend/api/internal/chat/parts.go) so a reloaded message renders like the live one:
 * - token: append to the last text part, else open a new text part;
 * - tool_step: update the step with the same id in the last tools part, else append/open;
 * - block: always a new part.
 */
export function applyEvent(parts: Part[], event: string, data: unknown): Part[] {
  const last = parts[parts.length - 1];
  switch (event) {
    case "token": {
      const text = (data as { text?: unknown })?.text;
      if (typeof text !== "string" || text === "") return parts;
      if (last?.kind === "text") return [...parts.slice(0, -1), { kind: "text", md: last.md + text }];
      return [...parts, { kind: "text", md: text }];
    }
    case "tool_step": {
      const step = data as ToolStep;
      if (!step || typeof step.id !== "string") return parts;
      if (last?.kind === "tools") {
        const i = last.steps.findIndex((s) => s.id === step.id);
        const steps = i >= 0 ? last.steps.map((s, j) => (j === i ? step : s)) : [...last.steps, step];
        return [...parts.slice(0, -1), { kind: "tools", steps }];
      }
      return [...parts, { kind: "tools", steps: [step] }];
    }
    case "block": {
      const b = data as { id?: unknown; type?: unknown; v?: unknown; payload?: unknown };
      if (!b || typeof b.type !== "string") return parts;
      return [...parts, { kind: "block", id: String(b.id ?? ""), type: b.type, v: Number(b.v ?? 1), payload: b.payload }];
    }
    default:
      return parts;
  }
}

/** Parses parts as returned by GET …/messages; unknown shapes are dropped. */
export function partsFromApi(raw: unknown[]): Part[] {
  const out: Part[] = [];
  for (const p of raw) {
    const r = p as Record<string, unknown>;
    if (r?.kind === "text" && typeof r.md === "string") out.push({ kind: "text", md: r.md });
    else if (r?.kind === "tools" && Array.isArray(r.steps)) out.push({ kind: "tools", steps: r.steps as ToolStep[] });
    else if (r?.kind === "block" && typeof r.type === "string")
      out.push({ kind: "block", id: String(r.id ?? ""), type: r.type, v: Number(r.v ?? 1), payload: r.payload });
  }
  return out;
}
