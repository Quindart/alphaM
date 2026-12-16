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

import { issuesByNode } from "./model";
describe("issuesByNode", () => {
  it("maps 422 errors to one message per node id", () => {
    expect(issuesByNode([{ node_id: "a", port: "in", message: "m1" }, { node_id: "b", message: "m2" }, { node_id: "a", port: "x", message: "m3" }]))
      .toEqual({ a: "m1; m3", b: "m2" });
  });
});
