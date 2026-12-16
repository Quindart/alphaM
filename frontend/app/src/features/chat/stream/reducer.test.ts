import { describe, expect, it } from "vitest";
import type { Part } from "../types";
import { applyEvent, partsFromApi } from "./reducer";

const run = (events: [string, unknown][]) => events.reduce<Part[]>((p, [e, d]) => applyEvent(p, e, d), []);

describe("applyEvent", () => {
  it("merges tokens, groups tool steps, inserts blocks in stream order", () => {
    const parts = run([
      ["token", { text: "Xin " }],
      ["token", { text: "chào" }],
      ["tool_step", { id: "t1", name: "calculator", label: "Đang tính toán", status: "running" }],
      ["tool_step", { id: "t2", name: "show_chart", label: "Đang vẽ biểu đồ", status: "running" }],
      ["tool_step", { id: "t1", name: "calculator", label: "Đang tính toán", status: "done", ms: 12 }],
      ["block", { id: "b1", type: "chart", v: 1, payload: { kind: "bar" } }],
      ["token", { text: "Kết luận" }],
    ]);
    expect(parts).toEqual([
      { kind: "text", md: "Xin chào" },
      { kind: "tools", steps: [
        { id: "t1", name: "calculator", label: "Đang tính toán", status: "done", ms: 12 },
        { id: "t2", name: "show_chart", label: "Đang vẽ biểu đồ", status: "running" },
      ] },
      { kind: "block", id: "b1", type: "chart", v: 1, payload: { kind: "bar" } },
      { kind: "text", md: "Kết luận" },
    ]);
  });

  it("ignores malformed and unknown events", () => {
    expect(run([["token", {}], ["tool_step", null], ["block", { id: "x" }], ["ping", {}]])).toEqual([]);
  });

  it("starts a new tools part after text", () => {
    const parts = run([
      ["tool_step", { id: "a", name: "n", label: "l", status: "done" }],
      ["token", { text: "x" }],
      ["tool_step", { id: "b", name: "n", label: "l", status: "done" }],
    ]);
    expect(parts.map((p) => p.kind)).toEqual(["tools", "text", "tools"]);
  });
});

it("partsFromApi keeps known shapes only", () => {
  expect(partsFromApi([{ kind: "text", md: "a" }, { kind: "weird" }, { kind: "block", id: "n", type: "notice", v: 1, payload: {} }]))
    .toEqual([{ kind: "text", md: "a" }, { kind: "block", id: "n", type: "notice", v: 1, payload: {} }]);
});
