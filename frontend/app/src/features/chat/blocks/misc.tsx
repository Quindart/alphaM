import { Ban, CircleAlert, Clock, ExternalLink, FileText, Info, Undo2 } from "lucide-react";
import { fmtBytes, fmtStamp } from "../format";
import type { ActionPayload, AttachmentPayload, CitationPayload, NoticePayload } from "./schemas";

const NOTICE_ICON = { stale: Clock, limit: Ban, failed: CircleAlert, info: Info } as const;

export function NoticeBlock({ p }: { p: NoticePayload }) {
  const Icon = NOTICE_ICON[p.level];
  return (
    <p role={p.level === "failed" ? "alert" : "status"} className="flex items-start gap-1.5 text-xs text-text-muted">
      <Icon size={12} strokeWidth={1.5} className="mt-0.5 shrink-0" />{p.text}
    </p>
  );
}

export function ActionBlock({ p, onUndo }: { p: ActionPayload; onUndo?: (id: string) => void }) {
  return (
    <p className="flex items-center gap-2 text-sm">
      <ExternalLink size={12} strokeWidth={1.5} className="text-text-muted" />
      <span>{p.description}</span>
      {p.undoable && p.action_id && onUndo && (
        <button onClick={() => onUndo(p.action_id!)} className="ml-1 inline-flex items-center gap-1 text-xs text-text-muted hover:text-text">
          <Undo2 size={12} /> Hoàn tác
        </button>
      )}
    </p>
  );
}

export function CitationBlock({ p }: { p: CitationPayload }) {
  const meta = [p.source, fmtStamp(p.published_at)].filter(Boolean).join(" · ");
  return (
    <div id={`cite-${p.index}`} className="text-xs">
      <span className="num mr-1.5 text-text-muted">[{p.index}]</span>
      {p.url && /^https?:\/\//.test(p.url)
        ? <a href={p.url} target="_blank" rel="noreferrer noopener" className="underline decoration-border-strong underline-offset-2 hover:decoration-text">{p.title}</a>
        : <span>{p.title}</span>}
      {meta && <span className="text-text-muted"> · {meta}</span>}
      {p.snippet && <p className="mt-0.5 text-text-muted">{p.snippet}</p>}
    </div>
  );
}

export const attachmentURL = (fileId: string) => `/api/v1/chat/attachments/${encodeURIComponent(fileId)}`;

export function AttachmentBlock({ p }: { p: AttachmentPayload }) {
  if ("file_id" in p) {
    const href = attachmentURL(p.file_id);
    if (p.mime.startsWith("image/")) {
      return (
        <a href={href} target="_blank" rel="noreferrer" className="block w-fit">
          <img src={href} alt={p.name} loading="lazy" className="max-h-40 max-w-60 rounded-sm border border-border object-cover" />
        </a>
      );
    }
    return (
      <a href={href} target="_blank" rel="noreferrer" className="flex w-fit items-center gap-2 rounded-sm border border-border px-2 py-1.5 text-xs hover:bg-surface-raised">
        <FileText size={14} strokeWidth={1.5} />
        <span className="max-w-52 truncate">{p.name}</span>
        {p.size !== undefined && <span className="text-text-muted">{fmtBytes(p.size)}</span>}
      </a>
    );
  }
  if (!p.url.startsWith("/api/")) return null; // external images only through the media proxy (chat-3)
  return (
    <figure className="w-fit">
      <img src={p.url} alt={p.alt ?? ""} loading="lazy" className="max-h-80 rounded-sm border border-border" />
      {p.source && <figcaption className="mt-1 text-xs text-text-muted">Nguồn: {p.source}</figcaption>}
    </figure>
  );
}
