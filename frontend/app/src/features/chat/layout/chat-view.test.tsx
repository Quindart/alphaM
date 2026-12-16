import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { useState } from "react";
import { expect, it, vi } from "vitest";
import { server } from "@/test/handlers";
import { ChatView } from "./chat-view";

const CID = "11111111-1111-1111-1111-111111111111";
const enc = new TextEncoder();
const sse = (events: [string, unknown][]) => new HttpResponse(new ReadableStream({
  start(c) {
    for (const [e, d] of events) c.enqueue(enc.encode(`event: ${e}\ndata: ${JSON.stringify(d)}\n\n`));
    c.close();
  },
}), { headers: { "Content-Type": "text/event-stream" } });

const saved = (text: string) => ({ items: [
  { id: "m1", seq: 1, role: "user", parts: [{ kind: "text", md: text }], model: "", interrupted: false, created_at: "2026-12-16T03:00:00Z" },
  { id: "m2", seq: 2, role: "assistant", model: "claude-opus-5-5", interrupted: false, created_at: "2026-12-16T03:00:02Z",
    parts: [{ kind: "text", md: "Xin chào" }, { kind: "block", id: "b1", type: "chart", v: 1,
      payload: { kind: "bar", title: "Doanh thu", series: [{ name: "v", points: [{ x: "Q1", y: 1 }] }] } }] },
] });

function Harness({ initial, spy }: { initial: string | null; spy: (id: string) => void }) {
  const [id, setId] = useState(initial);
  return <ChatView conversationId={id} onNavigate={(next) => { spy(next); setId(next); }} />;
}

function renderView(conversationId: string | null, onNavigate = vi.fn()) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={qc}><Harness initial={conversationId} spy={onNavigate} /></QueryClientProvider>);
  return onNavigate;
}

it("creates a conversation, streams tokens and blocks, then shows the saved turn", async () => {
  let body: unknown;
  let persisted = false;
  server.use(
    http.post("/api/v1/chat/conversations", () => HttpResponse.json({ id: CID, title: "", archived: false, created_at: "", updated_at: "" }, { status: 201 })),
    http.post(`/api/v1/chat/conversations/${CID}/messages`, async ({ request }) => {
      body = await request.json();
      persisted = true;
      return sse([["token", { text: "Xin " }], ["block", { id: "b1", type: "chart", v: 1,
        payload: { kind: "bar", title: "Doanh thu", series: [{ name: "v", points: [{ x: "Q1", y: 1 }] }] } }],
        ["token", { text: "chào" }], ["done", { message_id: "m2", usage: {} }]]);
    }),
    http.get(`/api/v1/chat/conversations/${CID}/messages`, () => HttpResponse.json(persisted ? saved("chào bot") : { items: [] })),
  );
  const onNavigate = renderView(null);
  expect(screen.getByText("Hỏi AlphaM về thị trường, mã hoặc kế hoạch của bạn")).toBeInTheDocument();
  await userEvent.type(screen.getByRole("textbox", { name: "Tin nhắn" }), "chào bot{Enter}");
  await waitFor(() => expect(onNavigate).toHaveBeenCalledWith(CID));
  expect(await screen.findByText("chào bot")).toBeInTheDocument();
  expect(await screen.findByRole("img", { name: /Doanh thu/ })).toBeInTheDocument();
  expect(await screen.findByText("Xin chào")).toBeInTheDocument(); // saved turn replaced the live one
  expect(body).toEqual({ text: "chào bot", attachment_ids: [] });
});

it("renders saved history with a toolbar and posts feedback", async () => {
  let fb: unknown;
  server.use(
    http.get(`/api/v1/chat/conversations/${CID}/messages`, () => HttpResponse.json(saved("câu hỏi"))),
    http.post("/api/v1/chat/messages/m2/feedback", async ({ request }) => { fb = await request.json(); return new HttpResponse(null, { status: 204 }); }),
  );
  renderView(CID);
  expect(await screen.findByText("Xin chào")).toBeInTheDocument();
  expect(screen.getByText("AlphaM · AI")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Hữu ích" }));
  await waitFor(() => expect(fb).toEqual({ rating: 1 }));
});

it("keeps a rejected turn visible with the server's reason (409 busy)", async () => {
  server.use(
    http.get(`/api/v1/chat/conversations/${CID}/messages`, () => HttpResponse.json({ items: [] })),
    http.post(`/api/v1/chat/conversations/${CID}/messages`, () => HttpResponse.json(
      { status: 409, code: "conversation_busy", detail: "Hội thoại đang trả lời", request_id: "req-9" }, { status: 409 })),
  );
  renderView(CID);
  await userEvent.type(await screen.findByRole("textbox", { name: "Tin nhắn" }), "hi{Enter}");
  expect(await screen.findByRole("alert")).toHaveTextContent("mã yêu cầu req-9");
  expect(screen.getByText("hi")).toBeInTheDocument();
  server.use(http.post(`/api/v1/chat/conversations/${CID}/messages`, () => sse([["token", { text: "ok" }], ["done", { message_id: "x", usage: {} }]])));
  await userEvent.click(screen.getByRole("button", { name: "Thử lại" }));
  await waitFor(() => expect(screen.queryByRole("alert")).not.toBeInTheDocument());
});

it("shows the persisted interrupted turn after a stream error", async () => {
  let sent = false;
  server.use(
    http.get(`/api/v1/chat/conversations/${CID}/messages`, () => HttpResponse.json(sent ? { items: [
      { id: "u1", seq: 1, role: "user", parts: [{ kind: "text", md: "hi" }], model: "", interrupted: false, created_at: "2026-12-16T03:00:00Z" },
      { id: "a1", seq: 2, role: "assistant", model: "", interrupted: true, created_at: "2026-12-16T03:00:01Z",
        parts: [{ kind: "block", id: "n", type: "notice", v: 1, payload: { level: "failed", text: "Không trả lời được" } }] },
    ] } : { items: [] })),
    http.post(`/api/v1/chat/conversations/${CID}/messages`, () => {
      sent = true;
      return sse([["error", { status: 502, code: "stream_failed", detail: "stream interrupted", request_id: "req-9" }]]);
    }),
  );
  renderView(CID);
  await userEvent.type(await screen.findByRole("textbox", { name: "Tin nhắn" }), "hi{Enter}");
  expect(await screen.findByRole("alert")).toHaveTextContent("Không trả lời được");
});

it("offers slash commands", async () => {
  server.use(http.get(`/api/v1/chat/conversations/${CID}/messages`, () => HttpResponse.json({ items: [] })));
  renderView(CID);
  const box = await screen.findByRole("textbox", { name: "Tin nhắn" });
  await userEvent.type(box, "/pl");
  expect(screen.getByRole("option", { name: /\/plan/ })).toBeInTheDocument();
  await userEvent.keyboard("{Enter}");
  expect(box).toHaveValue("Lập kế hoạch giao dịch swing cho mã ");
});
