import { http, HttpResponse } from "msw";
import { expect, it } from "vitest";
import { server } from "@/test/handlers";
import { streamSSE } from "./sse";

it("parses events split across chunks", async () => {
  const enc = new TextEncoder();
  server.use(http.get("/api/v1/chat/demo/stream", () => new HttpResponse(new ReadableStream({
    start(c) {
      c.enqueue(enc.encode('event: token\ndata: {"text":"xin '));
      c.enqueue(enc.encode('"}\n\nevent: token\ndata: {"text":"chào"}\n\n'));
      c.enqueue(enc.encode("event: done\ndata: {}\n\n"));
      c.close();
    },
  }), { headers: { "Content-Type": "text/event-stream" } })));
  const got: { event: string; data: unknown }[] = [];
  await streamSSE("/api/v1/chat/demo/stream", (e) => got.push(e));
  expect(got).toEqual([
    { event: "token", data: { text: "xin " } },
    { event: "token", data: { text: "chào" } },
    { event: "done", data: {} },
  ]);
});

it("handles CRLF, error event and plain-string data", async () => {
  const enc = new TextEncoder();
  server.use(http.get("/api/v1/chat/demo/stream", () => new HttpResponse(new ReadableStream({
    start(c) {
      c.enqueue(enc.encode('data: "hi"\r\n\r\nevent: error\r\ndata: {"detail":"stream interrupted"}\r\n\r\n'));
      c.close();
    },
  }), { headers: { "Content-Type": "text/event-stream" } })));
  const got: { event: string; data: unknown }[] = [];
  await streamSSE("/api/v1/chat/demo/stream", (e) => got.push(e));
  expect(got).toEqual([
    { event: "message", data: "hi" },
    { event: "error", data: { detail: "stream interrupted" } },
  ]);
});
