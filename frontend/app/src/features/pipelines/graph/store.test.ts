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
