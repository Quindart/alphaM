import { render, screen } from "@testing-library/react";
import { ReactFlowProvider } from "@xyflow/react";
import { expect, it } from "vitest";
import type { NodeTypeDef } from "../api/catalog";
import { NodeCard, MISSING_INPUT_TEXT, type NodeCardData } from "./NodeCard";

const def = { type: "out", label: "Out", inputs: [{ name: "in", type: "quotes", required: true, multi: false }], outputs: [] } as unknown as NodeTypeDef;
const show = (data: Partial<NodeCardData>) => render(
  <ReactFlowProvider>
    <NodeCard {...({ id: "n", data: { def, wiredInputs: new Set(), wiredOutputs: new Set(), onOpen: () => {}, ...data }, selected: false } as unknown as Parameters<typeof NodeCard>[0])} />
  </ReactFlowProvider>,
);

it("labels a required unwired input in text", () => {
  show({});
  expect(screen.getByText(MISSING_INPUT_TEXT)).toBeTruthy();
});

it("drops the label once the input is wired", () => {
  show({ wiredInputs: new Set(["in"]) });
  expect(screen.queryByText(MISSING_INPUT_TEXT)).toBeNull();
});

it("marks highlighted and dimmed ports", () => {
  const { container } = show({ portHighlight: { "in:in": "dim" } });
  expect(container.querySelector('[data-highlight="dim"]')).not.toBeNull();
});

it("shows warning and the start of the error for a failed node", () => {
  const long = "x".repeat(100);
  const { container } = show({ runStatus: "error", runError: long });
  expect(screen.getByText(/⚠/)).toBeTruthy();
  expect(screen.getByText("x".repeat(60))).toBeTruthy();
  expect(container.querySelector(".border-2")).not.toBeNull();
});

it("shows check and time for a finished node, pulse while running", () => {
  const a = show({ runStatus: "ok", runMs: 12 });
  expect(screen.getByText("✓ 12 ms")).toBeTruthy();
  a.unmount();
  const b = show({ runStatus: "running" });
  expect(b.container.querySelector(".animate-pulse")).not.toBeNull();
});

it("shows a 422 issue on the node", () => {
  const { container } = show({ issue: "thiếu đầu vào" });
  expect(screen.getByRole("alert").textContent).toContain("thiếu đầu vào");
  expect(container.querySelector(".border-2")).not.toBeNull();
});
