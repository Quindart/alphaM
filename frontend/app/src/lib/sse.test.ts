import { http, HttpResponse } from "msw";
import { afterEach, describe, expect, it, vi } from "vitest";
import { server } from "@/test/handlers";
import { ApiError, setUnauthorizedHandler } from "./api/fetcher";
import { streamSSE, type SSEEvent } from "./sse";

const URL = "/api/v1/chat/demo/stream";
const enc = new TextEncoder();

function serve(chunks: (string | Uint8Array)[]) {
  server.use(http.get(URL, () => new HttpResponse(new ReadableStream({
    start(c) {
      for (const ch of chunks) c.enqueue(typeof ch === "string" ? enc.encode(ch) : ch);
      c.close();
    },
  }), { headers: { "Content-Type": "text/event-stream" } })));
}
async function collect(signal?: AbortSignal) {
  const got: SSEEvent[] = [];
  await streamSSE(URL, (e) => got.push(e), signal);
  return got;
}

afterEach(() => setUnauthorizedHandler(() => {}));

describe("streamSSE", () => {
  it("parses events split across chunks", async () => {
    serve([
      'event: token\ndata: {"text":"xin ',
      '"}\n\nevent: token\ndata: {"text":"chào"}\n\n',
      "event: done\ndata: {}\n\n",
    ]);
    expect(await collect()).toEqual([
      { event: "token", data: { text: "xin " } },
      { event: "token", data: { text: "chào" } },
      { event: "done", data: {} },
    ]);
  });

  it("handles CRLF, error event and plain-string data", async () => {
    serve(['data: "hi"\r\n\r\nevent: error\r\ndata: {"detail":"stream interrupted"}\r\n\r\n']);
    expect(await collect()).toEqual([
      { event: "message", data: "hi" },
      { event: "error", data: { detail: "stream interrupted" } },
    ]);
  });

  it("handles \\r and \\n arriving in different chunks", async () => {
    serve(["event: token\r", '\ndata: {"a":1}\r', "\n\r", "\n"]);
    expect(await collect()).toEqual([{ event: "token", data: { a: 1 } }]);
  });

  it("handles a multi-byte UTF-8 character split across chunks", async () => {
    const bytes = enc.encode('data: {"t":"chào ế"}\n\n');
    const cut = bytes.indexOf(0xc3) + 1; // middle of "à"
    serve([bytes.slice(0, cut), bytes.slice(cut)]);
    expect(await collect()).toEqual([{ event: "message", data: { t: "chào ế" } }]);
  });

  it("joins multi-line data and strips exactly one leading space", async () => {
    serve(["data: a\ndata:  b\n\n"]);
    expect(await collect()).toEqual([{ event: "message", data: "a\n b" }]);
  });

  it("does not dispatch comment-only blocks", async () => {
    serve([": ping\n\n", 'data: {"x":1}\n\n', ": ping\n\n"]);
    expect(await collect()).toEqual([{ event: "message", data: { x: 1 } }]);
  });

  it("stops iterating when aborted", async () => {
    server.use(http.get(URL, () => new HttpResponse(new ReadableStream({
      start(c) { c.enqueue(enc.encode('data: {"n":1}\n\n')); }, // never closes
    }), { headers: { "Content-Type": "text/event-stream" } })));
    const ac = new AbortController();
    const got: SSEEvent[] = [];
    const p = streamSSE(URL, (e) => { got.push(e); ac.abort(); }, ac.signal);
    await expect(p).rejects.toMatchObject({ name: "AbortError" });
    expect(got).toHaveLength(1);
  });

  it("non-OK response throws ApiError with code and calls the 401 hook", async () => {
    const spy = vi.fn();
    setUnauthorizedHandler(spy);
    server.use(http.get(URL, () => HttpResponse.json(
      { status: 401, code: "unauthenticated", title: "Unauthorized" },
      { status: 401, headers: { "Content-Type": "application/problem+json" } })));
    const err = (await streamSSE(URL, () => {}).catch((e: unknown) => e)) as ApiError;
    expect(err).toBeInstanceOf(ApiError);
    expect(err.problem.code).toBe("unauthenticated");
    expect(spy).toHaveBeenCalledOnce();
  });

  it("sends a JSON POST body when init is given", async () => {
    let got: { method: string; ct: string | null; body: unknown } | undefined;
    server.use(http.post(URL, async ({ request }) => {
      got = { method: request.method, ct: request.headers.get("Content-Type"), body: await request.json() };
      return new HttpResponse('event: done\ndata: {}\n\n', { headers: { "Content-Type": "text/event-stream" } });
    }));
    const events: SSEEvent[] = [];
    await streamSSE(URL, (e) => events.push(e), undefined, { method: "POST", body: JSON.stringify({ text: "hi" }) });
    expect(got).toEqual({ method: "POST", ct: "application/json", body: { text: "hi" } });
    expect(events).toEqual([{ event: "done", data: {} }]);
  });
});
