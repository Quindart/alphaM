import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { expect, it } from "vitest";
import { server } from "@/test/handlers";
import { ProviderConfigModal } from "./ProviderConfigModal";

const dnse = {
  id: "dnse", label: "DNSE LightSpeed", category: "market", capabilities: ["quotes"], enabled: true, state: "needs_key",
  health: "untested", last_error: "", config: {}, secrets: {}, fields: [
    { key: "api_key", label: "API key", type: "secret", required: true },
    { key: "account", label: "Số tài khoản", type: "string", required: true },
  ],
};

it("shows last4 for stored secrets and sends keep semantics on save", async () => {
  let body: unknown;
  server.use(
    http.put("/api/v1/admin/integrations/dnse", async ({ request }) => { body = await request.json(); return HttpResponse.json({ ...dnse, state: "ready", secrets: { api_key: "1234" } }); }),
  );
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={qc}><ProviderConfigModal provider={{ ...dnse, secrets: { api_key: "1234" } } as never} onClose={() => {}} /></QueryClientProvider>);
  expect(screen.getByText("Đã lưu: ••••1234")).toBeInTheDocument();
  await userEvent.type(screen.getByLabelText("Số tài khoản"), "0001");
  await userEvent.click(screen.getByRole("button", { name: "Lưu" }));
  await waitFor(() => expect(body).toEqual({ config: { account: "0001" }, secrets: { api_key: "" }, enabled: true }));
});

it("runs a connection test with the draft and shows the result", async () => {
  server.use(http.post("/api/v1/admin/integrations/dnse/test", () => HttpResponse.json({ ok: true, latency_ms: 42 })));
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={qc}><ProviderConfigModal provider={dnse as never} onClose={() => {}} /></QueryClientProvider>);
  await userEvent.click(screen.getByRole("button", { name: "Kiểm tra kết nối" }));
  expect(await screen.findByText(/Kết nối được · 42 ms/)).toBeInTheDocument();
});
