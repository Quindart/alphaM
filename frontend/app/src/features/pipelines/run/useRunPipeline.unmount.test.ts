import { act, renderHook } from "@testing-library/react";
import { expect, it, vi } from "vitest";

const calls: AbortSignal[] = [];
vi.mock("@/lib/sse", () => ({
  streamSSE: (_url: string, _on: unknown, signal: AbortSignal) => { calls.push(signal); return new Promise<void>(() => {}); },
}));

import { useRunPipeline } from "./useRunPipeline";

it("aborts the in-flight stream when the component unmounts", () => {
  const { result, unmount } = renderHook(() => useRunPipeline("p1"));
  act(() => { void result.current.start({}); });
  expect(calls).toHaveLength(1);
  expect(calls[0].aborted).toBe(false);
  unmount();
  expect(calls[0].aborted).toBe(true);
});
