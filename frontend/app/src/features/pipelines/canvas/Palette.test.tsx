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
