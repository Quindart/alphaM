import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { ApiError } from "@/lib/api/fetcher";
import { chatCancel, chatCreateConversation, getChatListConversationsInfiniteQueryKey, getChatListMessagesInfiniteQueryKey, useChatListMessagesInfinite } from "@/lib/api/gen/chat/chat";
import type { Attachment } from "@/lib/api/gen/model";
import { streamSSE } from "@/lib/sse";
import { toUIMessage } from "../api/messages";
import type { Part, UIMessage } from "../types";
import { applyEvent } from "./reducer";

export type SendInput = { text: string; attachments?: Attachment[] };
/** The turn being streamed; `base` = how many saved messages existed when it started (later ones are this turn). */
type Live = { user: UIMessage; assistant: UIMessage; base: number } | null;

const now = () => new Date().toISOString();
const isAbort = (e: unknown) => e instanceof DOMException && e.name === "AbortError";

function userParts(input: SendInput): Part[] {
  const parts: Part[] = (input.attachments ?? []).map((a) => ({
    kind: "block", id: a.id, type: "attachment", v: 1, payload: { file_id: a.id, name: a.name, mime: a.mime, size: a.size },
  }));
  if (input.text.trim()) parts.push({ kind: "text", md: input.text });
  return parts;
}

function problemNotice(detail: string, requestId?: string): Part {
  return { kind: "block", id: "notice", type: "notice", v: 1,
    payload: { level: "failed", text: requestId ? `Không trả lời được · mã yêu cầu ${requestId}` : detail } };
}

/**
 * One conversation's messages: saved history (GET …/messages) plus the live turn being streamed.
 * `conversationId` null = a new chat; the first send creates it and calls `onCreated`.
 */
export function useChat(conversationId: string | null, onCreated?: (id: string) => void) {
  const qc = useQueryClient();
  const [live, setLive] = useState<Live>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const ctrl = useRef<AbortController | null>(null);
  const activeId = useRef<string | null>(conversationId);

  const history = useChatListMessagesInfinite(conversationId ?? "", { limit: 50 }, {
    query: { enabled: !!conversationId, getNextPageParam: (p) => p.next_cursor ?? undefined, initialPageParam: undefined },
  });

  // Switching conversation drops the live turn of the previous one (its stream keeps running server-side until done).
  useEffect(() => {
    if (activeId.current !== conversationId && !(live && activeId.current === null)) {
      ctrl.current?.abort();
      setLive(null);
    }
    activeId.current = conversationId;
    setNotice(null);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [conversationId]);
  useEffect(() => () => ctrl.current?.abort(), []);

  const saved = useMemo(
    () => (history.data?.pages ?? []).slice().reverse().flatMap((p) => p.items.map(toUIMessage)),
    [history.data],
  );
  const messages = live ? [...saved.slice(0, live.base), live.user, live.assistant] : saved;
  const streaming = live?.assistant.status === "streaming";

  const refresh = useCallback(async (id: string) => {
    await qc.invalidateQueries({ queryKey: getChatListMessagesInfiniteQueryKey(id) });
    void qc.invalidateQueries({ queryKey: getChatListConversationsInfiniteQueryKey() });
  }, [qc]);

  const setAssistant = (fn: (m: UIMessage) => UIMessage) =>
    setLive((l) => (l ? { ...l, assistant: fn(l.assistant) } : l));

  const send = useCallback(async (input: SendInput, effort?: "low" | "medium") => {
    if (streaming || (!input.text.trim() && !input.attachments?.length)) return;
    setNotice(null);
    const user: UIMessage = { id: `local-user-${Date.now()}`, role: "user", parts: userParts(input), status: "done", createdAt: now() };
    const assistant: UIMessage = { id: `local-ai-${Date.now()}`, role: "assistant", parts: [], status: "streaming", createdAt: now() };
    setLive({ user, assistant, base: conversationId ? saved.length : 0 });
    let id = conversationId;
    try {
      if (!id) {
        id = (await chatCreateConversation({})).id;
        activeId.current = id;
        onCreated?.(id);
      }
    } catch (e) {
      setAssistant((m) => ({ ...m, status: "error", parts: [problemNotice(e instanceof ApiError ? e.message : "Không tạo được hội thoại")] }));
      return;
    }
    const c = new AbortController();
    ctrl.current = c;
    let finished = false;
    try {
      await streamSSE(`/api/v1/chat/conversations/${id}/messages`, (ev) => {
        if (ev.event === "done") { finished = true; return; }
        if (ev.event === "error") {
          finished = true;
          const p = ev.data as { detail?: string; request_id?: string; code?: string };
          setAssistant((m) => ({ ...m, status: "error",
            parts: m.parts.some((x) => x.kind === "block" && x.type === "notice") ? m.parts : [...m.parts, problemNotice(p?.detail ?? "Lỗi", p?.request_id)] }));
          return;
        }
        setAssistant((m) => ({ ...m, parts: applyEvent(m.parts, ev.event, ev.data) }));
      }, c.signal, { method: "POST", body: JSON.stringify({ text: input.text, attachment_ids: input.attachments?.map((a) => a.id) ?? [], ...(effort ? { effort } : {}) }) });
      if (!finished) setNotice("Mất kết nối, đang tải lại…");
    } catch (e) {
      if (isAbort(e)) {
        setAssistant((m) => ({ ...m, status: "stopped" }));
      } else if (e instanceof ApiError) {
        setAssistant((m) => ({ ...m, status: "error", parts: [...m.parts, problemNotice(e.message, e.problem.request_id)] }));
        return; // nothing was persisted for a rejected request (409/400/413…): keep the local turn visible
      } else {
        setNotice("Mất kết nối, đang tải lại…");
      }
    } finally {
      if (ctrl.current === c) ctrl.current = null;
    }
    if (activeId.current !== id) return;
    await refresh(id);
    setLive(null);
    setNotice(null);
  }, [conversationId, onCreated, refresh, saved.length, streaming]);

  const stop = useCallback(() => {
    const id = activeId.current;
    ctrl.current?.abort();
    if (id) void chatCancel(id).catch(() => {});
  }, []);

  return { messages, streaming, notice, send, stop, history, conversationId };
}
