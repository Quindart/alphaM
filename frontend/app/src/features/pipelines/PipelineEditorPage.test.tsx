import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { beforeAll, expect, it, vi } from "vitest";
import { server } from "@/test/handlers";
import { PipelineEditorPage } from "./PipelineEditorPage";

// jsdom lacks ResizeObserver, which React Flow needs.
beforeAll(() => {
  vi.stubGlobal("ResizeObserver", class { observe() {} unobserve() {} disconnect() {} });
});

const pipeline = { id: "p1", slug: "symbol_analysis", title: "Phân tích một mã", description: "", enabled_for_chat: true, version: 3,
  graph: { nodes: [{ id: "o", type: "out_text", config: { title: "Nhận định" }, position: { x: 300, y: 0 } }], edges: [] },
  created_at: "2026-12-16T00:00:00Z", updated_at: "2026-12-16T00:00:00Z" };

it("loads the pipeline into the canvas and shows the version and unsaved state", async () => {
  server.use(
    http.get("/api/v1/admin/pipelines/p1", () => HttpResponse.json(pipeline)),
    http.get("/api/v1/admin/pipeline-node-types", () => HttpResponse.json({ items: [
      { type: "out_text", group: "output", label: "Văn bản", provider: null, inputs: [{ name: "text", type: "text", required: true, multi: false }], outputs: [], config_schema: {} },
    ] })),
  );
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={qc}><PipelineEditorPage id="p1" /></QueryClientProvider>);
  expect(await screen.findByText("Phân tích một mã")).toBeInTheDocument();
  expect(screen.getByText(/v3/)).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Chạy" })).toBeDisabled(); // out_text.text is required and unwired
});
