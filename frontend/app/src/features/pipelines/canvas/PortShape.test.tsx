import { render } from "@testing-library/react";
import { expect, it } from "vitest";
import { PortShape } from "./PortShape";

it("draws a different shape per port type and labels it for screen readers", () => {
  const { getByRole, rerender } = render(<PortShape type="quotes" connected={false} />);
  expect(getByRole("img", { name: "quotes" }).querySelector("circle")).not.toBeNull();
  rerender(<PortShape type="candles" connected={false} />);
  expect(getByRole("img", { name: "candles" }).querySelector("rect")).not.toBeNull();
});
