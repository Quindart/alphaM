import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { streamSSE } from "@/lib/sse";

export function SseDemoPage() {
  const [text, setText] = useState("");
  const [running, setRunning] = useState(false);
  const ctrl = useRef<AbortController | null>(null);

  useEffect(() => () => ctrl.current?.abort(), []);

  async function run() {
    ctrl.current?.abort();
    const c = new AbortController();
    ctrl.current = c;
    setText("");
    setRunning(true);
    try {
      await streamSSE("/api/v1/chat/demo/stream?prompt=xin%20chao", (e) => {
        if (e.event === "token") setText((t) => t + (e.data as { text: string }).text);
        if (e.event === "error") setText((t) => t + "\n[lỗi] " + ((e.data as { detail?: string })?.detail ?? JSON.stringify(e.data)));
      }, c.signal);
    } catch (err) {
      if (!(err instanceof DOMException && err.name === "AbortError")) {
        setText((t) => t + "\n[lỗi] " + (err instanceof Error ? err.message : String(err)));
      }
    } finally {
      if (ctrl.current === c) setRunning(false);
    }
  }

  return (
    <div className="max-w-xl p-4">
      <h1 className="mb-3 text-base font-medium">SSE demo (api → gRPC → analysis)</h1>
      <div className="flex gap-2">
        <Button size="sm" onClick={run} disabled={running}>Chạy</Button>
        <Button size="sm" variant="outline" onClick={() => ctrl.current?.abort()} disabled={!running}>Dừng</Button>
      </div>
      <pre data-testid="sse-output" className="mt-3 min-h-24 whitespace-pre-wrap border border-border bg-surface p-3 text-sm">{text}</pre>
    </div>
  );
}
