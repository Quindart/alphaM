import { expect, it } from "vitest";
import type { NodeTypeDef } from "../api/catalog";
import { portHighlight } from "./connectHighlight";

const def = (type: string, inputs: NodeTypeDef["inputs"], outputs: NodeTypeDef["outputs"]) => ({ type, label: type, inputs, outputs }) as unknown as NodeTypeDef;
const catalog = new Map([
  ["src", def("src", [], [{ name: "q", type: "quotes", required: false, multi: false }])],
  ["out", def("out", [{ name: "in", type: "quotes", required: true, multi: false }, { name: "txt", type: "text", required: false, multi: false }], [])],
]);
const nodes = [
  { id: "s", type: "src", config: {}, position: { x: 0, y: 0 } },
  { id: "o", type: "out", config: {}, position: { x: 1, y: 0 } },
];

it("returns undefined when nothing is being dragged", () => {
  expect(portHighlight(null, catalog, nodes, [], { node: "o", port: "in", side: "in" })).toBeUndefined();
});

it("lights compatible inputs and dims incompatible ones and same-side ports", () => {
  const c = { nodeId: "s", handleId: "q", handleType: "source" as const };
  expect(portHighlight(c, catalog, nodes, [], { node: "o", port: "in", side: "in" })).toBe("ok");
  expect(portHighlight(c, catalog, nodes, [], { node: "o", port: "txt", side: "in" })).toBe("dim");
  expect(portHighlight(c, catalog, nodes, [], { node: "s", port: "q", side: "out" })).toBe("dim");
});

it("works when dragging from an input back to outputs, and dims occupied inputs", () => {
  const c = { nodeId: "o", handleId: "in", handleType: "target" as const };
  expect(portHighlight(c, catalog, nodes, [], { node: "s", port: "q", side: "out" })).toBe("ok");
  const wired = [{ id: "e", from: { node: "s", port: "q" }, to: { node: "o", port: "in" } }];
  const c2 = { nodeId: "s", handleId: "q", handleType: "source" as const };
  expect(portHighlight(c2, catalog, nodes, wired, { node: "o", port: "in", side: "in" })).toBe("dim");
});
