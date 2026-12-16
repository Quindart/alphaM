export type ToolStep = { id: string; name: string; label: string; status: "running" | "done" | "error"; ms?: number };

export type Part =
  | { kind: "text"; md: string }
  | { kind: "block"; id: string; type: string; v: number; payload: unknown }
  | { kind: "tools"; steps: ToolStep[] };

export type MessageStatus = "streaming" | "done" | "stopped" | "error";

export type UIMessage = {
  id: string;
  role: "user" | "assistant";
  parts: Part[];
  status: MessageStatus;
  createdAt: string;
};
