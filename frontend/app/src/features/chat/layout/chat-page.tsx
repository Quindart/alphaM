import { useCallback } from "react";
import { useNavigate, useSearch } from "@tanstack/react-router";
import { ChatView } from "./chat-view";
import { ConversationList } from "./conversation-list";

/** /app/chat?c=<id> — one route so creating/branching a conversation never remounts the live stream. */
export function ChatPage() {
  const { c } = useSearch({ from: "/shell/chat" });
  const navigate = useNavigate();
  const open = useCallback((id: string | null) => void navigate({ to: "/chat", search: id ? { c: id } : {} }), [navigate]);
  return (
    <div className="flex h-full min-h-0">
      <aside className="hidden w-60 shrink-0 border-r border-border md:block">
        <ConversationList activeId={c ?? null} onSelect={open} onNew={() => open(null)} />
      </aside>
      <section className="min-w-0 flex-1">
        <ChatView conversationId={c ?? null} onNavigate={open} />
      </section>
    </div>
  );
}
