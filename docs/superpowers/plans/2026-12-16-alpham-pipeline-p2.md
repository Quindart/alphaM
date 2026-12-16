# AlphaM Pipeline P2 (frontend canvas, cấu hình nguồn) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Admin dựng pipeline bằng chuột trên canvas kéo thả (kéo node, nối dây theo kiểu cổng), lưu/tải, chạy và xem kết quả qua SSE; cấu hình khóa từng nguồn bằng modal sinh từ schema; trang Nguồn dữ liệu.

**Architecture:** Logic thuần (kiểu cổng, kiểm tra graph, store có undo) nằm trong `src/features/pipelines/graph/` và được test không cần DOM. Canvas dùng `@xyflow/react` (React Flow, MIT) làm lớp hiển thị; state đồ thị nằm trong store zustand để canvas chỉ đọc/ghi qua hàm. Form cấu hình node và modal nguồn được sinh từ JSON Schema do backend trả về, một bộ component dùng chung. Gọi API dùng lại `customFetch` và các hook sinh bởi orval; chạy pipeline dùng `streamSSE` (POST) có sẵn.

**Tech Stack:** React 19, TypeScript, @tanstack/react-router, @tanstack/react-query, zustand 5, react-hook-form, zod, radix-ui, sonner, vitest, @testing-library/react, msw, @xyflow/react (phiên bản cố định sau khi cài).

**Spec:** `docs/superpowers/specs/2026-12-16-alpham-pipeline-canvas-design.md` (§4.1 kiểu cổng, §4.2 danh mục node, §4.3 ràng buộc graph, §7 API, §9 giao diện canvas, §9a modal cấu hình nguồn, §10 xử lý lỗi, §14 khóa và nguồn dự phòng). Backend P1 đã xong; plan này chỉ làm frontend.

## Global Constraints

- Đơn sắc theo design system (spec §9): kiểu cổng phân biệt bằng hình dạng + nhãn, không bằng màu. Dùng token có sẵn (`text-text-muted`, `border-border`, `bg-surface`…) như `src/features/admin/llm-keys/llm-keys-page.tsx`.
- Ràng buộc graph (spec §4.3): DAG (không vòng); tối đa 30 node; cổng `multi` nhận tối đa 8 dây; cổng thường một dây; node có `required` input phải được nối (nút Chạy bị khóa và hiện lý do).
- Kiểu cổng (spec §4.1, ruling R7): cổng vào `any` nhận mọi kiểu kể cả `params`; cổng vào `table` nhận `quotes`, `candles`, `fundamentals`, `news`, `table`; các cặp khác phải trùng kiểu.
- Secret không bao giờ hiển thị đầy đủ: chỉ `last4` (spec §9a). Ô secret để trống nghĩa là giữ nguyên; xóa gửi `null`.
- Lỗi hiển thị bằng tiếng Việt; mọi lỗi API đi qua `ApiError` (`src/lib/api/fetcher.ts`).
- Mỗi commit chạy được: `pnpm --dir frontend/app test` và `pnpm --dir frontend/app typecheck` xanh.

## File Structure

| File | Trách nhiệm |
|---|---|
| `frontend/app/src/features/pipelines/api/catalog.ts` | Kiểu danh mục node, hook lấy `pipeline-node-types`, kiểu Graph của API |
| `frontend/app/src/features/pipelines/graph/model.ts` | Hàm thuần: `canConnect`, `validateGraph`, `toApiGraph`, `fromApiGraph`, `NodeInstance`, `WireEdge` |
| `frontend/app/src/features/pipelines/graph/store.ts` | Zustand store: nodes, edges, add/move/remove/connect, undo/redo, dirty |
| `frontend/app/src/features/pipelines/canvas/PipelineCanvas.tsx` | React Flow: hiển thị, kéo thả từ palette, nối dây có kiểm tra |
| `frontend/app/src/features/pipelines/canvas/PortShape.tsx` | Hình dạng ổ cắm theo kiểu cổng |
| `frontend/app/src/features/pipelines/canvas/NodeCard.tsx` | Node card (ổ cắm, nhãn, trạng thái chạy) |
| `frontend/app/src/features/pipelines/canvas/Palette.tsx` | Thư viện node: tìm kiếm, nhóm, kéo thả |
| `frontend/app/src/features/pipelines/panel/SchemaForm.tsx` | Form sinh từ JSON Schema (dùng cho node config và modal nguồn) |
| `frontend/app/src/features/pipelines/panel/PropertiesPanel.tsx` | Thuộc tính node đang chọn: cấu hình, xem preview, lỗi |
| `frontend/app/src/features/pipelines/run/useRunPipeline.ts` | Chạy qua SSE, cập nhật trạng thái node, hủy |
| `frontend/app/src/features/pipelines/run/RunDialog.tsx` | Hỏi giá trị tham số trước khi chạy |
| `frontend/app/src/features/pipelines/PipelinesListPage.tsx` | Danh sách pipeline, tạo, bật chat, xóa |
| `frontend/app/src/features/pipelines/PipelineEditorPage.tsx` | Trang chỉnh sửa: thanh trên, canvas, panel, lưu, chạy |
| `frontend/app/src/features/integrations/ProviderConfigModal.tsx` | Modal cấu hình nguồn sinh từ schema |
| `frontend/app/src/features/integrations/IntegrationsPage.tsx` | Trang Nguồn dữ liệu |
| `frontend/app/src/features/integrations/payload.ts` | Hàm thuần dựng payload lưu/kiểm tra (keep/delete) |
| `frontend/app/src/router.tsx` | Thêm 4 route admin |
| `frontend/app/src/features/shell/app-layout.tsx` | Thêm 2 link vào menu admin |

Test đặt cạnh file theo tên `*.test.ts(x)`, dùng `src/test/handlers.ts` (msw) có sẵn.

---

### Task 1: Cài @xyflow/react và kiểu danh mục node

**Files:**
- Modify: `frontend/app/package.json`, `frontend/app/pnpm-lock.yaml` (bằng lệnh cài)
- Create: `frontend/app/src/features/pipelines/api/catalog.ts`
- Test: `frontend/app/src/features/pipelines/api/catalog.test.tsx`

**Interfaces:**
- Produces: `type PortType`, `type PortDef = { name; type: PortType; required: boolean; multi: boolean }`, `type NodeTypeDef = { type; group: "input"|"source"|"process"|"ai"|"output"; label; provider: string|null; inputs: PortDef[]; outputs: PortDef[]; config_schema: JsonSchema; provider_state?: { state: "ready"|"disabled"|"needs_key"|"error"; message: string } }`, `useNodeCatalog(): UseQueryResult<NodeTypeDef[]>`, `fetchNodeCatalog(): Promise<NodeTypeDef[]>`.

- [ ] **Step 1: Cài thư viện và cố định phiên bản**

Run: `cd /Users/quindart/alphaM/frontend/app && pnpm add -E @xyflow/react`
Expected: `package.json` có `"@xyflow/react": "<x.y.z>"` (không có dấu `^`), lockfile cập nhật.

- [ ] **Step 2: Viết test lỗi trước**

```tsx
// frontend/app/src/features/pipelines/api/catalog.test.tsx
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
```

- [ ] **Step 3: Chạy test, kỳ vọng FAIL**

Run: `pnpm --dir frontend/app vitest run src/features/pipelines/api/catalog.test.tsx`
Expected: FAIL, `Cannot find module './catalog'`.

- [ ] **Step 4: Viết catalog.ts**

```ts
// frontend/app/src/features/pipelines/api/catalog.ts
import { useQuery } from "@tanstack/react-query";
import { customFetch } from "@/lib/api/fetcher";

export type PortType = "symbols" | "quotes" | "candles" | "fundamentals" | "news" | "table" | "text" | "params" | "any";
export type PortDef = { name: string; type: PortType; required: boolean; multi: boolean };
export type JsonSchema = { type?: string; properties?: Record<string, JsonSchemaProp>; required?: string[]; [k: string]: unknown };
export type JsonSchemaProp = { type?: string; title?: string; description?: string; default?: unknown; enum?: unknown[]; items?: JsonSchemaProp; minimum?: number; maximum?: number; anyOf?: JsonSchemaProp[]; [k: string]: unknown };
export type ProviderState = { state: "ready" | "disabled" | "needs_key" | "error"; message: string };
export type NodeTypeDef = {
  type: string;
  group: "input" | "source" | "process" | "ai" | "output";
  label: string;
  provider: string | null;
  inputs: PortDef[];
  outputs: PortDef[];
  config_schema: JsonSchema;
  provider_state?: ProviderState;
};

export async function fetchNodeCatalog(): Promise<NodeTypeDef[]> {
  const res = await customFetch<{ items: NodeTypeDef[] }>("/api/v1/admin/pipeline-node-types", { method: "GET" });
  return res.items;
}

export function useNodeCatalog() {
  return useQuery({ queryKey: ["pipeline-node-types"], queryFn: fetchNodeCatalog, staleTime: 30_000 });
}
```

Lưu ý: `customFetch` trả JSON đã parse (xem `src/lib/api/fetcher.ts`). Nếu chữ ký khác, sửa đúng theo file đó và ghi vào báo cáo.

- [ ] **Step 5: Chạy test, kỳ vọng PASS**

Run: `pnpm --dir frontend/app vitest run src/features/pipelines/api/catalog.test.tsx`
Expected: 1 passed.

- [ ] **Step 6: Commit**

```bash
git add frontend/app/package.json frontend/app/pnpm-lock.yaml frontend/app/src/features/pipelines/api
git commit -m "feat(web): add react flow dependency and node catalog client"
```

---

### Task 2: Mô hình graph thuần (kiểu cổng, kiểm tra, chuyển đổi API)

**Files:**
- Create: `frontend/app/src/features/pipelines/graph/model.ts`
- Test: `frontend/app/src/features/pipelines/graph/model.test.ts`

