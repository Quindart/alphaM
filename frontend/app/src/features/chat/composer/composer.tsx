import { type ClipboardEvent, type DragEvent, type KeyboardEvent, useEffect, useRef, useState } from "react";
import { ArrowUp, FileText, Loader2, Paperclip, Square, X } from "lucide-react";
import { toast } from "sonner";
import { ApiError } from "@/lib/api/fetcher";
import type { Attachment } from "@/lib/api/gen/model";
import { ACCEPT, MAX_FILES, uploadAttachment } from "../api/upload";
import { useDensity } from "../density";
import { matchCommands } from "./commands";

type Pending = { key: string; name: string; status: "uploading" | "ready"; att?: Attachment };

export function Composer({ streaming, onSend, onStop, autoFocus }: {
  streaming: boolean; onSend: (text: string, attachments: Attachment[]) => void; onStop: () => void; autoFocus?: boolean;
}) {
  const [text, setText] = useState("");
  const [files, setFiles] = useState<Pending[]>([]);
  const [drag, setDrag] = useState(false);
  const [sel, setSel] = useState(0);
  const ta = useRef<HTMLTextAreaElement>(null);
  const fileInput = useRef<HTMLInputElement>(null);
  const dock = useDensity() === "dock";
  const cmds = matchCommands(text);
  const uploading = files.some((f) => f.status === "uploading");
  const canSend = !streaming && !uploading && (text.trim() !== "" || files.length > 0);

  // Auto-grow up to 8 lines.
  useEffect(() => {
    const el = ta.current;
    if (!el) return;
    el.style.height = "auto";
    const line = parseFloat(getComputedStyle(el).lineHeight) || 20;
    el.style.height = `${Math.min(el.scrollHeight, line * 8)}px`;
  }, [text]);

  async function addFiles(list: FileList | File[]) {
    const incoming = Array.from(list).slice(0, Math.max(0, MAX_FILES - files.length));
    if (list.length > incoming.length) toast.error(`Tối đa ${MAX_FILES} tệp mỗi tin`);
    for (const f of incoming) {
      const key = `${f.name}-${f.size}-${Math.random()}`;
      setFiles((fs) => [...fs, { key, name: f.name, status: "uploading" }]);
      try {
        const att = await uploadAttachment(f);
        setFiles((fs) => fs.map((x) => (x.key === key ? { ...x, status: "ready", att } : x)));
      } catch (e) {
        setFiles((fs) => fs.filter((x) => x.key !== key));
        toast.error(`${f.name}: ${e instanceof ApiError ? e.message : "tải lên thất bại"}`);
      }
    }
  }

  function submit() {
    if (!canSend) return;
    onSend(text.trim(), files.flatMap((f) => (f.att ? [f.att] : [])));
    setText("");
    setFiles([]);
  }

  function onKeyDown(e: KeyboardEvent<HTMLTextAreaElement>) {
    if (cmds.length > 0) {
      if (e.key === "ArrowDown" || e.key === "ArrowUp") {
        e.preventDefault();
        setSel((s) => (s + (e.key === "ArrowDown" ? 1 : cmds.length - 1)) % cmds.length);
        return;
      }
      if (e.key === "Enter" || e.key === "Tab") {
        e.preventDefault();
        setText(cmds[Math.min(sel, cmds.length - 1)].template);
        setSel(0);
        return;
      }
    }
    if (e.key === "Escape" && streaming) { e.preventDefault(); onStop(); return; }
    if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) { e.preventDefault(); submit(); }
  }

  const onPaste = (e: ClipboardEvent) => {
    if (e.clipboardData.files.length) { e.preventDefault(); void addFiles(e.clipboardData.files); }
  };
  const onDrop = (e: DragEvent) => {
    e.preventDefault();
    setDrag(false);
    if (e.dataTransfer.files.length) void addFiles(e.dataTransfer.files);
  };

  return (
    <div className="relative">
      {cmds.length > 0 && (
        <ul role="listbox" aria-label="Lệnh" className="absolute bottom-full mb-1 w-64 rounded-sm border border-border-strong bg-surface-raised p-1 text-sm">
          {cmds.map((c, i) => (
            <li key={c.cmd} role="option" aria-selected={i === sel}
              onMouseDown={(e) => { e.preventDefault(); setText(c.template); ta.current?.focus(); }}
              className={`flex cursor-pointer justify-between rounded-sm px-2 py-1 ${i === sel ? "bg-border" : ""}`}>
              <span className="num">{c.cmd}</span><span className="text-xs text-text-muted">{c.hint}</span>
            </li>
          ))}
        </ul>
      )}
      <div onDragOver={(e) => { e.preventDefault(); setDrag(true); }} onDragLeave={() => setDrag(false)} onDrop={onDrop}
        className={`rounded-sm border bg-surface px-3 pt-2 pb-1.5 focus-within:border-border-strong ${drag ? "border-text-muted" : "border-border"}`}>
        {files.length > 0 && (
          <ul className="mb-2 flex flex-wrap gap-1.5">
            {files.map((f) => (
              <li key={f.key} className="flex items-center gap-1.5 rounded-sm border border-border px-1.5 py-0.5 text-xs">
                {f.status === "uploading" ? <Loader2 size={12} className="motion-safe:animate-spin" aria-label="Đang tải lên" /> : <FileText size={12} strokeWidth={1.5} />}
                <span className="max-w-40 truncate">{f.name}</span>
                <button aria-label={`Bỏ ${f.name}`} onClick={() => setFiles((fs) => fs.filter((x) => x.key !== f.key))} className="text-text-muted hover:text-text"><X size={12} /></button>
              </li>
            ))}
          </ul>
        )}
        <textarea ref={ta} rows={1} value={text} autoFocus={autoFocus} aria-label="Tin nhắn"
          onChange={(e) => { setText(e.target.value); setSel(0); }} onKeyDown={onKeyDown} onPaste={onPaste}
          placeholder="Hỏi về mã, chiến lược…  / lệnh"
          className={`block w-full resize-none bg-transparent outline-none placeholder:text-text-disabled ${dock ? "text-sm leading-5" : "text-base leading-[22px]"}`} />
        <div className="mt-1 flex items-center">
          <button type="button" aria-label="Đính kèm tệp" onClick={() => fileInput.current?.click()} disabled={files.length >= MAX_FILES}
            className="rounded-sm p-1 text-text-muted hover:text-text disabled:text-text-disabled"><Paperclip size={14} strokeWidth={1.5} /></button>
          <input ref={fileInput} type="file" accept={ACCEPT} multiple hidden onChange={(e) => { if (e.target.files) void addFiles(e.target.files); e.target.value = ""; }} />
          {streaming ? (
            <button type="button" aria-label="Dừng" onClick={onStop} className="ml-auto flex h-7 w-7 items-center justify-center rounded-sm bg-primary text-bg">
              <Square size={10} fill="currentColor" />
            </button>
          ) : (
            <button type="button" aria-label="Gửi" onClick={submit} disabled={!canSend}
              className="ml-auto flex h-7 w-7 items-center justify-center rounded-sm bg-primary text-bg disabled:bg-border disabled:text-text-disabled">
              <ArrowUp size={14} />
            </button>
          )}
        </div>
      </div>
    </div>
  );
}
