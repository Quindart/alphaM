import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { expect, it } from "vitest";
import { server } from "@/test/handlers";
import { LLMKeysPage } from "./llm-keys-page";

const key = (id: string, label: string, last4: string, extra = {}) => ({ id, provider: "anthropic", label, last4, priority: 1, enabled: true,
  status: "ok", last_error: "", requests_today: 412, tokens_today: 1_800_000, created_at: "2026-12-16T00:00:00Z", ...extra });

function renderPage() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(<QueryClientProvider client={qc}><LLMKeysPage /></QueryClientProvider>);
}

it("lists keys masked with text statuses and toggles one", async () => {
  let patched: unknown;
  server.use(
    http.get("/api/v1/admin/llm-keys", () => HttpResponse.json({ items: [
      key("a", "Chính", "a1F3"), key("b", "Cũ", "x7Lm", { status: "invalid", enabled: false, last_error: "authentication_error", requests_today: 0, tokens_today: 0 })] })),
    http.patch("/api/v1/admin/llm-keys/:id", async ({ request }) => { patched = await request.json(); return HttpResponse.json(key("a", "Chính", "a1F3", { enabled: false })); }),
  );
  renderPage();
  const row = (await screen.findByText("Chính")).closest("tr")!;
  expect(within(row).getByText("••••a1F3")).toBeInTheDocument();
  expect(within(row).getByText("Hoạt động")).toBeInTheDocument();
  expect(within(row).getByText("412 · 1,8M tk")).toBeInTheDocument();
  expect(screen.getByText(/Không hợp lệ \(authentication_error\)/)).toBeInTheDocument();
  await userEvent.click(within(row).getByRole("switch", { name: "Bật Chính" }));
  await waitFor(() => expect(patched).toEqual({ enabled: false }));
});

it("reorders with the keyboard", async () => {
  let order: unknown;
  server.use(
    http.get("/api/v1/admin/llm-keys", () => HttpResponse.json({ items: [key("a", "Chính", "a1F3"), key("b", "Dự phòng", "9kQ2")] })),
    http.put("/api/v1/admin/llm-keys/order", async ({ request }) => { order = await request.json(); return new HttpResponse(null, { status: 204 }); }),
  );
  renderPage();
  const grip = await screen.findByRole("button", { name: "Đổi thứ tự Dự phòng" });
  grip.focus();
  await userEvent.keyboard(" {ArrowUp} ");
  await waitFor(() => expect(order).toEqual({ ids: ["b", "a"] }));
});

it("bulk-adds keys: tests each line and saves only valid ones", async () => {
  const K1 = "sk-ant-api03-AAAAAAAAAAAAAAAAAAAAa1F3", K2 = "sk-ant-api03-BBBBBBBBBBBBBBBBBBBB9kQ2";
  let created: unknown;
  server.use(
    http.get("/api/v1/admin/llm-keys", () => HttpResponse.json({ items: [] })),
    http.post("/api/v1/admin/llm-keys/test", async ({ request }) => {
      const { key: k } = (await request.json()) as { key: string };
      return HttpResponse.json(k === K1 ? { ok: true, status: "ok" } : { ok: false, status: "invalid", error: "authentication_error" });
    }),
    http.post("/api/v1/admin/llm-keys", async ({ request }) => { created = await request.json(); return HttpResponse.json({ items: [] }, { status: 201 }); }),
  );
  renderPage();
  await userEvent.click(await screen.findByRole("button", { name: "Thêm khóa" }));
  await userEvent.click(screen.getByRole("tab", { name: "Nhiều khóa" }));
  await userEvent.type(screen.getByRole("textbox", { name: "Danh sách khóa" }), `Chính, ${K1}{Enter}${K2}{Enter}sai-khoa`);
  const results = screen.getByRole("list", { name: "Kết quả từng dòng" });
  expect(within(results).getByText(/Khóa phải bắt đầu bằng sk-ant-/)).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Kiểm tra" }));
  expect(await within(results).findByText("Hợp lệ")).toBeInTheDocument();
  expect(await within(results).findByText(/Không hợp lệ \(authentication_error\)/)).toBeInTheDocument();
  expect(screen.getByText("1 khóa sẽ được lưu")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Lưu" }));
  await waitFor(() => expect(created).toEqual({ keys: [{ key: K1, label: "Chính" }] }));
});

it("explains when the master key is missing", async () => {
  server.use(http.get("/api/v1/admin/llm-keys", () => HttpResponse.json(
    { status: 503, code: "secrets_not_configured", detail: "x" }, { status: 503 })));
  renderPage();
  expect(await screen.findByText(/Chưa cấu hình INTEGRATIONS_MASTER_KEY/)).toBeInTheDocument();
});
