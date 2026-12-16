import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { beforeAll, expect, it, vi } from "vitest";
import { server } from "@/test/handlers";
import { usePipelineStore } from "./graph/store";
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

it("opens the provider modal from the properties panel of a provider node", async () => {
  server.use(
    http.get("/api/v1/admin/pipelines/p1", () => HttpResponse.json({ ...pipeline, graph: { nodes: [{ id: "q", type: "dnse_quotes", config: {}, position: { x: 0, y: 0 } }], edges: [] } })),
    http.get("/api/v1/admin/pipeline-node-types", () => HttpResponse.json({ items: [
      { type: "dnse_quotes", group: "source", label: "DNSE quotes", provider: "dnse", inputs: [], outputs: [], config_schema: {} },
    ] })),
    http.get("/api/v1/admin/integrations", () => HttpResponse.json({ items: [
      { id: "dnse", label: "DNSE LightSpeed", category: "market", capabilities: [], enabled: true, state: "needs_key", fields: [], config: {}, secrets: {} },
    ] })),
  );
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={qc}><PipelineEditorPage id="p1" /></QueryClientProvider>);
  await screen.findAllByText("DNSE quotes");
  act(() => usePipelineStore.getState().select("q"));
  (await screen.findByRole("button", { name: "Cấu hình nguồn" })).click();
  expect(await screen.findByRole("heading", { name: "DNSE LightSpeed" })).toBeInTheDocument();
});

it("gates Run on a saved graph: disabled with a reason while dirty, enabled after save", async () => {
  server.use(
    http.get("/api/v1/admin/pipelines/p1", () => HttpResponse.json(pipeline)),
    http.get("/api/v1/admin/pipeline-node-types", () => HttpResponse.json({ items: [
      { type: "out_text", group: "output", label: "Văn bản", provider: null, inputs: [], outputs: [], config_schema: {} },
    ] })),
  );
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={qc}><PipelineEditorPage id="p1" /></QueryClientProvider>);
  await screen.findByText("Phân tích một mã");
  act(() => usePipelineStore.setState({ dirty: true }));
  expect(screen.getByRole("button", { name: "Chạy" })).toBeDisabled();
  expect(screen.getAllByText("Lưu trước khi chạy").length).toBeGreaterThan(0);
  act(() => usePipelineStore.getState().markSaved());
  expect(screen.getByRole("button", { name: "Chạy" })).toBeEnabled();
  expect(screen.queryByText("Lưu trước khi chạy")).toBeNull();
});
