import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { expect, it, vi } from "vitest";
import { server } from "@/test/handlers";

vi.mock("@tanstack/react-router", () => ({ useNavigate: () => vi.fn() }));
import { PipelinesListPage } from "./PipelinesListPage";

const p = (id: string, slug: string, title: string, chat = false) => ({
  id, slug, title, description: "", enabled_for_chat: chat, graph: { nodes: [], edges: [] }, version: 1,
  last_run_status: "ok", last_run_at: "2026-12-16T02:00:00Z", created_at: "2026-12-16T00:00:00Z", updated_at: "2026-12-16T00:00:00Z",
});

function renderPage() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(<QueryClientProvider client={qc}><PipelinesListPage /></QueryClientProvider>);
}

it("lists pipelines and toggles chat use", async () => {
  let patched: unknown;
  server.use(
    http.get("/api/v1/admin/pipelines", () => HttpResponse.json({ items: [p("1", "symbol_analysis", "Phân tích một mã")] })),
    http.patch("/api/v1/admin/pipelines/:id", async ({ request }) => { patched = await request.json(); return HttpResponse.json(p("1", "symbol_analysis", "Phân tích một mã", true)); }),
  );
  renderPage();
  const row = (await screen.findByText("Phân tích một mã")).closest("tr")!;
  expect(within(row).getByText("symbol_analysis")).toBeInTheDocument();
  await userEvent.click(within(row).getByRole("switch", { name: "Dùng trong chat: Phân tích một mã" }));
  await waitFor(() => expect(patched).toEqual({ enabled_for_chat: true }));
});
