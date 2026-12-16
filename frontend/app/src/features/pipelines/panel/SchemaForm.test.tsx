import { useState } from "react";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it, vi } from "vitest";
import type { JsonSchema } from "../api/catalog";
import { SchemaForm } from "./SchemaForm";

function Harness({ onChange }: { onChange: (v: Record<string, unknown>) => void }) {
  const [value, setValue] = useState<Record<string, unknown>>({});
  return <SchemaForm schema={schema} value={value} onChange={(v) => { setValue(v); onChange(v); }} />;
}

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
  render(<Harness onChange={onChange} />);
  await userEvent.clear(screen.getByLabelText("Số ngày"));
  await userEvent.type(screen.getByLabelText("Số ngày"), "30");
  expect(onChange).toHaveBeenLastCalledWith(expect.objectContaining({ days: 30 }));
  await userEvent.selectOptions(screen.getByLabelText("Kỳ"), "year");
  expect(onChange).toHaveBeenLastCalledWith(expect.objectContaining({ period: "year" }));
  await userEvent.click(screen.getByLabelText("Có mô tả"));
  expect(onChange).toHaveBeenLastCalledWith(expect.objectContaining({ desc: true }));
});

it("splits a list textarea into trimmed non-empty lines", async () => {
  const onChange = vi.fn();
  render(<Harness onChange={onChange} />);
  await userEvent.type(screen.getByLabelText("Feed"), "https://a.vn/rss{enter}  {enter}https://b.vn/rss");
  expect(onChange).toHaveBeenLastCalledWith(expect.objectContaining({ feeds: ["https://a.vn/rss", "https://b.vn/rss"] }));
});

it("shows the current value when the value changes from outside", async () => {
  function Switch() {
    const [id, setId] = useState<"a" | "b">("a");
    const [vals, setVals] = useState<Record<string, Record<string, unknown>>>({ a: { feeds: ["x"] }, b: { feeds: ["y", "z"] } });
    return (
      <div>
        <button onClick={() => setId("b")}>go b</button>
        <SchemaForm key={id} schema={schema} value={vals[id]} onChange={(v) => setVals({ ...vals, [id]: v })} />
        <output data-testid="a">{JSON.stringify(vals.a.feeds)}</output>
      </div>
    );
  }
  render(<Switch />);
  const box = () => screen.getByLabelText("Feed") as HTMLTextAreaElement;
  expect(box().value).toBe("x");
  await userEvent.click(screen.getByText("go b"));
  expect(box().value).toBe("y\nz");
  await userEvent.type(box(), "{Enter}w");
  expect(screen.getByTestId("a").textContent).toBe('["x"]');
});

it("re-syncs unkeyed text when the value is replaced externally, keeping a typed trailing newline", async () => {
  function Ext() {
    const [v, setV] = useState<Record<string, unknown>>({ feeds: ["x"] });
    return (
      <div>
        <button onClick={() => setV({ feeds: ["undo1", "undo2"] })}>undo</button>
        <SchemaForm schema={schema} value={v} onChange={setV} />
      </div>
    );
  }
  render(<Ext />);
  const box = () => screen.getByLabelText("Feed") as HTMLTextAreaElement;
  await userEvent.type(box(), "{Enter}");
  expect(box().value).toBe("x\n");
  await userEvent.click(screen.getByText("undo"));
  expect(box().value).toBe("undo1\nundo2");
});

it("keeps remaining object-list fields aligned after removing an item", async () => {
  const listSchema: JsonSchema = {
    type: "object",
    properties: { rows: { type: "array", title: "Rows", items: { type: "object", properties: { name: { type: "string", title: "Tên" } } } as never } },
  };
  function List() {
    const [v, setV] = useState<Record<string, unknown>>({ rows: [{ name: "first" }, { name: "second" }] });
    return <SchemaForm schema={listSchema} value={v} onChange={setV} />;
  }
  render(<List />);
  expect(screen.getAllByLabelText("Tên").map((e) => (e as HTMLInputElement).value)).toEqual(["first", "second"]);
  await userEvent.click(screen.getAllByText("Xóa mục")[0]);
  expect(screen.getAllByLabelText("Tên").map((e) => (e as HTMLInputElement).value)).toEqual(["second"]);
});
