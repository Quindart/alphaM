import { expect, test } from "@playwright/test";

test("landing có nút đăng nhập", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("link", { name: "Đăng nhập" })).toHaveAttribute(
    "href",
    "/api/v1/auth/google/login?redirect_to=/app",
  );
});

test("API chưa đăng nhập trả 401 problem+json", async ({ playwright, baseURL }) => {
  const anon = await playwright.request.newContext({ baseURL, storageState: { cookies: [], origins: [] } });
  const res = await anon.get("/api/v1/me");
  expect(res.status()).toBe(401);
  expect(res.headers()["content-type"]).toContain("application/problem+json");
  expect((await res.json()).code).toBe("unauthenticated");
});

test("đăng nhập Google chuyển hướng kèm PKCE", async ({ playwright, baseURL }) => {
  const anon = await playwright.request.newContext({ baseURL, storageState: { cookies: [], origins: [] } });
  const res = await anon.get("/api/v1/auth/google/login", { maxRedirects: 0 });
  expect(res.status()).toBe(302);
  const loc = res.headers()["location"];
  expect(loc).toMatch(/^https:\/\/accounts\.google\.com\//);
  expect(loc).toContain("code_challenge=");
  expect(loc).toContain("code_challenge_method=S256");
  expect(loc).toContain("state=");
});

test.describe("đã đăng nhập (admin smoke)", () => {
  test.skip(!process.env.SMOKE_SID, "cần SMOKE_SID từ admincli mint-session");

  test("trang người dùng hiển thị danh sách", async ({ page }) => {
    await page.goto("/app/admin/users");
    await expect(page.getByRole("heading", { name: "Người dùng" })).toBeVisible();
    await expect(page.getByRole("cell", { name: "smoke@alpham.local" }).first()).toBeVisible();
  });

  test("SSE demo stream qua api → gRPC → analysis", async ({ page }) => {
    await page.goto("/app/system/sse-demo");
    await page.getByRole("button", { name: "Chạy" }).click();
    await expect(page.getByTestId("sse-output")).toContainText("kết nối gRPC hoạt động", { timeout: 15_000 });
  });
});
