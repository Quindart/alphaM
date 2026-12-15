import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";

export const users = [
  { id: "00000000-0000-0000-0000-000000000001", email: "boss@x.com", name: "Boss", avatar_url: "", role: "admin", status: "active", created_at: "2026-01-01T00:00:00Z", last_login_at: "2026-01-02T00:00:00Z" },
  { id: "00000000-0000-0000-0000-000000000002", email: "joe@x.com", name: "Joe", avatar_url: "", role: "user", status: "active", created_at: "2026-01-01T00:00:00Z", last_login_at: "2026-01-02T00:00:00Z" },
];

export const server = setupServer(
  http.get("/api/v1/me", () => HttpResponse.json(users[0])),
  http.get("/api/v1/admin/users", () => HttpResponse.json({ items: users, next_cursor: null })),
  http.patch("/api/v1/admin/users/:id", async ({ params, request }) => {
    const body = (await request.json()) as Record<string, string>;
    const u = users.find((x) => x.id === params.id)!;
    return HttpResponse.json({ ...u, ...body });
  }),
);
