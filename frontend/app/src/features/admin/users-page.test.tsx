import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { expect, it } from "vitest";
import { server } from "@/test/handlers";
import { UsersPage } from "./users-page";

function renderPage() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(<QueryClientProvider client={qc}><UsersPage /></QueryClientProvider>);
}

it("lists users and disables one", async () => {
  let patched: unknown;
  server.use(http.patch("/api/v1/admin/users/:id", async ({ request }) => {
    patched = await request.json();
    return HttpResponse.json({ id: "00000000-0000-0000-0000-000000000002", email: "joe@x.com", name: "Joe", avatar_url: "", role: "user", status: "disabled", created_at: "2026-01-01T00:00:00Z", last_login_at: "2026-01-02T00:00:00Z" });
  }));
  renderPage();
  const row = (await screen.findByText("joe@x.com")).closest("tr")!;
  await userEvent.click(within(row).getByRole("button", { name: "Khóa" }));
  expect(patched).toEqual({ status: "disabled" });
});

it("refetches the list after PATCH", async () => {
  let joeStatus = "active";
  const joe = () => ({ id: "00000000-0000-0000-0000-000000000002", email: "joe@x.com", name: "Joe", avatar_url: "", role: "user", status: joeStatus, created_at: "2026-01-01T00:00:00Z", last_login_at: "2026-01-02T00:00:00Z" });
  server.use(
    http.get("/api/v1/admin/users", () => HttpResponse.json({ items: [joe()] })),
    http.patch("/api/v1/admin/users/:id", () => { joeStatus = "disabled"; return HttpResponse.json(joe()); }),
  );
  renderPage();
  const row = (await screen.findByText("joe@x.com")).closest("tr")!;
  expect(within(row).getByText("Hoạt động")).toBeInTheDocument();
  await userEvent.click(within(row).getByRole("button", { name: "Khóa" }));
  expect(await within(row).findByText("Đã khóa")).toBeInTheDocument();
});