**Interfaces:**
- Consumes: `NodeTypeDef`, `PortDef`, `PortType` (Task 1)
- Produces:
  - `type NodeInstance = { id: string; type: string; config: Record<string, unknown>; position: { x: number; y: number } }`
  - `type WireEdge = { id: string; from: { node: string; port: string }; to: { node: string; port: string } }`
  - `type GraphIssue = { nodeId: string; port: string; message: string }`
  - `compatible(out: PortType, input: PortType): boolean`
  - `canConnect(catalog: Map<string, NodeTypeDef>, nodes: NodeInstance[], edges: WireEdge[], from: {node;port}, to: {node;port}): { ok: boolean; reason: string }`
  - `validateGraph(catalog, nodes, edges): GraphIssue[]`
  - `toApiGraph(nodes, edges): { nodes: ...; edges: ... }` (khớp JSON API, khóa `from`/`to`)
  - `fromApiGraph(raw: unknown): { nodes: NodeInstance[]; edges: WireEdge[] }`
  - `MAX_NODES = 30`, `MAX_MULTI = 8`

- [ ] **Step 1: Test trước**

```ts
// frontend/app/src/features/pipelines/graph/model.test.ts
import { describe, expect, it } from "vitest";
import type { NodeTypeDef } from "../api/catalog";
import { MAX_MULTI, MAX_NODES, canConnect, compatible, fromApiGraph, toApiGraph, validateGraph, type NodeInstance, type WireEdge } from "./model";

const def = (over: Partial<NodeTypeDef> & { type: string }): NodeTypeDef => ({
  group: "process", label: over.type, provider: null, inputs: [], outputs: [], config_schema: {}, ...over,
});
const catalog = new Map<string, NodeTypeDef>([
  ["src", def({ type: "src", group: "source", outputs: [{ name: "quotes", type: "quotes", required: false, multi: false }] })],
  ["tbl", def({ type: "tbl", inputs: [{ name: "in", type: "table", required: true, multi: false }], outputs: [{ name: "out", type: "table", required: false, multi: false }] })],
  ["ai", def({ type: "ai", group: "ai", inputs: [{ name: "data", type: "any", required: true, multi: true }], outputs: [{ name: "text", type: "text", required: false, multi: false }] })],
  ["out", def({ type: "out", group: "output", inputs: [{ name: "in", type: "table", required: true, multi: false }] })],
]);
const n = (id: string, type: string): NodeInstance => ({ id, type, config: {}, position: { x: 0, y: 0 } });

describe("compatible", () => {
  it("table accepts every tabular type, any accepts everything (ruling R7)", () => {
    expect(compatible("quotes", "table")).toBe(true);
    expect(compatible("text", "table")).toBe(false);
    expect(compatible("params", "any")).toBe(true);
    expect(compatible("quotes", "candles")).toBe(false);
  });
});

describe("canConnect", () => {
  it("rejects a wrong type and an unknown port", () => {
    const nodes = [n("s", "src"), n("o", "out")];
    expect(canConnect(catalog, nodes, [], { node: "s", port: "quotes" }, { node: "o", port: "in" }).ok).toBe(true);
    expect(canConnect(catalog, nodes, [], { node: "s", port: "nope" }, { node: "o", port: "in" }).ok).toBe(false);
  });
  it("rejects a second wire on a single port and any cycle", () => {
    const nodes = [n("s", "src"), n("t", "tbl"), n("o", "out")];
    const edges: WireEdge[] = [{ id: "e1", from: { node: "t", port: "out" }, to: { node: "o", port: "in" } }];
    expect(canConnect(catalog, nodes, edges, { node: "s", port: "quotes" }, { node: "o", port: "in" }).ok).toBe(false);
    expect(canConnect(catalog, [n("a", "tbl"), n("b", "tbl")], [{ id: "x", from: { node: "a", port: "out" }, to: { node: "b", port: "in" } }],
      { node: "b", port: "out" }, { node: "a", port: "in" }).ok).toBe(false);
  });
  it("allows up to MAX_MULTI wires on a multi port", () => {
    const nodes = [n("ai", "ai"), ...Array.from({ length: MAX_MULTI }, (_, i) => n(`s${i}`, "src"))];
    const edges: WireEdge[] = Array.from({ length: MAX_MULTI - 1 }, (_, i) => ({ id: `e${i}`, from: { node: `s${i}`, port: "quotes" }, to: { node: "ai", port: "data" } }));
    expect(canConnect(catalog, nodes, edges, { node: `s${MAX_MULTI - 1}`, port: "quotes" }, { node: "ai", port: "data" }).ok).toBe(true);
  });
});

describe("validateGraph", () => {
  it("reports missing required inputs, missing output node and too many nodes", () => {
    const issues = validateGraph(catalog, [n("o", "out")], []);
    expect(issues.map((i) => i.message)).toContain("thiếu đầu vào bắt buộc");
    expect(validateGraph(catalog, [n("t", "tbl")], []).map((i) => i.message)).toContain("cần ít nhất một node đầu ra");
    const many = Array.from({ length: MAX_NODES + 1 }, (_, i) => n(`x${i}`, "src"));
    expect(validateGraph(catalog, many, []).map((i) => i.message)).toContain(`tối đa ${MAX_NODES} node`);
  });
  it("is clean for a complete graph", () => {
    const nodes = [n("s", "src"), n("o", "out")];
    const edges: WireEdge[] = [{ id: "e", from: { node: "s", port: "quotes" }, to: { node: "o", port: "in" } }];
    expect(validateGraph(catalog, nodes, edges)).toEqual([]);
  });
});

describe("api conversion", () => {
  it("round-trips with the API keys from/to", () => {
    const nodes = [n("s", "src"), n("o", "out")];
    const edges: WireEdge[] = [{ id: "e", from: { node: "s", port: "quotes" }, to: { node: "o", port: "in" } }];
    const api = toApiGraph(nodes, edges);
    expect(api.edges[0]).toMatchObject({ from: { node: "s", port: "quotes" }, to: { node: "o", port: "in" } });
    expect(fromApiGraph(api)).toEqual({ nodes, edges });
  });
});
```

- [ ] **Step 2: Chạy test, kỳ vọng FAIL**

Run: `pnpm --dir frontend/app vitest run src/features/pipelines/graph/model.test.ts`
Expected: FAIL, `Cannot find module './model'`.

- [ ] **Step 3: Viết model.ts**

```ts
// frontend/app/src/features/pipelines/graph/model.ts
import type { NodeTypeDef, PortType } from "../api/catalog";

export const MAX_NODES = 30;
export const MAX_MULTI = 8;
const TABULAR: ReadonlySet<PortType> = new Set(["quotes", "candles", "fundamentals", "news", "table"]);

export type NodeInstance = { id: string; type: string; config: Record<string, unknown>; position: { x: number; y: number } };
export type PortRef = { node: string; port: string };
export type WireEdge = { id: string; from: PortRef; to: PortRef };
export type GraphIssue = { nodeId: string; port: string; message: string };

/** Mirrors backend/analysis/app/pipeline/spec.py compatible(). Keep the two in sync. */
export function compatible(out: PortType, input: PortType): boolean {
  if (input === "any") return true; // ruling R7: any input accepts every output type
  if (input === "table") return TABULAR.has(out);
  return out === input;
}

const findPort = (defs: { name: string }[], name: string) => defs.find((p) => p.name === name);

function reachable(edges: WireEdge[], from: string, target: string): boolean {
  const stack = [from];
  const seen = new Set<string>();
  while (stack.length) {
    const cur = stack.pop()!;
    if (cur === target) return true;
    if (seen.has(cur)) continue;
    seen.add(cur);
    for (const e of edges) if (e.from.node === cur) stack.push(e.to.node);
  }
  return false;
}

export function canConnect(
  catalog: Map<string, NodeTypeDef>, nodes: NodeInstance[], edges: WireEdge[], from: PortRef, to: PortRef,
): { ok: boolean; reason: string } {
  const byId = new Map(nodes.map((n) => [n.id, n]));
  const src = byId.get(from.node), dst = byId.get(to.node);
  if (!src || !dst) return { ok: false, reason: "node không tồn tại" };
  const out = findPort(catalog.get(src.type)?.outputs ?? [], from.port);
  const inp = findPort(catalog.get(dst.type)?.inputs ?? [], to.port);
  if (!out) return { ok: false, reason: "cổng ra không tồn tại" };
  if (!inp) return { ok: false, reason: "cổng vào không tồn tại" };
  if (!compatible(out.type, inp.type)) return { ok: false, reason: `không cắm được ${out.type} vào ${inp.type}` };
  const wires = edges.filter((e) => e.to.node === to.node && e.to.port === to.port).length;
  if (inp.multi ? wires >= MAX_MULTI : wires >= 1) {
    return { ok: false, reason: inp.multi ? `tối đa ${MAX_MULTI} dây vào cổng này` : "cổng chỉ nhận một dây" };
  }
  if (from.node === to.node || reachable(edges, to.node, from.node)) return { ok: false, reason: "dây này tạo vòng" };
  return { ok: true, reason: "" };
}

export function validateGraph(catalog: Map<string, NodeTypeDef>, nodes: NodeInstance[], edges: WireEdge[]): GraphIssue[] {
  const issues: GraphIssue[] = [];
  if (nodes.length > MAX_NODES) issues.push({ nodeId: "", port: "", message: `tối đa ${MAX_NODES} node` });
  let hasOutput = false;
  for (const n of nodes) {
    const def = catalog.get(n.type);
    if (!def) { issues.push({ nodeId: n.id, port: "", message: `loại node không tồn tại: ${n.type}` }); continue; }
    if (def.group === "output") hasOutput = true;
    for (const p of def.inputs) {
      const wired = edges.some((e) => e.to.node === n.id && e.to.port === p.name);
      if (p.required && !wired) issues.push({ nodeId: n.id, port: p.name, message: "thiếu đầu vào bắt buộc" });
    }
  }
  if (!hasOutput) issues.push({ nodeId: "", port: "", message: "cần ít nhất một node đầu ra" });
  return issues;
}

export function toApiGraph(nodes: NodeInstance[], edges: WireEdge[]) {
  return {
    nodes: nodes.map((n) => ({ id: n.id, type: n.type, config: n.config, position: n.position })),
    edges: edges.map((e) => ({ id: e.id, from: e.from, to: e.to })),
  };
}

type RawGraph = { nodes?: Array<{ id: string; type: string; config?: Record<string, unknown>; position?: { x: number; y: number } }>;
  edges?: Array<{ id: string; from: PortRef; to: PortRef }> };

export function fromApiGraph(raw: unknown): { nodes: NodeInstance[]; edges: WireEdge[] } {
  const g = (raw ?? {}) as RawGraph;
  return {
    nodes: (g.nodes ?? []).map((n) => ({ id: n.id, type: n.type, config: n.config ?? {}, position: n.position ?? { x: 0, y: 0 } })),
    edges: (g.edges ?? []).map((e) => ({ id: e.id, from: e.from, to: e.to })),
  };
}
```

