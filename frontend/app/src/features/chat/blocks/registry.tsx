import type { ComponentType } from "react";
import type { z } from "zod";
import { ChartBlock } from "./chart";
import { ActionBlock, AttachmentBlock, CitationBlock, NoticeBlock } from "./misc";
import { PlanBlock } from "./plan";
import { PriceChartBlock } from "./price-chart";
import * as S from "./schemas";
import { SymbolCardBlock } from "./symbol-card";
import { TableBlock } from "./table";

export type BlockHandlers = { onSymbol?: (symbol: string) => void; onUndo?: (actionId: string) => void };

type Entry = { schema: z.ZodType; Component: ComponentType<{ p: never } & BlockHandlers> };
const entry = <T,>(schema: z.ZodType<T>, Component: ComponentType<{ p: T } & BlockHandlers>): Entry =>
  ({ schema, Component: Component as Entry["Component"] });

/** Block type → zod schema + renderer (spec §3.3). `tools` is a part kind, rendered by ToolsPart. */
export const BLOCKS: Record<string, Entry> = {
  chart: entry(S.chartSchema, ChartBlock),
  table: entry(S.tableSchema, TableBlock),
  notice: entry(S.noticeSchema, NoticeBlock),
  attachment: entry(S.attachmentSchema, AttachmentBlock),
  price_chart: entry(S.priceChartSchema, PriceChartBlock),
  symbol_card: entry(S.symbolCardSchema, SymbolCardBlock),
  plan: entry(S.planSchema, PlanBlock),
  action: entry(S.actionSchema, ActionBlock),
  citation: entry(S.citationSchema, CitationBlock),
};

export function BlockView({ type, payload, ...handlers }: { type: string; payload: unknown } & BlockHandlers) {
  const e = BLOCKS[type];
  const parsed = e?.schema.safeParse(payload);
  if (!e || !parsed?.success) {
    console.warn("chat: cannot render block", type, parsed?.error?.issues);
    return <p className="rounded-sm border border-dashed border-border px-3 py-2 text-xs text-text-muted">Không hiển thị được khối này.</p>;
  }
  const C = e.Component;
  return <C p={parsed.data as never} {...handlers} />;
}
