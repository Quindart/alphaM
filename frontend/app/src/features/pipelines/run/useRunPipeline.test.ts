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

describe("applyRunEvent per-node run info", () => {
  it("keeps ms and error per node", () => {
    let s = initialRun();
    s = applyRunEvent(s, { event: "node_started", data: { node_id: "v" } });
    expect(s.nodeRun.v).toEqual({ status: "running" });
    s = applyRunEvent(s, { event: "node_finished", data: { node_id: "v", status: "error", ms: 5, error: "boom" } });
    s = applyRunEvent(s, { event: "node_finished", data: { node_id: "n", status: "ok", ms: 3, error: "" } });
    expect(s.nodeRun.v).toEqual({ status: "error", ms: 5, error: "boom" });
    expect(s.nodeRun.n).toEqual({ status: "ok", ms: 3 });
  });
});