- [ ] **Step 4: Chạy test, kỳ vọng PASS**

Run: `pnpm --dir frontend/app vitest run src/features/pipelines/graph/model.test.ts`
Expected: all passed.

- [ ] **Step 5: Commit**

```bash
git add frontend/app/src/features/pipelines/graph/model.ts frontend/app/src/features/pipelines/graph/model.test.ts
git commit -m "feat(web): pure pipeline graph model with port compatibility and checks"
```

---

### Task 3: Store đồ thị với hoàn tác

**Files:**
- Create: `frontend/app/src/features/pipelines/graph/store.ts`
- Test: `frontend/app/src/features/pipelines/graph/store.test.ts`

**Interfaces:**
- Consumes: `NodeInstance`, `WireEdge`, `canConnect` (Task 2)
- Produces: `usePipelineStore` (zustand) với state `{ nodes, edges, selectedId, dirty, past, future }` và actions `load(nodes, edges)`, `addNode(type, position, id)`, `moveNode(id, position)`, `updateConfig(id, config)`, `removeNode(id)`, `removeEdge(id)`, `connect(catalog, from, to, id)` trả `{ok, reason}`, `select(id|null)`, `undo()`, `redo()`, `markSaved()`.

- [ ] **Step 1: Test trước**

```ts
// frontend/app/src/features/pipelines/graph/store.test.ts
import { beforeEach, expect, it } from "vitest";
import type { NodeTypeDef } from "../api/catalog";
import { usePipelineStore } from "./store";

const catalog = new Map<string, NodeTypeDef>([
  ["src", { type: "src", group: "source", label: "S", provider: null, config_schema: {}, inputs: [],
    outputs: [{ name: "quotes", type: "quotes", required: false, multi: false }] }],
  ["out", { type: "out", group: "output", label: "O", provider: null, config_schema: {}, outputs: [],
    inputs: [{ name: "in", type: "table", required: true, multi: false }] }],
]);

beforeEach(() => usePipelineStore.getState().load([], []));

it("adds, moves and connects with undo and redo", () => {
  const s = usePipelineStore.getState();
  s.addNode("src", { x: 0, y: 0 }, "s");
  s.addNode("out", { x: 200, y: 0 }, "o");
  expect(usePipelineStore.getState().connect(catalog, { node: "s", port: "quotes" }, { node: "o", port: "in" }, "e1").ok).toBe(true);
  expect(usePipelineStore.getState().edges).toHaveLength(1);
  usePipelineStore.getState().undo();
  expect(usePipelineStore.getState().edges).toHaveLength(0);
  usePipelineStore.getState().redo();
  expect(usePipelineStore.getState().edges).toHaveLength(1);
});

it("refuses an invalid wire without changing state", () => {
  const s = usePipelineStore.getState();
  s.addNode("out", { x: 0, y: 0 }, "o");
  const before = usePipelineStore.getState().past.length;
  const r = usePipelineStore.getState().connect(catalog, { node: "o", port: "in" }, { node: "o", port: "in" }, "e");
  expect(r.ok).toBe(false);
  expect(usePipelineStore.getState().past.length).toBe(before);
});

it("removing a node drops its wires and marks dirty", () => {
  const s = usePipelineStore.getState();
  s.load([{ id: "s", type: "src", config: {}, position: { x: 0, y: 0 } }, { id: "o", type: "out", config: {}, position: { x: 1, y: 0 } }],
    [{ id: "e", from: { node: "s", port: "quotes" }, to: { node: "o", port: "in" } }]);
  usePipelineStore.getState().removeNode("s");
  expect(usePipelineStore.getState().edges).toEqual([]);
  expect(usePipelineStore.getState().dirty).toBe(true);
});
```

- [ ] **Step 2: Chạy test, kỳ vọng FAIL**

Run: `pnpm --dir frontend/app vitest run src/features/pipelines/graph/store.test.ts`
Expected: FAIL, `Cannot find module './store'`.

- [ ] **Step 3: Viết store.ts**

```ts
// frontend/app/src/features/pipelines/graph/store.ts
import { create } from "zustand";
import type { NodeTypeDef } from "../api/catalog";
import { canConnect, type NodeInstance, type PortRef, type WireEdge } from "./model";

type Snapshot = { nodes: NodeInstance[]; edges: WireEdge[] };
type State = Snapshot & {
  selectedId: string | null;
  dirty: boolean;
  past: Snapshot[];
  future: Snapshot[];
  load: (nodes: NodeInstance[], edges: WireEdge[]) => void;
  addNode: (type: string, position: { x: number; y: number }, id: string) => void;
  moveNode: (id: string, position: { x: number; y: number }) => void;
  updateConfig: (id: string, config: Record<string, unknown>) => void;
  removeNode: (id: string) => void;
  removeEdge: (id: string) => void;
  connect: (catalog: Map<string, NodeTypeDef>, from: PortRef, to: PortRef, id: string) => { ok: boolean; reason: string };
  select: (id: string | null) => void;
  undo: () => void;
  redo: () => void;
  markSaved: () => void;
};

const snap = (s: Snapshot): Snapshot => ({ nodes: s.nodes, edges: s.edges });

/** Every mutating action pushes the previous graph onto `past`, so undo/redo cover the whole edit. */
function mutate(set: (p: Partial<State>) => void, get: () => State, next: (s: State) => Snapshot) {
  const s = get();
  const n = next(s);
  set({ ...n, past: [...s.past, snap(s)].slice(-100), future: [], dirty: true });
}

export const usePipelineStore = create<State>()((set, get) => ({
  nodes: [], edges: [], selectedId: null, dirty: false, past: [], future: [],
  load: (nodes, edges) => set({ nodes, edges, past: [], future: [], dirty: false, selectedId: null }),
  addNode: (type, position, id) => mutate(set, get, (s) => ({
    nodes: [...s.nodes, { id, type, config: {}, position }], edges: s.edges,
  })),
  moveNode: (id, position) => mutate(set, get, (s) => ({
    nodes: s.nodes.map((n) => (n.id === id ? { ...n, position } : n)), edges: s.edges,
  })),
  updateConfig: (id, config) => mutate(set, get, (s) => ({
    nodes: s.nodes.map((n) => (n.id === id ? { ...n, config } : n)), edges: s.edges,
  })),
  removeNode: (id) => mutate(set, get, (s) => ({
    nodes: s.nodes.filter((n) => n.id !== id),
    edges: s.edges.filter((e) => e.from.node !== id && e.to.node !== id),
    selectedId: s.selectedId === id ? null : s.selectedId,
  })),
  removeEdge: (id) => mutate(set, get, (s) => ({ nodes: s.nodes, edges: s.edges.filter((e) => e.id !== id) })),
  connect: (catalog, from, to, id) => {
    const s = get();
    const verdict = canConnect(catalog, s.nodes, s.edges, from, to);
    if (!verdict.ok) return verdict;
    mutate(set, get, (cur) => ({ nodes: cur.nodes, edges: [...cur.edges, { id, from, to }] }));
    return verdict;
  },
  select: (id) => set({ selectedId: id }),
  undo: () => {
    const s = get();
    const prev = s.past[s.past.length - 1];
    if (!prev) return;
    set({ ...prev, past: s.past.slice(0, -1), future: [snap(s), ...s.future], dirty: true });
  },
  redo: () => {
    const s = get();
    const next = s.future[0];
    if (!next) return;
    set({ ...next, past: [...s.past, snap(s)], future: s.future.slice(1), dirty: true });
  },
  markSaved: () => set({ dirty: false }),
}));
```

- [ ] **Step 4: Chạy test, kỳ vọng PASS**

Run: `pnpm --dir frontend/app vitest run src/features/pipelines/graph/store.test.ts`
Expected: 3 passed.

- [ ] **Step 5: Commit**

```bash
git add frontend/app/src/features/pipelines/graph/store.ts frontend/app/src/features/pipelines/graph/store.test.ts
git commit -m "feat(web): pipeline graph store with undo and redo"
```

---

### Task 4: Canvas kéo thả, ổ cắm và thư viện node

**Files:**
- Create: `frontend/app/src/features/pipelines/canvas/PortShape.tsx`, `canvas/NodeCard.tsx`, `canvas/Palette.tsx`, `canvas/PipelineCanvas.tsx`
- Test: `frontend/app/src/features/pipelines/canvas/Palette.test.tsx`, `canvas/PortShape.test.tsx`

