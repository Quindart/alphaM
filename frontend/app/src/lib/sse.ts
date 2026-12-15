export type SSEEvent = { event: string; data: unknown };

export async function streamSSE(url: string, onEvent: (e: SSEEvent) => void, signal?: AbortSignal): Promise<void> {
  const res = await fetch(url, { credentials: "include", headers: { Accept: "text/event-stream" }, signal });
  if (!res.ok || !res.body) throw new Error(`SSE HTTP ${res.status}`);
  const reader = res.body.pipeThrough(new TextDecoderStream()).getReader();
  let buf = "";
  for (;;) {
    const { value, done } = await reader.read();
    if (done) break;
    buf += value;
    let idx: number;
    // Normalise CRLF so events are always separated by "\n\n".
    buf = buf.replace(/\r\n/g, "\n");
    while ((idx = buf.indexOf("\n\n")) >= 0) {
      const raw = buf.slice(0, idx);
      buf = buf.slice(idx + 2);
      let event = "message";
      const data: string[] = [];
      for (const line of raw.split("\n")) {
        if (line.startsWith("event:")) event = line.slice(6).trim();
        else if (line.startsWith("data:")) data.push(line.slice(5).trimStart());
      }
      const text = data.join("\n");
      let parsed: unknown = text;
      try { parsed = JSON.parse(text); } catch { /* keep raw string */ }
      onEvent({ event, data: parsed });
    }
  }
}
