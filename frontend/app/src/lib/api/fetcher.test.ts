import { http, HttpResponse } from "msw";
import { describe, expect, it, vi } from "vitest";
import { server } from "@/test/handlers";
import { ApiError, customFetch, setUnauthorizedHandler } from "./fetcher";

describe("customFetch", () => {
  it("returns json on success", async () => {
    const me = await customFetch<{ email: string }>("/api/v1/me", { method: "GET" });
    expect(me.email).toBe("boss@x.com");
  });

  it("throws ApiError with problem and calls 401 handler", async () => {
    server.use(http.get("/api/v1/me", () =>
      HttpResponse.json({ status: 401, code: "unauthenticated", title: "Unauthorized" }, { status: 401, headers: { "Content-Type": "application/problem+json" } })));
    const spy = vi.fn();
    setUnauthorizedHandler(spy);
    await expect(customFetch("/api/v1/me", { method: "GET" })).rejects.toMatchObject({ status: 401, problem: { code: "unauthenticated" } });
    expect(spy).toHaveBeenCalledOnce();
  });

  it("returns undefined on 204", async () => {
    server.use(http.post("/api/v1/auth/logout", () => new HttpResponse(null, { status: 204 })));
    await expect(customFetch("/api/v1/auth/logout", { method: "POST" })).resolves.toBeUndefined();
  });

  it("ApiError is an Error", () => {
    expect(new ApiError(500, { code: "x" })).toBeInstanceOf(Error);
  });
});
