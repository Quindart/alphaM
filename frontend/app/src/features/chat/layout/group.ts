import type { Conversation } from "@/lib/api/gen/model";

export type Group = { label: string; items: Conversation[] };

/** Hôm nay / 7 ngày qua / Cũ hơn, by updated_at (input is newest-first). */
export function groupConversations(items: Conversation[], now = new Date()): Group[] {
  const start = new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime();
  const week = start - 6 * 86_400_000;
  const groups: Group[] = [{ label: "Hôm nay", items: [] }, { label: "7 ngày qua", items: [] }, { label: "Cũ hơn", items: [] }];
  for (const c of items) {
    const t = new Date(c.updated_at).getTime();
    groups[t >= start ? 0 : t >= week ? 1 : 2].items.push(c);
  }
  return groups.filter((g) => g.items.length > 0);
}