**Interfaces:**
- Consumes: `usePipelineStore` (Task 3), `NodeTypeDef` (Task 1), `canConnect` (Task 2)
- Produces:
  - `PortShape({ type, connected, state }: { type: PortType; connected: boolean; state?: "normal" | "missing" })`: hình theo kiểu — `symbols` tam giác, `quotes` tròn, `candles` vuông, `fundamentals` vuông bo góc, `news` thoi, `table` lục giác, `text` gạch ngang, `params` chấm nhỏ, `any` vòng đôi. Dùng SVG đơn sắc (`currentColor`).
  - `Palette({ catalog }: { catalog: NodeTypeDef[] })`: nhóm theo `group`, ô tìm kiếm, mỗi mục là `draggable` với `dataTransfer.setData("application/alpham-node", type)`.
  - `PipelineCanvas({ catalog, onNodeOpen }: { catalog: NodeTypeDef[]; onNodeOpen: (id: string) => void })`: bọc `ReactFlow`, nhận drop từ palette và gọi `addNode`, nối dây qua `connect`, hiện lý do khi nối sai bằng `sonner` toast.

- [ ] **Step 1: Test trước (kiểu ổ cắm và palette)**

```tsx
// frontend/app/src/features/pipelines/canvas/PortShape.test.tsx
import { render } from "@testing-library/react";
import { expect, it } from "vitest";
import { PortShape } from "./PortShape";

it("draws a different shape per port type and labels it for screen readers", () => {
  const { getByRole, rerender } = render(<PortShape type="quotes" connected={false} />);
  expect(getByRole("img", { name: "quotes" }).querySelector("circle")).not.toBeNull();
  rerender(<PortShape type="candles" connected={false} />);
  expect(getByRole("img", { name: "candles" }).querySelector("rect")).not.toBeNull();
});
```

```tsx
// frontend/app/src/features/pipelines/canvas/Palette.test.tsx
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it } from "vitest";
import type { NodeTypeDef } from "../api/catalog";
import { Palette } from "./Palette";

const cat: NodeTypeDef[] = [
  { type: "vnstock", group: "source", label: "vnstock", provider: "vnstock", inputs: [], outputs: [], config_schema: {} },
  { type: "filter", group: "process", label: "Lọc", provider: null, inputs: [], outputs: [], config_schema: {} },
];

it("groups nodes and filters by search text", async () => {
  render(<Palette catalog={cat} />);
  expect(screen.getByText("Nguồn dữ liệu")).toBeInTheDocument();
  await userEvent.type(screen.getByRole("searchbox", { name: "Tìm node" }), "loc");
  expect(screen.queryByText("vnstock")).not.toBeInTheDocument();
  expect(screen.getByText("Lọc")).toBeInTheDocument();
});
```

- [ ] **Step 2: Chạy test, kỳ vọng FAIL**

Run: `pnpm --dir frontend/app vitest run src/features/pipelines/canvas`
Expected: FAIL, các module chưa tồn tại.

- [ ] **Step 3: Viết PortShape.tsx**

```tsx
// frontend/app/src/features/pipelines/canvas/PortShape.tsx
import type { PortType } from "../api/catalog";

/** Shape carries the type; colour is never used (spec §9). Filled when wired, outlined when free. */
export function PortShape({ type, connected, state = "normal" }: { type: PortType; connected: boolean; state?: "normal" | "missing" }) {
  const fill = connected ? "currentColor" : "none";
  const common = { fill, stroke: "currentColor", strokeWidth: 1.5 };
  const shape = (() => {
    switch (type) {
      case "symbols": return <polygon points="8,2 14,13 2,13" {...common} />;
      case "quotes": return <circle cx="8" cy="8" r="5.5" {...common} />;
      case "candles": return <rect x="2.5" y="2.5" width="11" height="11" {...common} />;
      case "fundamentals": return <rect x="2.5" y="2.5" width="11" height="11" rx="3" {...common} />;
      case "news": return <polygon points="8,1.5 14.5,8 8,14.5 1.5,8" {...common} />;
      case "table": return <polygon points="4.5,2 11.5,2 15,8 11.5,14 4.5,14 1,8" {...common} />;
      case "text": return <line x1="1.5" y1="8" x2="14.5" y2="8" strokeWidth={3} stroke="currentColor" />;
      case "params": return <circle cx="8" cy="8" r="2" fill="currentColor" />;
      case "any": return <g><circle cx="8" cy="8" r="6" {...common} /><circle cx="8" cy="8" r="2.5" {...common} /></g>;
    }
  })();
  return (
    <svg role="img" aria-label={type} width="16" height="16" viewBox="0 0 16 16"
      className={state === "missing" ? "text-danger" : "text-text"} data-port-type={type}>
      {shape}
    </svg>
  );
}
```

Nếu `text-danger` không có trong theme, dùng token đang có trong `src/styles` và ghi rõ trong báo cáo.

- [ ] **Step 4: Viết Palette.tsx**

```tsx
// frontend/app/src/features/pipelines/canvas/Palette.tsx
import { useMemo, useState, type DragEvent } from "react";
import type { NodeTypeDef } from "../api/catalog";

const GROUP_LABEL: Record<NodeTypeDef["group"], string> = {
  input: "Đầu vào", source: "Nguồn dữ liệu", process: "Xử lý", ai: "Claude", output: "Đầu ra",
};
const ORDER = ["input", "source", "process", "ai", "output"] as const;

export function Palette({ catalog }: { catalog: NodeTypeDef[] }) {
  const [q, setQ] = useState("");
  const groups = useMemo(() => {
    const needle = q.trim().toLowerCase();
    const match = catalog.filter((d) => !needle || d.label.toLowerCase().includes(needle) || d.type.includes(needle));
    return ORDER.map((g) => ({ g, items: match.filter((d) => d.group === g) })).filter((x) => x.items.length > 0);
  }, [catalog, q]);

  const onDragStart = (e: DragEvent, type: string) => {
    e.dataTransfer.setData("application/alpham-node", type);
    e.dataTransfer.effectAllowed = "copy";
  };

  return (
    <aside aria-label="Thư viện node" className="flex w-56 flex-col gap-2 border-r border-border p-2 text-sm">
      <input type="search" aria-label="Tìm node" placeholder="Tìm node" value={q} onChange={(e) => setQ(e.target.value)}
        className="h-8 rounded-sm border border-border bg-surface px-2" />
      {groups.map(({ g, items }) => (
        <section key={g} className="flex flex-col gap-1">
          <h3 className="text-xs text-text-muted">{GROUP_LABEL[g]}</h3>
          {items.map((d) => (
            <div key={d.type} draggable onDragStart={(e) => onDragStart(e, d.type)}
              className="flex cursor-grab items-center justify-between rounded-sm border border-border px-2 py-1 active:cursor-grabbing">
              <span>{d.label}</span>
              {d.provider && (
                <span className="text-xs text-text-muted">
                  {d.provider_state?.state === "ready" ? "✓" : "◌ cần key"}
                </span>
              )}
            </div>
          ))}
        </section>
      ))}
    </aside>
  );
}
```

Trong `Palette.test.tsx`, tiêu đề nhóm là "Nguồn dữ liệu" và nhãn node là "Lọc"/"vnstock". Nếu tìm kiếm không khớp mục nào thì nhóm biến mất (đúng theo `filter`).

- [ ] **Step 5: Viết NodeCard.tsx và PipelineCanvas.tsx**

NodeCard là node tùy chỉnh của React Flow. Nó đọc `data` gồm `def: NodeTypeDef`, `runStatus?: "running" | "ok" | "error" | "skipped"`, `wiredInputs: Set<string>`, `wiredOutputs: Set<string>`. Mỗi cổng là `Handle` của React Flow với `id` bằng tên cổng và được bọc `PortShape`.

```tsx
// frontend/app/src/features/pipelines/canvas/NodeCard.tsx
import { Handle, Position, type NodeProps } from "@xyflow/react";
import type { NodeTypeDef, PortDef } from "../api/catalog";
import { PortShape } from "./PortShape";

export type NodeCardData = {
  def: NodeTypeDef;
  wiredInputs: Set<string>;
  wiredOutputs: Set<string>;
  runStatus?: "running" | "ok" | "error" | "skipped";
  onOpen: () => void;
};

const STATUS_TEXT: Record<NonNullable<NodeCardData["runStatus"]>, string> = {
  running: "đang chạy", ok: "✓", error: "⚠ lỗi", skipped: "bỏ qua",
};

function PortRow({ port, side, wired, dim }: { port: PortDef; side: "in" | "out"; wired: boolean; dim?: boolean }) {
  const pos = side === "in" ? Position.Left : Position.Right;
  return (
    <div className="relative flex items-center gap-1 py-0.5 text-xs" style={{ justifyContent: side === "in" ? "flex-start" : "flex-end" }}>
      <Handle type={side === "in" ? "target" : "source"} position={pos} id={port.name}
        className="!size-3 !border-0 !bg-transparent" />
      <PortShape type={port.type} connected={wired} state={port.required && !wired && side === "in" ? "missing" : "normal"} />
      <span className={dim ? "text-text-muted" : ""}>{port.name}</span>
    </div>
  );
}

export function NodeCard({ data, selected }: NodeProps & { data: NodeCardData }) {
  const { def, wiredInputs, wiredOutputs, runStatus } = data;
  const missingRequired = def.inputs.some((p) => p.required && !wiredInputs.has(p.name));
  return (
    <div onDoubleClick={data.onOpen}
      className={`min-w-44 rounded-sm border bg-surface p-2 ${selected ? "border-text" : "border-border"} ${missingRequired ? "border-dashed" : ""} ${runStatus === "error" ? "border-2" : ""}`}>
      <div className="flex items-center justify-between text-sm">
        <span>{def.label}</span>
        {runStatus && <span className="text-xs">{STATUS_TEXT[runStatus]}</span>}
      </div>
      <div className="flex justify-between gap-3">
        <div>{def.inputs.map((p) => <PortRow key={p.name} port={p} side="in" wired={wiredInputs.has(p.name)} />)}</div>
        <div>{def.outputs.map((p) => <PortRow key={p.name} port={p} side="out" wired={wiredOutputs.has(p.name)} />)}</div>
      </div>
    </div>
  );
}
```

