import { apiErrorFromResponse } from "./api/fetcher";

export type SSEEvent = { event: string; data: unknown };

// Per the SSE spec, strip exactly one leading space from a field value.
const value = (s: string) => (s.startsWith(" ") ? s.slice(1) : s);

function dispatch(raw: string, onEvent: (e: SSEEvent) => void) {
  let event = "message";
  const data: string[] = [];
  for (const line of raw.split("\n")) {
    if (line.startsWith("event:")) event = value(line.slice(6));
    else if (line.startsWith("data:")) data.push(value(line.slice(5)));
  }
  if (data.length === 0) return; // comment-only (": ping") or data-less block
  const text = data.join("\n");
  let parsed: unknown = text;
  try { parsed = JSON.parse(text); } catch { /* keep raw string */ }
  onEvent({ event, data: parsed });
}

export async function streamSSE(url: string, onEvent: (e: SSEEvent) => void, signal?: AbortSignal): Promise<void> {
  const res = await fetch(url, { credentials: "include", headers: { Accept: "text/event-stream" }, signal });
  if (!res.ok) throw await apiErrorFromResponse(res);
  if (!res.body) throw new Error("SSE response has no body");
  const reader = res.body.pipeThrough(new TextDecoderStream()).getReader();
  let buf = "";
  try {
    for (;;) {
      const { value: chunk, done } = await reader.read();
      if (done) break;
      // Normalise CRLF; a lone trailing "\r" waits for its "\n" in the next chunk.
      buf = (buf + chunk).replace(/\r\n/g, "\n");
      let idx: number;
      while ((idx = buf.indexOf("\n\n")) >= 0) {
        const raw = buf.slice(0, idx);
        buf = buf.slice(idx + 2);
        dispatch(raw, onEvent);
      }
    }
  } finally {
    reader.cancel().catch(() => {});
  }
}
