import { http, HttpResponse } from "msw";
import { afterEach, describe, expect, it, vi } from "vitest";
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

describe("customFetch error handling", () => {
  afterEach(() => setUnauthorizedHandler(() => {}));
  const hit = (status: number, body: BodyInit | null, ct?: string) =>
    server.use(http.get("/api/v1/me", () => new HttpResponse(body, { status, headers: ct ? { "Content-Type": ct } : {} })));

  it("non-JSON error body falls back to a synthetic problem", async () => {
    hit(502, "<html>bad gateway</html>", "text/html");
    await expect(customFetch("/api/v1/me", { method: "GET" })).rejects.toMatchObject({ status: 502, problem: { code: "http_502" } });
  });

  it("malformed JSON error body still throws ApiError", async () => {
    hit(500, "{not json", "application/problem+json");
    const err = (await customFetch("/api/v1/me", { method: "GET" }).catch((e: unknown) => e)) as ApiError;
    expect(err).toBeInstanceOf(ApiError);
    expect(err.problem.code).toBe("http_500");
  });

  it("JSON that is not a problem falls back", async () => {
    hit(500, JSON.stringify({ foo: 1 }), "application/json");
    await expect(customFetch("/api/v1/me", { method: "GET" })).rejects.toMatchObject({ problem: { code: "http_500" } });
  });

  it("401 with empty body still calls the handler", async () => {
    const spy = vi.fn();
    setUnauthorizedHandler(spy);
    hit(401, null);
    await expect(customFetch("/api/v1/me", { method: "GET" })).rejects.toBeInstanceOf(ApiError);
    expect(spy).toHaveBeenCalledOnce();
  });

  it("503 does not call the handler", async () => {
    const spy = vi.fn();
    setUnauthorizedHandler(spy);
    hit(503, JSON.stringify({ status: 503, code: "session_unavailable", title: "x" }), "application/problem+json");
    await expect(customFetch("/api/v1/me", { method: "GET" })).rejects.toMatchObject({ status: 503, problem: { code: "session_unavailable" } });
    expect(spy).not.toHaveBeenCalled();
  });

  it("2xx with empty body returns undefined", async () => {
    hit(200, null, "application/json");
    await expect(customFetch("/api/v1/me", { method: "GET" })).resolves.toBeUndefined();
  });
});