PipelineCanvas: bọc `ReactFlow` với `nodeTypes={{ pipeline: NodeCard }}`, `nodes` lấy từ store (`id`, `type: "pipeline"`, `position`, `data`), `edges` lấy từ store (`id`, `source`, `target`, `sourceHandle: from.port`, `targetHandle: to.port`). `onConnect` gọi `connect(catalogMap, {node: c.source, port: c.sourceHandle}, {node: c.target, port: c.targetHandle}, crypto.randomUUID())`; nếu `!ok` thì `toast.error(reason)`. `onDragOver` gọi `preventDefault` khi `dataTransfer.types` có `application/alpham-node`. `onDrop` đọc type, tính vị trí bằng `screenToFlowPosition` của React Flow, gọi `addNode(type, pos, crypto.randomUUID())`. `onNodeDragStop` gọi `moveNode`. `onEdgesDelete` và `onNodesDelete` gọi `removeEdge` / `removeNode`. Bật `MiniMap` và `Controls`. Import CSS: `import "@xyflow/react/dist/style.css";` trong `PipelineCanvas.tsx`.

Mã đầy đủ của `PipelineCanvas.tsx` theo đúng khung trên. Dùng `useMemo` cho `catalogMap = new Map(catalog.map((d) => [d.type, d]))`. `wiredInputs` của mỗi node được tính từ `edges` bằng `useMemo`.

- [ ] **Step 6: Chạy test và typecheck**

Run: `pnpm --dir frontend/app vitest run src/features/pipelines/canvas && pnpm --dir frontend/app typecheck`
Expected: test pass; typecheck không lỗi.

- [ ] **Step 7: Commit**

```bash
git add frontend/app/src/features/pipelines/canvas
git commit -m "feat(web): pipeline canvas with drag-and-drop nodes, typed ports and palette"
```

---

### Task 5: Form cấu hình sinh từ schema và thuộc tính node

**Files:**
- Create: `frontend/app/src/features/pipelines/panel/SchemaForm.tsx`, `panel/PropertiesPanel.tsx`
- Test: `frontend/app/src/features/pipelines/panel/SchemaForm.test.tsx`

**Interfaces:**
- Consumes: `JsonSchema`, `JsonSchemaProp` (Task 1), `NodeInstance` (Task 2), `usePipelineStore` (Task 3)
- Produces:
  - `SchemaForm({ schema, value, onChange, disabled? })`: với mỗi thuộc tính trong `schema.properties`, render control theo kiểu: `enum` → select; `integer`/`number` → input số (có `minimum`, `maximum`); `boolean` → checkbox; `string` → input chữ; `array` có `items.type === "string"` → textarea (mỗi dòng một mục, chuyển thành mảng); `array` có `items` là object (ví dụ `indicators`, `conditions`, `columns`) → danh sách thẻ có nút thêm/xóa, mỗi thẻ là `SchemaForm` đệ quy trên `items`. Nhãn là `title` hoặc tên thuộc tính; `description` hiện thành chữ phụ.
  - `PropertiesPanel({ catalog }: { catalog: NodeTypeDef[] })`: đọc node đang chọn từ store; hiện nhãn, nút "Xóa node", `SchemaForm` cấu hình (gọi `updateConfig`), và khối preview từ `runPreview` (Task 7) nếu có.

- [ ] **Step 1: Test trước**

```tsx
// frontend/app/src/features/pipelines/panel/SchemaForm.test.tsx
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it, vi } from "vitest";
import type { JsonSchema } from "../api/catalog";
import { SchemaForm } from "./SchemaForm";

const schema: JsonSchema = {
  type: "object",
  properties: {
    days: { type: "integer", title: "Số ngày", minimum: 2, maximum: 1500, default: 120 },
    period: { type: "string", enum: ["quarter", "year"], title: "Kỳ" },
    desc: { type: "boolean", title: "Có mô tả" },
    feeds: { type: "array", items: { type: "string" }, title: "Feed" },
  },
};

it("renders a control per schema type and emits typed values", async () => {
  const onChange = vi.fn();
  render(<SchemaForm schema={schema} value={{}} onChange={onChange} />);
  await userEvent.type(screen.getByLabelText("Số ngày"), "30");
  expect(onChange).toHaveBeenLastCalledWith(expect.objectContaining({ days: 30 }));
  await userEvent.selectOptions(screen.getByLabelText("Kỳ"), "year");
  expect(onChange).toHaveBeenLastCalledWith(expect.objectContaining({ period: "year" }));
  await userEvent.click(screen.getByLabelText("Có mô tả"));
  expect(onChange).toHaveBeenLastCalledWith(expect.objectContaining({ desc: true }));
});

it("splits a list textarea into trimmed non-empty lines", async () => {
  const onChange = vi.fn();
  render(<SchemaForm schema={schema} value={{}} onChange={onChange} />);
  await userEvent.type(screen.getByLabelText("Feed"), "https://a.vn/rss{enter}  {enter}https://b.vn/rss");
  expect(onChange).toHaveBeenLastCalledWith(expect.objectContaining({ feeds: ["https://a.vn/rss", "https://b.vn/rss"] }));
});
```

- [ ] **Step 2: Chạy test, kỳ vọng FAIL**

Run: `pnpm --dir frontend/app vitest run src/features/pipelines/panel/SchemaForm.test.tsx`
Expected: FAIL, `Cannot find module './SchemaForm'`.

- [ ] **Step 3: Viết SchemaForm.tsx**

```tsx
// frontend/app/src/features/pipelines/panel/SchemaForm.tsx
import type { JsonSchema, JsonSchemaProp } from "../api/catalog";

type Props = { schema: JsonSchema; value: Record<string, unknown>; onChange: (next: Record<string, unknown>) => void; disabled?: boolean };
const field = "h-8 w-full rounded-sm border border-border bg-surface px-2 text-sm";

export function SchemaForm({ schema, value, onChange, disabled }: Props) {
  const props = schema.properties ?? {};
  const set = (key: string, v: unknown) => onChange({ ...value, [key]: v });
  return (
    <div className="flex flex-col gap-3">
      {Object.entries(props).map(([key, p]) => {
        const label = p.title ?? key;
        const current = value[key] ?? p.default;
        return (
          <label key={key} className="flex flex-col gap-1 text-sm">
            <span>{label}</span>
            {p.description && <span className="text-xs text-text-muted">{p.description}</span>}
            <Control prop={p} label={label} current={current} disabled={disabled} onSet={(v) => set(key, v)} />
          </label>
        );
      })}
    </div>
  );
}

function Control({ prop, label, current, disabled, onSet }: { prop: JsonSchemaProp; label: string; current: unknown; disabled?: boolean; onSet: (v: unknown) => void }) {
  if (prop.enum) {
    return (
      <select aria-label={label} className={field} disabled={disabled} value={String(current ?? "")} onChange={(e) => onSet(e.target.value)}>
        {prop.enum.map((o) => <option key={String(o)} value={String(o)}>{String(o)}</option>)}
      </select>
    );
  }
  if (prop.type === "integer" || prop.type === "number") {
    return (
      <input aria-label={label} type="number" className={field} disabled={disabled} min={prop.minimum} max={prop.maximum}
        value={current === undefined ? "" : String(current)}
        onChange={(e) => onSet(e.target.value === "" ? undefined : Number(e.target.value))} />
    );
  }
  if (prop.type === "boolean") {
    return <input aria-label={label} type="checkbox" disabled={disabled} checked={Boolean(current)} onChange={(e) => onSet(e.target.checked)} />;
  }
  if (prop.type === "array" && prop.items?.type === "string") {
    const lines = Array.isArray(current) ? (current as string[]).join("\n") : "";
    return (
      <textarea aria-label={label} className={`${field} h-20 py-1`} disabled={disabled} value={lines}
        onChange={(e) => onSet(e.target.value.split("\n").map((s) => s.trim()).filter(Boolean))} />
    );
  }
  if (prop.type === "array" && prop.items) {
    return <ObjectList itemSchema={prop.items} items={Array.isArray(current) ? (current as Record<string, unknown>[]) : []} disabled={disabled} onSet={onSet} label={label} />;
  }
  return (
    <input aria-label={label} className={field} disabled={disabled} value={String(current ?? "")}
      onChange={(e) => onSet(e.target.value)} />
  );
}

function ObjectList({ itemSchema, items, disabled, onSet, label }: { itemSchema: JsonSchemaProp; items: Record<string, unknown>[]; disabled?: boolean; onSet: (v: unknown) => void; label: string }) {
  const sub: JsonSchema = { type: "object", properties: (itemSchema as { properties?: Record<string, JsonSchemaProp> }).properties ?? {} };
  return (
    <div className="flex flex-col gap-2" aria-label={label}>
      {items.map((item, i) => (
        <div key={i} className="flex flex-col gap-2 rounded-sm border border-border p-2">
          <SchemaForm schema={sub} value={item} disabled={disabled}
            onChange={(next) => onSet(items.map((x, j) => (j === i ? next : x)))} />
          <button type="button" className="self-end text-xs text-text-muted" disabled={disabled}
            onClick={() => onSet(items.filter((_, j) => j !== i))}>Xóa mục</button>
        </div>
      ))}
      <button type="button" className="text-sm underline" disabled={disabled} onClick={() => onSet([...items, {}])}>Thêm mục</button>
    </div>
  );
}
```

Lưu ý `ObjectList` dùng `SchemaForm` đệ quy. Thứ tự `label` và giá trị đọc được bằng `getByLabelText`.

- [ ] **Step 4: Viết PropertiesPanel.tsx**

