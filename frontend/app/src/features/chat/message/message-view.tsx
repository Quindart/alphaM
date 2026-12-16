import { useState } from "react";
import { Copy, GitBranch, ThumbsDown, ThumbsUp } from "lucide-react";
import { toast } from "sonner";
import { chatMessageFeedback } from "@/lib/api/gen/chat/chat";
import { BlockView, type BlockHandlers } from "../blocks/registry";
import { ToolsPart } from "../blocks/tools";
import type { Part, UIMessage } from "../types";
import { MarkdownText } from "./markdown";

export type MessageActions = BlockHandlers & {
  onRetry?: (m: UIMessage) => void;
  onContinue?: () => void;
};

export const messageText = (parts: Part[]) => parts.filter((p) => p.kind === "text").map((p) => (p as { md: string }).md).join("\n\n");

const iconBtn = "inline-flex items-center gap-1 rounded-sm px-1 py-0.5 text-text-muted hover:text-text focus-visible:outline focus-visible:outline-1 focus-visible:outline-offset-2 focus-visible:outline-primary";

export function MessageView({ m, last, actions }: { m: UIMessage; last: boolean; actions: MessageActions }) {
  if (m.role === "user") {
    return (
      <article aria-label="Tin của bạn" className="flex flex-col items-end gap-1">
        <span className="text-xs text-text-muted">Bạn</span>
        <div className="max-w-[80%] space-y-2 rounded-sm bg-surface-raised px-3 py-2">
          {m.parts.map((p, i) => p.kind === "text"
            ? <p key={i} className="whitespace-pre-wrap break-words">{p.md}</p>
            : p.kind === "block" ? <BlockView key={i} type={p.type} payload={p.payload} /> : null)}
        </div>
      </article>
    );
  }
  const thinking = m.status === "streaming" && m.parts.length === 0;
  const lastPart = m.parts[m.parts.length - 1];
  return (
    <article aria-label="Trả lời của AlphaM" className="flex flex-col gap-3">
      <span className="text-xs text-text-muted">AlphaM · AI</span>
      {thinking && <p className="text-text-muted">Đang suy nghĩ<span className="motion-safe:animate-pulse">…</span></p>}
      {m.parts.map((p, i) => {
        if (p.kind === "tools") return <ToolsPart key={i} steps={p.steps} />;
        if (p.kind === "block") return <BlockView key={i} type={p.type} payload={p.payload} onSymbol={actions.onSymbol} onUndo={actions.onUndo} />;
        return (
          <div key={i}>
            <MarkdownText md={p.md} />
            {m.status === "streaming" && p === lastPart && <span aria-hidden className="motion-safe:animate-pulse">▍</span>}
          </div>
        );
      })}
      {m.status === "stopped" && (
        <p className="flex items-center gap-3 text-xs text-text-muted">
          Đã dừng
          {last && actions.onContinue && <button onClick={actions.onContinue} className="underline underline-offset-2 hover:text-text">Tiếp tục</button>}
        </p>
      )}
      {m.status === "error" && last && actions.onRetry && (
        <button onClick={() => actions.onRetry?.(m)} className="w-fit text-xs text-text-muted underline underline-offset-2 hover:text-text">Thử lại</button>
      )}
      {m.status === "done" && !m.id.startsWith("local-") && <Toolbar m={m} onRetry={actions.onRetry} />}
    </article>
  );
}

function Toolbar({ m, onRetry }: { m: UIMessage; onRetry?: (m: UIMessage) => void }) {
  const [rating, setRating] = useState<0 | 1 | -1>(0);
  const [comment, setComment] = useState<string | null>(null);
  const rate = async (r: 1 | -1, text = "") => {
    try {
      await chatMessageFeedback(m.id, { rating: r, comment: text || undefined });
      setRating(r);
      if (r === -1 && comment === null) setComment("");
    } catch {
      toast.error("Không gửi được đánh giá");
    }
  };
  const copy = async () => {
    await navigator.clipboard.writeText(messageText(m.parts));
    toast("Đã sao chép");
  };
  return (
    <div className="-mt-1 flex flex-col gap-2 text-xs">
      <div className="flex items-center gap-2">
        <button onClick={copy} className={iconBtn}><Copy size={12} strokeWidth={1.5} /> Sao chép</button>
        {onRetry && <button onClick={() => onRetry(m)} className={iconBtn} title="Tạo nhánh mới và hỏi lại"><GitBranch size={12} strokeWidth={1.5} /> Hỏi lại</button>}
        <button aria-label="Hữu ích" aria-pressed={rating === 1} onClick={() => rate(1)} className={`${iconBtn} ${rating === 1 ? "text-text" : ""}`}><ThumbsUp size={12} strokeWidth={1.5} /></button>
        <button aria-label="Chưa tốt" aria-pressed={rating === -1} onClick={() => rate(-1)} className={`${iconBtn} ${rating === -1 ? "text-text" : ""}`}><ThumbsDown size={12} strokeWidth={1.5} /></button>
      </div>
      {comment !== null && (
        <form className="flex max-w-md gap-2" onSubmit={(e) => { e.preventDefault(); void rate(-1, comment); setComment(null); toast("Cảm ơn góp ý"); }}>
          <input autoFocus value={comment} onChange={(e) => setComment(e.target.value)} maxLength={1000} placeholder="Góp ý (không bắt buộc)"
            aria-label="Góp ý" className="h-7 flex-1 rounded-sm border border-border bg-transparent px-2 outline-none focus:border-border-strong" />
          <button type="submit" className="rounded-sm border border-border-strong px-2 hover:bg-surface-raised">Gửi</button>
        </form>
      )}
    </div>
  );
}
