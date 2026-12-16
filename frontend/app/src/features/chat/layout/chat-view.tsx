import { useCallback, useEffect, useRef } from "react";
import { toast } from "sonner";
import { ApiError } from "@/lib/api/fetcher";
import { chatForkConversation } from "@/lib/api/gen/chat/chat";
import { Composer } from "../composer/composer";
import { DensityContext, type Density } from "../density";
import { MessageView, messageText } from "../message/message-view";
import { useChat } from "../stream/use-chat";
import type { UIMessage } from "../types";

const SUGGESTIONS = [
  "Thị trường hôm nay có gì đáng chú ý?",
  "Tính lợi nhuận nếu mua 1.000 cổ phiếu giá 27,5 và bán ở 30,2",
  "Giải thích chiến lược swing theo nền giá",
];

/**
 * Message column + composer, shared by /app/chat and the dock (spec §2: same component, different density).
 * `onNavigate` switches the visible conversation (new chat created, branch created by "Hỏi lại").
 */
export function ChatView({ conversationId, onNavigate, density = "page" }: {
  conversationId: string | null; onNavigate: (id: string) => void; density?: Density;
}) {
  const pendingRetry = useRef<string | null>(null);
  const chat = useChat(conversationId, onNavigate);
  const scroller = useRef<HTMLDivElement>(null);
  const stick = useRef(true);

  // Keep the view pinned to the bottom while streaming unless the user scrolled up.
  useEffect(() => {
    const el = scroller.current;
    if (el && stick.current) el.scrollTop = el.scrollHeight;
  }, [chat.messages]);

  // A "Hỏi lại" branch was opened: resend the question there once it is the active conversation.
  const { send } = chat;
  useEffect(() => {
    const q = pendingRetry.current;
    if (q !== null && conversationId && !chat.history.isFetching) {
      pendingRetry.current = null;
      void send({ text: q });
    }
  }, [conversationId, chat.history.isFetching, send]);

  const retry = useCallback(async (m: UIMessage) => {
    const i = chat.messages.findIndex((x) => x.id === m.id);
    const question = [...chat.messages.slice(0, i)].reverse().find((x) => x.role === "user");
    if (!question) return;
    if (!conversationId || question.id.startsWith("local-")) { void chat.send({ text: messageText(question.parts) }); return; } // never persisted: just resend
    try {
      const branch = await chatForkConversation(conversationId, { before_message_id: question.id });
      pendingRetry.current = messageText(question.parts);
      onNavigate(branch.id);
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : "Không tạo được nhánh mới");
    }
  }, [chat, conversationId, onNavigate]);

  const page = density === "page";
  const col = page ? "mx-auto w-full max-w-[720px] px-6" : "w-full px-4";
  const empty = chat.messages.length === 0 && !chat.history.isLoading;

  return (
    <DensityContext.Provider value={density}>
      <div className={`flex h-full min-h-0 flex-col ${page ? "text-base leading-[22px]" : "text-sm leading-5"}`}>
        <div ref={scroller} className="min-h-0 flex-1 overflow-y-auto"
          onScroll={(e) => { const el = e.currentTarget; stick.current = el.scrollHeight - el.scrollTop - el.clientHeight < 48; }}>
          <div className={`${col} py-6`}>
            {chat.history.hasNextPage && (
              <button onClick={() => chat.history.fetchNextPage()} className="mb-6 text-xs text-text-muted hover:text-text">Tải tin cũ hơn</button>
            )}
            {empty ? (
              <div className="flex flex-col items-start gap-3 pt-[12vh]">
                <p className="text-text-muted">Hỏi AlphaM về thị trường, mã hoặc kế hoạch của bạn</p>
                <div className="flex flex-wrap gap-2">
                  {SUGGESTIONS.map((s) => (
                    <button key={s} onClick={() => void chat.send({ text: s })}
                      className="rounded-sm border border-border px-2.5 py-1 text-xs text-text-muted hover:border-border-strong hover:text-text">{s}</button>
                  ))}
                </div>
              </div>
            ) : (
              <div role="log" aria-live="polite" aria-label="Hội thoại" className="flex flex-col gap-8">
                {chat.messages.map((m, i) => (
                  <MessageView key={m.id} m={m} last={i === chat.messages.length - 1}
                    actions={{ onRetry: retry, onContinue: () => void chat.send({ text: "Tiếp tục" }) }} />
                ))}
              </div>
            )}
            {chat.notice && <p role="status" className="mt-4 text-xs text-text-muted">{chat.notice}</p>}
          </div>
        </div>
        <div className={`${col} pb-4`}>
          <Composer streaming={chat.streaming} autoFocus={page} onStop={chat.stop}
            onSend={(text, attachments) => void chat.send({ text, attachments })} />
          {page && <p className="mt-1.5 text-center text-xs text-text-disabled">AlphaM có thể sai. Thông tin tham khảo, không phải khuyến nghị đầu tư.</p>}
        </div>
      </div>
    </DensityContext.Provider>
  );
}
