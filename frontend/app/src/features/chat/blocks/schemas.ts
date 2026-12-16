import { z } from "zod";

const meta = { source: z.string().optional(), asof: z.string().optional() };

export const chartSchema = z.object({
  kind: z.enum(["line", "bar", "area", "pie"]),
  title: z.string(),
  x: z.object({ label: z.string() }).optional(),
  y: z.object({ label: z.string().optional(), unit: z.string().optional() }).optional(),
  series: z.array(z.object({
    name: z.string(),
    points: z.array(z.object({ x: z.union([z.string(), z.number()]), y: z.number() })),
  })).min(1),
  ...meta,
});

export const tableSchema = z.object({
  title: z.string().optional(),
  columns: z.array(z.object({
    key: z.string(), label: z.string(), type: z.enum(["text", "number", "pct", "price", "symbol"]),
  })).min(1),
  rows: z.array(z.record(z.string(), z.unknown())),
  ...meta,
});

export const noticeSchema = z.object({ level: z.enum(["stale", "limit", "failed", "info"]), text: z.string() });

export const attachmentSchema = z.union([
  z.object({ file_id: z.string(), name: z.string(), mime: z.string(), size: z.number().optional() }),
  z.object({ url: z.string(), alt: z.string().optional(), source: z.string().optional() }),
]);

export const priceChartSchema = z.object({
  symbol: z.string(),
  timeframe: z.string(),
  candles: z.array(z.object({ t: z.string(), o: z.number(), h: z.number(), l: z.number(), c: z.number(), v: z.number().optional() })).min(1),
  ...meta,
});

export const symbolCardSchema = z.object({
  symbol: z.string(), name: z.string().optional(),
  price: z.number(), ref: z.number(), ceil: z.number(), floor: z.number(),
  change: z.number(), pct: z.number(), volume: z.number().optional(), asof: z.string().optional(),
});

export const planSchema = z.object({
  symbol: z.string(), strategy_id: z.string().optional(),
  entry_lo: z.number(), entry_hi: z.number(), stop: z.number(), tp1: z.number(), tp2: z.number().optional(),
  qty: z.number().optional(), expected: z.string().optional(), warnings: z.array(z.string()).default([]),
});

export const actionSchema = z.object({ description: z.string(), undoable: z.boolean().default(false), action_id: z.string().optional() });

export const citationSchema = z.object({
  index: z.number(), title: z.string(), source: z.string().optional(), url: z.string().optional(),
  published_at: z.string().optional(), snippet: z.string().optional(),
});

export type ChartPayload = z.infer<typeof chartSchema>;
export type TablePayload = z.infer<typeof tableSchema>;
export type NoticePayload = z.infer<typeof noticeSchema>;
export type AttachmentPayload = z.infer<typeof attachmentSchema>;
export type PriceChartPayload = z.infer<typeof priceChartSchema>;
export type SymbolCardPayload = z.infer<typeof symbolCardSchema>;
export type PlanPayload = z.infer<typeof planSchema>;
export type ActionPayload = z.infer<typeof actionSchema>;
export type CitationPayload = z.infer<typeof citationSchema>;
