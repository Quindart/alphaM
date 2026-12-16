import { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { DropdownMenu } from "radix-ui";
import { Archive, ArchiveRestore, MoreHorizontal, Pencil, Plus, Search, Trash2 } from "lucide-react";
import { toast } from "sonner";
import { getChatListConversationsInfiniteQueryKey, useChatDeleteConversation, useChatListConversationsInfinite, useChatUpdateConversation } from "@/lib/api/gen/chat/chat";
import type { Conversation } from "@/lib/api/gen/model";
import { groupConversations } from "./group";

const item = "flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1 outline-none data-[highlighted]:bg-border";

export function ConversationList({ activeId, onSelect, onNew }: {
  activeId: string | null; onSelect: (id: string | null) => void; onNew: () => void;
}) {
  const [q, setQ] = useState("");
  const [archived, setArchived] = useState(false);
  const [renaming, setRenaming] = useState<string | null>(null);
  const qc = useQueryClient();
  const list = useChatListConversationsInfinite({ limit: 50, q: q.trim() || undefined, archived }, {
    query: { getNextPageParam: (p) => p.next_cursor ?? undefined, initialPageParam: undefined },
  });
  const invalidate = () => qc.invalidateQueries({ queryKey: getChatListConversationsInfiniteQueryKey() });
  const update = useChatUpdateConversation({ mutation: { onSuccess: invalidate, onError: () => toast.error("Không cập nhật được hội thoại") } });
  const del = useChatDeleteConversation({ mutation: { onSuccess: invalidate, onError: () => toast.error("Không xóa được hội thoại") } });
  const items = list.data?.pages.flatMap((p) => p.items) ?? [];

  const remove = (c: Conversation) => {
    if (!window.confirm(`Xóa hội thoại "${c.title || "Không tiêu đề"}"? Không thể hoàn tác.`)) return;
    del.mutate({ id: c.id });
    if (c.id === activeId) onSelect(null);
  };

  return (
    <nav aria-label="Hội thoại" className="flex h-full min-h-0 flex-col">
      <div className="space-y-2 p-2">
        <button onClick={onNew} className="flex h-8 w-full items-center gap-2 rounded-sm border border-border-strong px-2 text-sm hover:bg-surface-raised">
          <Plus size={14} strokeWidth={1.5} /> Hội thoại mới <kbd className="ml-auto text-xs text-text-muted">⌘⇧O</kbd>
        </button>
        <label className="flex h-7 items-center gap-2 rounded-sm border border-border px-2 text-xs focus-within:border-border-strong">
          <Search size={12} className="text-text-muted" />
          <input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Tìm hội thoại" aria-label="Tìm hội thoại" className="w-full bg-transparent outline-none" />
        </label>
      </div>
      <div className="min-h-0 flex-1 overflow-y-auto px-2 pb-2">
        {groupConversations(items).map((g) => (
          <section key={g.label} className="mt-2">
            <h3 className="px-2 py-1 text-xs text-text-muted">{g.label}</h3>
            <ul>
              {g.items.map((c) => (
                <li key={c.id} className={`group flex items-center rounded-sm ${c.id === activeId ? "bg-surface-raised" : "hover:bg-surface-raised"}`}>
                  {renaming === c.id ? (
                    <form className="flex-1 px-1 py-0.5" onSubmit={(e) => {
                      e.preventDefault();
                      const title = new FormData(e.currentTarget).get("title")?.toString().trim();
                      if (title) update.mutate({ id: c.id, data: { title } });
                      setRenaming(null);
                    }}>
                      <input name="title" autoFocus defaultValue={c.title} maxLength={120} aria-label="Tên hội thoại" onBlur={(e) => e.currentTarget.form?.requestSubmit()}
                        className="h-6 w-full rounded-sm border border-border-strong bg-bg px-1.5 text-sm outline-none" />
                    </form>
                  ) : (
                    <button onClick={() => onSelect(c.id)} aria-current={c.id === activeId ? "page" : undefined}
                      className="min-w-0 flex-1 truncate px-2 py-1.5 text-left text-sm">{c.title || "Hội thoại mới"}</button>
                  )}
                  <DropdownMenu.Root>
                    <DropdownMenu.Trigger aria-label={`Tùy chọn ${c.title || "hội thoại"}`}
                      className="mr-1 rounded-sm p-1 text-text-muted opacity-0 outline-none group-hover:opacity-100 hover:text-text focus-visible:opacity-100 data-[state=open]:opacity-100">
                      <MoreHorizontal size={14} strokeWidth={1.5} />
                    </DropdownMenu.Trigger>
                    <DropdownMenu.Portal>
                      <DropdownMenu.Content align="start" sideOffset={4} className="z-50 min-w-36 rounded-sm border border-border-strong bg-surface-raised p-1 text-sm">
                        <DropdownMenu.Item className={item} onSelect={() => setRenaming(c.id)}><Pencil size={12} /> Đổi tên</DropdownMenu.Item>
                        <DropdownMenu.Item className={item} onSelect={() => update.mutate({ id: c.id, data: { archived: !c.archived } })}>
                          {c.archived ? <><ArchiveRestore size={12} /> Bỏ lưu trữ</> : <><Archive size={12} /> Lưu trữ</>}
                        </DropdownMenu.Item>
                        <DropdownMenu.Item className={item} onSelect={() => remove(c)}><Trash2 size={12} /> Xóa</DropdownMenu.Item>
                      </DropdownMenu.Content>
                    </DropdownMenu.Portal>
                  </DropdownMenu.Root>
                </li>
              ))}
            </ul>
          </section>
        ))}
        {items.length === 0 && !list.isLoading && <p className="px-2 py-4 text-xs text-text-muted">{q ? "Không tìm thấy hội thoại." : "Chưa có hội thoại."}</p>}
        {list.hasNextPage && <button onClick={() => list.fetchNextPage()} className="px-2 py-1 text-xs text-text-muted hover:text-text">Tải thêm</button>}
      </div>
      <button onClick={() => setArchived((v) => !v)} className="border-t border-border px-4 py-2 text-left text-xs text-text-muted hover:text-text">
        {archived ? "← Hội thoại đang mở" : "Đã lưu trữ"}
      </button>
    </nav>
  );
}
