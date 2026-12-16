import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { BlockView } from "./registry";
import { ToolsPart } from "./tools";

const chart = { kind: "bar", title: "Doanh thu", x: { label: "Quý" }, y: { unit: "tỷ" },
  series: [{ name: "value", points: [{ x: "Q1", y: 1320 }, { x: "Q2", y: 6.35 }] }], source: "AlphaM · tính toán", asof: "2026-12-16T02:30:00Z" };

describe("BlockView", () => {
  it("falls back for an unknown type or bad payload", () => {
    vi.spyOn(console, "warn").mockImplementation(() => {});
    const { rerender } = render(<BlockView type="hologram" payload={{}} />);
    expect(screen.getByText("Không hiển thị được khối này.")).toBeInTheDocument();
    rerender(<BlockView type="chart" payload={{ kind: "radar" }} />);
    expect(screen.getByText("Không hiển thị được khối này.")).toBeInTheDocument();
  });

  it("renders a chart with an accessible summary, source footer and table view", async () => {
    render(<BlockView type="chart" payload={chart} />);
    expect(screen.getByRole("img", { name: /Doanh thu: biểu đồ bar, 1 chuỗi, 2 điểm/ })).toBeInTheDocument();
    expect(screen.getByText(/Nguồn: AlphaM · tính toán/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Tùy chọn khối" }));
    await userEvent.click(await screen.findByText("Xem dạng bảng"));
    expect(screen.getByRole("cell", { name: "Q1" })).toBeInTheDocument();
    expect(screen.getByRole("cell", { name: "1.320" })).toBeInTheDocument();
  });

  it("sorts table columns client-side and links symbols", async () => {
    const onSymbol = vi.fn();
    render(<BlockView type="table" onSymbol={onSymbol} payload={{ title: "So sánh", columns: [
      { key: "s", label: "Mã", type: "symbol" }, { key: "v", label: "Giá", type: "price" }],
      rows: [{ s: "HPG", v: 27.5 }, { s: "HSG", v: 19.1 }] }} />);
    await userEvent.click(screen.getByRole("button", { name: "Giá" }));
    const cells = screen.getAllByRole("cell").map((c) => c.textContent);
    expect(cells).toEqual(["HSG", "19,1", "HPG", "27,5"]);
    await userEvent.click(screen.getByRole("button", { name: "HPG" }));
    expect(onSymbol).toHaveBeenCalledWith("HPG");
  });

  it("renders notice, symbol card colours and plan", () => {
    render(<>
      <BlockView type="notice" payload={{ level: "limit", text: "Hết khóa" }} />
      <BlockView type="symbol_card" payload={{ symbol: "HPG", price: 28.85, ref: 27, ceil: 28.85, floor: 25.15, change: 1.85, pct: 6.85 }} />
      <BlockView type="plan" payload={{ symbol: "HPG", entry_lo: 27, entry_hi: 27.5, stop: 25.9, tp1: 30 }} />
    </>);
    expect(screen.getByRole("status")).toHaveTextContent("Hết khóa");
    expect(screen.getAllByText("28,85")[0]).toHaveClass("text-ceiling");
    expect(screen.getByText("Kế hoạch · HPG")).toBeInTheDocument();
    expect(screen.getByText("27 – 27,5")).toBeInTheDocument();
  });

  it("renders user attachments as thumbnails or file cards", () => {
    render(<>
      <BlockView type="attachment" payload={{ file_id: "f1", name: "a.png", mime: "image/png", size: 10 }} />
      <BlockView type="attachment" payload={{ file_id: "f2", name: "bctc.pdf", mime: "application/pdf", size: 2048 }} />
    </>);
    expect(screen.getByRole("img", { name: "a.png" })).toHaveAttribute("src", "/api/v1/chat/attachments/f1");
    expect(screen.getByRole("link", { name: /bctc.pdf/ })).toHaveTextContent("2 KB");
  });
});

it("ToolsPart summarises finished steps and expands", async () => {
  render(<ToolsPart steps={[{ id: "a", name: "calculator", label: "Đang tính toán", status: "done", ms: 1200 },
    { id: "b", name: "show_chart", label: "Đang vẽ biểu đồ", status: "done", ms: 900 }]} />);
  const btn = screen.getByRole("button", { name: "Đã dùng 2 công cụ · 2,1s" });
  await userEvent.click(btn);
  expect(screen.getByText("Đang vẽ biểu đồ")).toBeInTheDocument();
});
