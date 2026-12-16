import { useQuery } from "@tanstack/react-query";
import { customFetch } from "@/lib/api/fetcher";

export type PortType = "symbols" | "quotes" | "candles" | "fundamentals" | "news" | "table" | "text" | "params" | "any";
export type PortDef = { name: string; type: PortType; required: boolean; multi: boolean };
export type JsonSchema = { type?: string; properties?: Record<string, JsonSchemaProp>; required?: string[]; [k: string]: unknown };
export type JsonSchemaProp = { type?: string; title?: string; description?: string; default?: unknown; enum?: unknown[]; items?: JsonSchemaProp; minimum?: number; maximum?: number; anyOf?: JsonSchemaProp[]; [k: string]: unknown };
export type ProviderState = { state: "ready" | "disabled" | "needs_key" | "error"; message: string };
export type NodeTypeDef = {
  type: string;
  group: "input" | "source" | "process" | "ai" | "output";
  label: string;
  provider: string | null;
  inputs: PortDef[];
  outputs: PortDef[];
  config_schema: JsonSchema;
  provider_state?: ProviderState;
};

export async function fetchNodeCatalog(): Promise<NodeTypeDef[]> {
  const res = await customFetch<{ items: NodeTypeDef[] }>("/api/v1/admin/pipeline-node-types", { method: "GET" });
  return res.items;
}

export function useNodeCatalog() {
  return useQuery({ queryKey: ["pipeline-node-types"], queryFn: fetchNodeCatalog, staleTime: 30_000 });
}
