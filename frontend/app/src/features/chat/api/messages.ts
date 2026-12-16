import type { ChatMessage } from "@/lib/api/gen/model";
import { partsFromApi } from "../stream/reducer";
import type { UIMessage } from "../types";

export function toUIMessage(m: ChatMessage): UIMessage {
  const parts = partsFromApi(m.parts as unknown[]);
  const failed = parts.some((p) => p.kind === "block" && p.type === "notice" &&
    ["failed", "limit"].includes((p.payload as { level?: string })?.level ?? ""));
  return { id: m.id, role: m.role, parts, createdAt: m.created_at,
    status: m.interrupted ? (failed ? "error" : "stopped") : "done" };
}