PropertiesPanel đọc `selectedId` và `nodes` từ `usePipelineStore`. Nếu không có node chọn thì hiện "Chọn một node để xem thuộc tính". Có node thì tìm `NodeTypeDef` trong `catalog` theo `type`, hiện `label`, `SchemaForm` với `schema = def.config_schema`, `value = node.config`, `onChange = (cfg) => updateConfig(node.id, cfg)`, và nút "Xóa node" gọi `removeNode(node.id)`. Nếu `def.provider` khác rỗng thì thêm nút "Cấu hình nguồn" gọi `onOpenProvider(def.provider)` (prop) để mở modal ở Task 8.

- [ ] **Step 5: Chạy test, kỳ vọng PASS**

Run: `pnpm --dir frontend/app vitest run src/features/pipelines/panel && pnpm --dir frontend/app typecheck`
Expected: 2 passed; typecheck sạch.

- [ ] **Step 6: Commit**

```bash
git add frontend/app/src/features/pipelines/panel
git commit -m "feat(web): schema-driven node config form and properties panel"
```

---

### Task 6: Trang danh sách pipeline

**Files:**
- Create: `frontend/app/src/features/pipelines/PipelinesListPage.tsx`
- Test: `frontend/app/src/features/pipelines/PipelinesListPage.test.tsx`

**Interfaces:**
- Consumes: `useAdminListPipelines`, `useAdminCreatePipeline`, `useAdminPatchPipeline`, `useAdminDeletePipeline` (hook sinh sẵn trong `src/lib/api/gen/admin/admin.ts`), `Button` (`src/components/ui/button.tsx`)
- Produces: `PipelinesListPage()`; hiển thị bảng: tên, slug, công tắc "Dùng trong chat", lần chạy cuối (`last_run_status`, `last_run_at`), nút mở trình chỉnh sửa (Link đến `/admin/pipelines/$id`), nút "Tạo pipeline" tạo từ mẫu `symbol_analysis` hoặc `market_overview` (body `{ template }`), nút xóa có xác nhận.

- [ ] **Step 1: Test trước**

```tsx
// frontend/app/src/features/pipelines/PipelinesListPage.test.tsx
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { expect, it } from "vitest";
import { server } from "@/test/handlers";
import { PipelinesListPage } from "./PipelinesListPage";

const p = (id: string, slug: string, title: string, chat = false) => ({
  id, slug, title, description: "", enabled_for_chat: chat, graph: { nodes: [], edges: [] }, version: 1,
  last_run_status: "ok", last_run_at: "2026-12-16T02:00:00Z", created_at: "2026-12-16T00:00:00Z", updated_at: "2026-12-16T00:00:00Z",
});

function renderPage() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(<QueryClientProvider client={qc}><PipelinesListPage /></QueryClientProvider>);
}

it("lists pipelines and toggles chat use", async () => {
  let patched: unknown;
  server.use(
    http.get("/api/v1/admin/pipelines", () => HttpResponse.json({ items: [p("1", "symbol_analysis", "Phân tích một mã")] })),
    http.patch("/api/v1/admin/pipelines/:id", async ({ request }) => { patched = await request.json(); return HttpResponse.json(p("1", "symbol_analysis", "Phân tích một mã", true)); }),
  );
  renderPage();
  const row = (await screen.findByText("Phân tích một mã")).closest("tr")!;
  expect(within(row).getByText("symbol_analysis")).toBeInTheDocument();
  await userEvent.click(within(row).getByRole("switch", { name: "Dùng trong chat: Phân tích một mã" }));
  await waitFor(() => expect(patched).toEqual({ enabled_for_chat: true }));
});
```

- [ ] **Step 2: Chạy test, kỳ vọng FAIL**

Run: `pnpm --dir frontend/app vitest run src/features/pipelines/PipelinesListPage.test.tsx`
Expected: FAIL, module chưa tồn tại.

- [ ] **Step 3: Viết trang**

Trang dùng mẫu `llm-keys-page.tsx`: `useAdminListPipelines({ query: { refetchInterval: 30_000 } })`, cột và `th`/`td` class giống trang đó. Công tắc dùng `Switch` của `radix-ui`, `aria-label` = `"Dùng trong chat: " + title`, `onCheckedChange` gọi `patch.mutate({ id, data: { enabled_for_chat: v } })`. Tạo mới dùng `useAdminCreatePipeline` với `{ data: { template: "symbol_analysis" } }` rồi điều hướng `router.navigate({ to: "/admin/pipelines/$id", params: { id } })` (nhớ `useNavigate` từ `@tanstack/react-router`). Xóa dùng `window.confirm` trước khi gọi `useAdminDeletePipeline`. Mỗi mutation có `onError` hiện `toast.error` bằng `ApiError.message`.

- [ ] **Step 4: Chạy test, kỳ vọng PASS**

Run: `pnpm --dir frontend/app vitest run src/features/pipelines/PipelinesListPage.test.tsx`
Expected: 1 passed.

- [ ] **Step 5: Commit**

```bash
git add frontend/app/src/features/pipelines/PipelinesListPage.tsx frontend/app/src/features/pipelines/PipelinesListPage.test.tsx
git commit -m "feat(web): admin pipelines list with chat toggle, template create and delete"
```

---

### Task 7: Trình chỉnh sửa, lưu, chạy qua SSE và xem kết quả

**Files:**
- Create: `frontend/app/src/features/pipelines/run/useRunPipeline.ts`, `run/RunDialog.tsx`, `PipelineEditorPage.tsx`
- Test: `frontend/app/src/features/pipelines/run/useRunPipeline.test.ts`, `PipelineEditorPage.test.tsx`

**Interfaces:**
- Consumes: `usePipelineStore` (Task 3), `fromApiGraph`, `toApiGraph`, `validateGraph` (Task 2), `useNodeCatalog` (Task 1), `PipelineCanvas`, `Palette`, `PropertiesPanel` (Task 4-5), `streamSSE` (`src/lib/sse.ts`), `useAdminGetPipeline`, `useAdminUpdatePipeline`, `customFetch`
- Produces:
  - `useRunPipeline(pipelineId)` → `{ start(params), cancel(), status: "idle"|"running"|"done"|"error"|"cancelled", nodeStatus: Record<string, "running"|"ok"|"error"|"skipped">, previews: Record<string, unknown>, outputs: Array<{ nodeId: string; block: unknown }>, runId: string | null, issues: GraphIssue[] }`
  - `PipelineEditorPage({ id })`: thanh trên (tên, `vN · đã lưu`/`chưa lưu`, công tắc chat, nút Chạy, Dừng, Lưu), palette trái, canvas giữa, panel phải, khối kết quả dưới cùng.

- [ ] **Step 1: Test SSE trước**

```ts
// frontend/app/src/features/pipelines/run/useRunPipeline.test.ts
import { describe, expect, it } from "vitest";
import { applyRunEvent, initialRun } from "./useRunPipeline";

describe("applyRunEvent", () => {
  it("tracks node states, previews and outputs from the stream", () => {
    let s = initialRun();
    s = applyRunEvent(s, { event: "run", data: { run_id: "r1" } });
    s = applyRunEvent(s, { event: "node_started", data: { node_id: "v" } });
    s = applyRunEvent(s, { event: "node_finished", data: { node_id: "v", status: "error", ms: 5, rows: 0, preview: null, error: "vnstock client chưa được cài" } });
    s = applyRunEvent(s, { event: "node_finished", data: { node_id: "n", status: "ok", ms: 3, rows: 2, preview: { kind: "news", rows: [{ title: "a" }] }, error: "" } });
    s = applyRunEvent(s, { event: "output", data: { node_id: "o", block: { type: "text", payload: { md: "x" } } } });
    s = applyRunEvent(s, { event: "done", data: { status: "partial" } });
    expect(s.runId).toBe("r1");
    expect(s.nodeStatus).toEqual({ v: "error", n: "ok" });
    expect(s.previews.n).toEqual({ kind: "news", rows: [{ title: "a" }] });
    expect(s.outputs).toEqual([{ nodeId: "o", block: { type: "text", payload: { md: "x" } } }]);
    expect(s.status).toBe("done");
  });
  it("records invalid graphs as an error with the reasons", () => {
    const s = applyRunEvent(initialRun(), { event: "invalid", data: { errors: [{ node_id: "o", port: "in", message: "thiếu đầu vào bắt buộc" }] } });
    expect(s.status).toBe("error");
    expect(s.issues).toEqual([{ nodeId: "o", port: "in", message: "thiếu đầu vào bắt buộc" }]);
  });
});
```

- [ ] **Step 2: Chạy test, kỳ vọng FAIL**

Run: `pnpm --dir frontend/app vitest run src/features/pipelines/run/useRunPipeline.test.ts`
Expected: FAIL, module chưa tồn tại.

- [ ] **Step 3: Viết useRunPipeline.ts**

