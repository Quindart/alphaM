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
