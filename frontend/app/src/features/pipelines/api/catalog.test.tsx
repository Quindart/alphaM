import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { renderHook, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { expect, it } from "vitest";
import { server } from "@/test/handlers";
import { useNodeCatalog } from "./catalog";

const sample = [{
  type: "vnstock", group: "source", label: "vnstock", provider: "vnstock",
  inputs: [{ name: "symbols", type: "symbols", required: true, multi: false }],
  outputs: [{ name: "quotes", type: "quotes", required: false, multi: false }],
  config_schema: { type: "object", properties: {} },
  provider_state: { state: "needs_key", message: "chưa nạp cấu hình" },
}];

it("loads the node catalog from the admin endpoint", async () => {
  server.use(http.get("/api/v1/admin/pipeline-node-types", () => HttpResponse.json({ items: sample })));
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const { result } = renderHook(() => useNodeCatalog(), { wrapper: ({ children }) => <QueryClientProvider client={qc}>{children}</QueryClientProvider> });
  await waitFor(() => expect(result.current.isSuccess).toBe(true));
  expect(result.current.data?.[0].provider_state?.state).toBe("needs_key");
});