```ts
// frontend/app/src/features/pipelines/run/useRunPipeline.ts
import { useCallback, useRef, useState } from "react";
import { streamSSE, type SSEEvent } from "@/lib/sse";
import type { GraphIssue } from "../graph/model";

export type RunState = {
  status: "idle" | "running" | "done" | "error" | "cancelled";
  runId: string | null;
  nodeStatus: Record<string, "running" | "ok" | "error" | "skipped">;
  previews: Record<string, unknown>;
  outputs: Array<{ nodeId: string; block: unknown }>;
  issues: GraphIssue[];
  error: string;
};

export const initialRun = (): RunState => ({ status: "idle", runId: null, nodeStatus: {}, previews: {}, outputs: [], issues: [], error: "" });

type Data = Record<string, unknown>;
const obj = (d: unknown): Data => (typeof d === "object" && d !== null ? (d as Data) : {});

/** Pure reducer for one SSE event. The page feeds every event through here. */
export function applyRunEvent(s: RunState, e: SSEEvent): RunState {
  const d = obj(e.data);
  switch (e.event) {
    case "run": return { ...s, status: "running", runId: String(d.run_id ?? "") };
    case "node_started": return { ...s, nodeStatus: { ...s.nodeStatus, [String(d.node_id)]: "running" } };
    case "node_finished": {
      const id = String(d.node_id);
      const previews = d.preview ? { ...s.previews, [id]: d.preview } : s.previews;
      return { ...s, previews, nodeStatus: { ...s.nodeStatus, [id]: d.status as RunState["nodeStatus"][string] } };
    }
    case "output": return { ...s, outputs: [...s.outputs, { nodeId: String(d.node_id), block: d.block }] };
    case "invalid": {
      const errs = (Array.isArray(d.errors) ? d.errors : []) as Array<{ node_id: string; port: string; message: string }>;
      return { ...s, status: "error", issues: errs.map((x) => ({ nodeId: x.node_id, port: x.port, message: x.message })) };
    }
    case "done": return { ...s, status: d.status === "cancelled" ? "cancelled" : "done" };
    case "error": return { ...s, status: "error", error: String(d.detail ?? "lỗi khi chạy") };
    default: return s;
  }
}

export function useRunPipeline(pipelineId: string) {
  const [state, setState] = useState<RunState>(initialRun);
  const abort = useRef<AbortController | null>(null);
  const runIdRef = useRef<string | null>(null);

  const start = useCallback(async (params: Record<string, unknown>) => {
    abort.current?.abort();
    const ctl = new AbortController();
    abort.current = ctl;
    setState({ ...initialRun(), status: "running" });
    try {
      await streamSSE(`/api/v1/admin/pipelines/${pipelineId}/run`, (ev) => {
        if (ev.event === "run") runIdRef.current = String((obj(ev.data)).run_id ?? "");
        setState((s) => applyRunEvent(s, ev));
      }, ctl.signal, { method: "POST", body: JSON.stringify({ params }) });
    } catch (err) {
      if (!ctl.signal.aborted) setState((s) => ({ ...s, status: "error", error: err instanceof Error ? err.message : "lỗi mạng" }));
    }
  }, [pipelineId]);

  const cancel = useCallback(async () => {
    const id = runIdRef.current;
    if (!id) return;
    await fetch(`/api/v1/admin/pipelines/runs/${id}/cancel`, { method: "POST", credentials: "include" });
  }, []);

  return { ...state, start, cancel };
}
```

Lưu ý: `streamSSE` nhận `init` có `method` và `body` (xem `src/lib/sse.ts`). Nếu `cancel` cần header `Origin` thì dùng `customFetch` thay cho `fetch`; ghi rõ trong báo cáo nếu đổi.

- [ ] **Step 4: Chạy test, kỳ vọng PASS**

Run: `pnpm --dir frontend/app vitest run src/features/pipelines/run/useRunPipeline.test.ts`
Expected: 2 passed.

- [ ] **Step 5: Viết PipelineEditorPage.tsx**

Trang làm các việc sau, theo thứ tự:
1. `useAdminGetPipeline(id)` để tải. Khi có dữ liệu, gọi `usePipelineStore.getState().load(...)` với `fromApiGraph(data.graph)`, lưu `version` vào state cục bộ.
2. Lưu: `useAdminUpdatePipeline` với `{ id, data: { version, slug, title, description, graph: toApiGraph(nodes, edges) } }`. Khi thành công gọi `markSaved()`, cập nhật `version` từ response. Khi lỗi 409 (`ApiError.problem.code === "version_conflict"`) hiện toast "Pipeline đã bị sửa ở nơi khác, hãy tải lại". Khi 422 hiện danh sách `errors` từ `ApiError.problem` (trường `errors`, mỗi phần tử có `node_id` và `message`), tô đỏ node có lỗi.
3. Chạy: nếu `validateGraph` trả lỗi thì khóa nút và hiện lý do đầu tiên. Nếu không, mở `RunDialog` (lấy giá trị cho các node `param` theo `config.name`, điền `config.default`), rồi gọi `useRunPipeline.start(params)`. Đang chạy thì nút đổi thành "Dừng" và gọi `cancel()`.
4. Trạng thái node trên canvas: truyền `runStatus` từ `nodeStatus` vào `NodeCard` qua `data`.
5. Khối kết quả dưới cùng: liệt kê `outputs` và render từng block: `type === "table"` thành bảng đơn giản (cột từ `payload.columns`, hàng từ `payload.rows`), `type === "chart"` thành danh sách điểm nếu chưa có thư viện biểu đồ (ghi chú trong báo cáo), `type === "text"` hiện `payload.md` dạng text thuần.
6. Trang dùng `<Palette catalog={catalog} />`, `<PipelineCanvas catalog={catalog} onNodeOpen={setProviderOpen} />`, `<PropertiesPanel catalog={catalog} onOpenProvider={setProviderOpen} />`.

- [ ] **Step 6: Test trang trước (RED)**

```tsx
// frontend/app/src/features/pipelines/PipelineEditorPage.test.tsx
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { expect, it } from "vitest";
import { server } from "@/test/handlers";
import { PipelineEditorPage } from "./PipelineEditorPage";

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
```

Run: `pnpm --dir frontend/app vitest run src/features/pipelines/PipelineEditorPage.test.tsx`
Expected: FAIL trước khi viết trang.

- [ ] **Step 7: Viết RunDialog.tsx**

`RunDialog({ open, params: ParamSpec[], onSubmit, onClose })` dùng `radix-ui` Dialog. `ParamSpec = { name: string; kind: "string"|"int"|"symbol"|"symbols"; default?: unknown; required: boolean; description?: string }` lấy từ các node `param` trong `nodes` (`config`). Dùng `SchemaForm` với schema dựng từ `ParamSpec` để nhập giá trị; nút "Chạy" gọi `onSubmit(values)`.

- [ ] **Step 8: Chạy test và typecheck**

Run: `pnpm --dir frontend/app vitest run src/features/pipelines && pnpm --dir frontend/app typecheck`
Expected: pass; typecheck sạch.

- [ ] **Step 9: Commit**

```bash
git add frontend/app/src/features/pipelines
git commit -m "feat(web): pipeline editor with save, SSE run, node status and results"
```

---

### Task 8: Modal cấu hình nguồn và trang Nguồn dữ liệu

**Files:**
- Create: `frontend/app/src/features/integrations/payload.ts`, `ProviderConfigModal.tsx`, `IntegrationsPage.tsx`
- Test: `frontend/app/src/features/integrations/payload.test.ts`, `ProviderConfigModal.test.tsx`

**Interfaces:**
- Consumes: `useAdminListIntegrations`, `useAdminSaveIntegration`, `useAdminPatchIntegration`, `useAdminTestIntegration` (sinh sẵn), `SchemaForm` (Task 5), `ApiError`
- Produces:
  - `buildSavePayload(fields, form: Record<string, unknown>, secretEdits: Record<string, "keep"|"clear"|string>, enabled?: boolean)` → `{ config, secrets, enabled }`: field không secret đưa vào `config` (giá trị đã trim, bỏ rỗng); secret `keep` → `""`, `clear` → `null`, chuỗi mới → chuỗi (trim, bỏ rỗng thành `""` tức giữ).
  - `ProviderConfigModal({ provider: Integration | null, onClose })`: form theo `fields`; mỗi secret hiện `last4` ("Đã lưu: ••••1234") và có nút "Đổi" / "Xóa"; nút "Kiểm tra kết nối" gọi `test` với payload nháp, hiện ✓ kèm `latency_ms` hoặc lỗi; nút "Lưu" gọi `save`; công tắc bật/tắt gọi `patch`.
  - `IntegrationsPage()`: danh sách nguồn, mỗi thẻ có trạng thái (`ready` "Sẵn sàng", `needs_key` "Cần khóa", `disabled` "Đang tắt", `error` "Lỗi"), kèm mô tả và nút "Cấu hình".

- [ ] **Step 1: Test payload trước**

```ts
// frontend/app/src/features/integrations/payload.test.ts
import { expect, it } from "vitest";
import type { JsonSchemaProp } from "../pipelines/api/catalog";
import { buildSavePayload, type SecretField } from "./payload";

const fields: SecretField[] = [
  { key: "api_key", label: "API key", type: "secret", required: true },
  { key: "account", label: "Tài khoản", type: "string", required: false },
  { key: "source", label: "Nguồn", type: "enum", required: false, options: ["KBS", "VCI"] } as unknown as SecretField,
];

it("keeps untouched secrets, clears on request, sets trimmed new values and drops blank plain fields", () => {
  const p = buildSavePayload(fields, { account: "  0001 ", source: "KBS" }, { api_key: "keep" }, true);
  expect(p).toEqual({ config: { account: "0001", source: "KBS" }, secrets: { api_key: "" }, enabled: true });
  expect(buildSavePayload(fields, {}, { api_key: "clear" }).secrets).toEqual({ api_key: null });
  expect(buildSavePayload(fields, {}, { api_key: "  NEWKEY  " }).secrets).toEqual({ api_key: "NEWKEY" });
  expect(buildSavePayload(fields, { account: "   " }, {}).config).toEqual({});
});
```

- [ ] **Step 2: Chạy test, kỳ vọng FAIL**

Run: `pnpm --dir frontend/app vitest run src/features/integrations/payload.test.ts`
Expected: FAIL, module chưa tồn tại.

- [ ] **Step 3: Viết payload.ts**

```ts
// frontend/app/src/features/integrations/payload.ts
export type SecretField = { key: string; label: string; type: string; required: boolean; options?: string[] };
export type SecretEdit = "keep" | "clear" | string;

/** Mirrors the API contract (spec §9a): "" keeps a stored secret, null deletes it, a string sets it. */
export function buildSavePayload(fields: SecretField[], form: Record<string, unknown>, secretEdits: Record<string, SecretEdit>, enabled?: boolean) {
  const config: Record<string, unknown> = {};
  const secrets: Record<string, string | null> = {};
  for (const f of fields) {
    if (f.type === "secret" || f.type === "secret_multiline") {
      const edit = secretEdits[f.key] ?? "keep";
      if (edit === "keep") secrets[f.key] = "";
      else if (edit === "clear") secrets[f.key] = null;
      else secrets[f.key] = edit.trim();
      continue;
    }
    const raw = form[f.key];
    if (typeof raw === "string") {
      const t = raw.trim();
      if (t !== "") config[f.key] = t;
    } else if (raw !== undefined && raw !== null) {
      config[f.key] = raw;
    }
  }
  return { config, secrets, enabled };
}
```

