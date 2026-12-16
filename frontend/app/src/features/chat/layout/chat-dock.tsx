import { type PointerEvent as RPointerEvent, useRef } from "react";
import { useNavigate } from "@tanstack/react-router";
import { Maximize2, Plus, X } from "lucide-react";
import { useChatListConversations } from "@/lib/api/gen/chat/chat";
import { ChatView } from "./chat-view";
import { DOCK_DEFAULT, DOCK_MAX, DOCK_MIN, useDock } from "./dock-store";

/** Right dock (⌘J): one column, conversation picker in the header, drag the left edge to resize 320–560px. */
export function ChatDock() {
  const { width, conversationId, setWidth, setConversation, toggle } = useDock();
  const navigate = useNavigate();
  const recent = useChatListConversations({ limit: 20 });
  const drag = useRef<{ x: number; w: number } | null>(null);

  const onPointerDown = (e: RPointerEvent) => {
    drag.current = { x: e.clientX, w: width };
    e.currentTarget.setPointerCapture(e.pointerId);
  };
  const onPointerMove = (e: RPointerEvent) => {
    if (drag.current) setWidth(drag.current.w + (drag.current.x - e.clientX));
  };

  return (
    <aside aria-label="Trợ lý AI" style={{ width }} className="relative flex h-full shrink-0 flex-col border-l border-border bg-bg">
      <div role="separator" aria-orientation="vertical" aria-label="Đổi độ rộng" aria-valuemin={DOCK_MIN} aria-valuemax={DOCK_MAX} aria-valuenow={width}
        tabIndex={0} onPointerDown={onPointerDown} onPointerMove={onPointerMove} onPointerUp={() => (drag.current = null)}
        onDoubleClick={() => setWidth(DOCK_DEFAULT)}
        onKeyDown={(e) => { if (e.key === "ArrowLeft") setWidth(width + 16); if (e.key === "ArrowRight") setWidth(width - 16); }}
        className="absolute inset-y-0 -left-0.5 w-1 cursor-col-resize hover:bg-border-strong focus-visible:bg-border-strong outline-none" />
      <header className="flex h-10 shrink-0 items-center gap-1 border-b border-border px-2">
        <select aria-label="Chọn hội thoại" value={conversationId ?? ""} onChange={(e) => setConversation(e.target.value || null)}
          className="min-w-0 flex-1 truncate rounded-sm bg-transparent px-1 py-1 text-sm outline-none focus-visible:ring-1 focus-visible:ring-border-strong">
          <option value="">Hội thoại mới</option>
          {(recent.data?.items ?? []).map((c) => <option key={c.id} value={c.id}>{c.title || "Hội thoại mới"}</option>)}
        </select>
        <button aria-label="Hội thoại mới" onClick={() => setConversation(null)} className="rounded-sm p-1.5 text-text-muted hover:text-text"><Plus size={14} strokeWidth={1.5} /></button>
        <button aria-label="Mở toàn trang" onClick={() => { toggle(); void navigate({ to: "/chat", search: conversationId ? { c: conversationId } : {} }); }}
          className="rounded-sm p-1.5 text-text-muted hover:text-text"><Maximize2 size={14} strokeWidth={1.5} /></button>
        <button aria-label="Đóng trợ lý" onClick={toggle} className="rounded-sm p-1.5 text-text-muted hover:text-text"><X size={14} strokeWidth={1.5} /></button>
      </header>
      <div className="min-h-0 flex-1">
        <ChatView density="dock" conversationId={conversationId} onNavigate={setConversation} />
      </div>
    </aside>
  );
}
