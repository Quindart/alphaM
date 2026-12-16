import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { expect, it } from "vitest";
import { server } from "@/test/handlers";
import { IntegrationsPage } from "./IntegrationsPage";

it("lists providers with a text status and a configure button", async () => {
  server.use(http.get("/api/v1/admin/integrations", () => HttpResponse.json({ items: [
    { id: "dnse", label: "DNSE LightSpeed", category: "market", capabilities: ["quotes"], enabled: true, state: "needs_key", health: "untested", last_error: "", config: {}, secrets: {}, fields: [] },
  ] })));
  render(<QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}><IntegrationsPage /></QueryClientProvider>);
  expect(await screen.findByText("DNSE LightSpeed")).toBeInTheDocument();
  expect(screen.getByText("Cần khóa")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Cấu hình" })).toBeInTheDocument();
});