- [ ] **Step 4: Chạy test, kỳ vọng PASS**

Run: `pnpm --dir frontend/app vitest run src/features/integrations/payload.test.ts`
Expected: 1 passed.

- [ ] **Step 5: Test modal trước (RED)**

```tsx
// frontend/app/src/features/integrations/ProviderConfigModal.test.tsx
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
```

Run: `pnpm --dir frontend/app vitest run src/features/integrations/ProviderConfigModal.test.tsx`
Expected: FAIL trước khi viết modal.

- [ ] **Step 6: Viết ProviderConfigModal.tsx**

Modal dùng `radix-ui` Dialog. State cục bộ: `form` (giá trị cột không secret, khởi tạo từ `provider.config`), `secretEdits` (khởi tạo rỗng, nghĩa là giữ), `enabled` (từ `provider.enabled`), `testResult`. Với mỗi field:
- Secret: nếu có `provider.secrets[key]` và chưa đổi, hiện `Đã lưu: ••••{last4}` cùng nút "Đổi" (đặt edit thành chuỗi rỗng để hiện ô nhập) và "Xóa" (đặt `clear`). Nếu chưa có và đang chọn "Đổi", hiện ô `type="password"`.
- Không secret: dùng `SchemaForm` hoặc ô nhập thường theo `type`.
"Kiểm tra kết nối" gọi `useAdminTestIntegration` với `{ id, data: buildSavePayload(...) }` và hiện `✓ Kết nối được · {latency_ms} ms` hoặc `✗ {error}`. "Lưu" gọi `useAdminSaveIntegration` với `{ id, data: buildSavePayload(...) }`, đóng modal khi thành công, và `invalidateQueries` cho danh sách. Lỗi 400 hiện `problem.detail` (chỉ tên trường, không có giá trị).

- [ ] **Step 7: Viết IntegrationsPage.tsx**

Trang dùng `useAdminListIntegrations({ query: { refetchInterval: 30_000 } })`, hiện từng nguồn trong một thẻ: nhãn, danh mục, trạng thái (chữ + icon, không chỉ màu), `last_error` nếu có, và nút "Cấu hình" mở `ProviderConfigModal`. Có công tắc bật/tắt gọi `useAdminPatchIntegration`. Mục "Nguồn dữ liệu" trong menu admin trỏ về trang này.

- [ ] **Step 8: Chạy test và typecheck**

Run: `pnpm --dir frontend/app vitest run src/features/integrations && pnpm --dir frontend/app typecheck`
Expected: pass; typecheck sạch.

- [ ] **Step 9: Commit**

```bash
git add frontend/app/src/features/integrations
git commit -m "feat(web): provider config modal from schema and data sources page"
```

---

### Task 9: Route, menu, kiểm tra toàn bộ và commit cuối

**Files:**
- Modify: `frontend/app/src/router.tsx`, `frontend/app/src/features/shell/app-layout.tsx`
- Test: `frontend/app/src/router.test.tsx` (kiểm tra route đăng ký)

**Interfaces:**
- Consumes: các trang từ Task 6-8.
- Produces: route admin `/admin/pipelines` (danh sách), `/admin/pipelines/$id` (trình chỉnh sửa), `/admin/integrations` (Nguồn dữ liệu); mục menu "Pipeline" và "Nguồn dữ liệu" cho admin.

- [ ] **Step 1: Thêm route**

Trong `src/router.tsx`, thêm import và ba route theo mẫu `llmKeys`:

```tsx
import { PipelinesListPage } from "@/features/pipelines/PipelinesListPage";
import { PipelineEditorPage } from "@/features/pipelines/PipelineEditorPage";
import { IntegrationsPage } from "@/features/integrations/IntegrationsPage";

const pipelines = createRoute({ getParentRoute: () => shell, path: "/admin/pipelines",
  component: () => <RequireRole role="admin"><PipelinesListPage /></RequireRole> });
const pipelineEditor = createRoute({ getParentRoute: () => shell, path: "/admin/pipelines/$id",
  component: () => { const { id } = useParams({ from: "/admin/pipelines/$id" }); return <RequireRole role="admin"><PipelineEditorPage id={id} /></RequireRole>; } });
const integrations = createRoute({ getParentRoute: () => shell, path: "/admin/integrations",
  component: () => <RequireRole role="admin"><IntegrationsPage /></RequireRole> });
```

Thêm vào `shell.addChildren([...])`: `pipelines, pipelineEditor, integrations`. Import `useParams` từ `@tanstack/react-router`. Nếu route `/admin/pipelines/$id` cần khai báo `id` là `from` đúng, ghi vào báo cáo.

- [ ] **Step 2: Thêm menu**

Trong `src/features/shell/app-layout.tsx`, sau dòng "Khóa AI" thêm hai link admin:

```tsx
{isAdmin && <Link to="/admin/pipelines" className={nav}>Pipeline</Link>}
{isAdmin && <Link to="/admin/integrations" className={nav}>Nguồn dữ liệu</Link>}
```

- [ ] **Step 3: Test route**

```tsx
// frontend/app/src/router.test.tsx
import { expect, it } from "vitest";
import { router } from "./router";

it("registers the pipeline and data-source admin routes", () => {
  const paths = router.flatRoutes.map((r) => r.fullPath);
  expect(paths).toEqual(expect.arrayContaining(["/admin/pipelines", "/admin/pipelines/$id", "/admin/integrations"]));
});
```

Run: `pnpm --dir frontend/app vitest run src/router.test.tsx`
Expected: 1 passed.

- [ ] **Step 4: Kiểm tra toàn bộ**

Run:
```bash
cd /Users/quindart/alphaM/frontend/app && pnpm test && pnpm typecheck && pnpm lint && pnpm build
cd /Users/quindart/alphaM && make gen-check
```
Expected: mọi lệnh xanh. Nếu `gen-check` báo khác biệt file sinh, chạy `make -C frontend/app gen`, commit file sinh cùng commit này và ghi rõ trong báo cáo.

- [ ] **Step 5: Kiểm tra chạy thật (dev stack)**

Chỉ khi Docker và stack đang chạy: mở `http://localhost/app/admin/pipelines`, tạo pipeline từ mẫu `symbol_analysis`, mở trình chỉnh sửa, kéo một node từ palette và nối dây, bấm Chạy. Ghi lại kết quả thực tế từng node (dự kiến node vnstock lỗi, do chưa có client thật). Mở `/app/admin/integrations` và thử lưu một khóa giả để xem trạng thái đổi sang `needs_key` hoặc `error` đúng. Không tự suy diễn kết quả; nếu không chạy được thì ghi rõ.

- [ ] **Step 6: Commit**

```bash
git add frontend/app/src/router.tsx frontend/app/src/router.test.tsx frontend/app/src/features/shell/app-layout.tsx
git commit -m "feat(web): admin routes and menu for pipelines and data sources"
```

---

## Self-review

**1. Spec coverage (§9, §9a, §14):**
- Canvas kéo thả, nối dây, kiểu cổng, hình ổ cắm: Task 4.
- Thư viện node, tìm kiếm, nhóm: Task 4 (Palette).
- Thuộc tính node và form sinh từ schema: Task 5.
- Lưu/tải graph, version 409, 422 tô lỗi node: Task 7.
- Nút Chạy/Dừng, xem kết quả, trạng thái node, lịch sử chạy: Task 7 (lịch sử chạy chưa có màn hình riêng, nằm ngoài P2 theo spec §9 và được nêu trong báo cáo cuối nếu cần).
- Modal cấu hình nguồn sinh từ schema, last4, keep/clear, kiểm tra kết nối bản nháp, bật/tắt: Task 8.
- Tab Nguồn dữ liệu: Task 8, route Task 9.
- Mục gây tranh cãi: spec §9 nêu "bấm node nguồn mở modal" — Task 4 cung cấp `onNodeOpen`, Task 7 nối vào modal.
- Hoàn tác/làm lại: Task 3 (store).
- Chọn nhiều, copy/paste, tự căn bố cục, minimap: Task 4 bật minimap/controls; chọn nhiều và copy/paste để sau (ngoài phạm vi tối thiểu của P2, ghi trong báo cáo).

**2. Placeholder scan:** các chỗ viết "theo đúng khung trên" (Task 4 `PipelineCanvas`, Task 6, Task 7 bước 5, Task 7 bước 7, Task 8 bước 6-7) dựa trên mẫu đã nêu; người thực hiện phải viết đủ code theo mô tả. Không có TBD.

**3. Type consistency:** `NodeInstance`, `WireEdge`, `PortRef` (Task 2) dùng nguyên vẹn ở Task 3-7. `NodeTypeDef`, `JsonSchema`, `JsonSchemaProp` (Task 1) dùng ở Task 2, 4, 5, 7, 8. `buildSavePayload` (Task 8) khớp hợp đồng API P1 (`secrets` "" giữ, null xóa). `applyRunEvent` (Task 7) khớp sự kiện SSE của P1 (`run`, `node_started`, `node_finished`, `output`, `invalid`, `done`).

## Execution Handoff

Plan complete and saved to `docs/superpowers/plans/2026-12-16-alpham-pipeline-p2.md`. Two execution options:

**1. Subagent-Driven (recommended)** — I dispatch a fresh subagent per task, review between tasks, fast iteration

**2. Inline Execution** — Execute tasks in this session using executing-plans, batch execution with checkpoints for review

**Which approach?**
