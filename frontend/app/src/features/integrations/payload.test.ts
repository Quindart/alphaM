import { expect, it } from "vitest";
import { buildSavePayload, type SecretField } from "./payload";

const fields: SecretField[] = [
  { key: "api_key", label: "API key", type: "secret", required: true },
  { key: "account", label: "Tài khoản", type: "string", required: false },
  { key: "source", label: "Nguồn", type: "enum", required: false, options: ["KBS", "VCI"] },
];

it("keeps untouched secrets, clears on request, sets trimmed new values and drops blank plain fields", () => {
  const p = buildSavePayload(fields, { account: "  0001 ", source: "KBS" }, { api_key: { kind: "keep" } }, true);
  expect(p).toEqual({ config: { account: "0001", source: "KBS" }, secrets: { api_key: "" }, enabled: true });
  expect(buildSavePayload(fields, {}, { api_key: { kind: "clear" } }).secrets).toEqual({ api_key: null });
  expect(buildSavePayload(fields, {}, { api_key: { kind: "set", value: "  NEWKEY  " } }).secrets).toEqual({ api_key: "NEWKEY" });
  expect(buildSavePayload(fields, { account: "   " }, {}).config).toEqual({});
});

it("treats a typed value of \"clear\" or \"keep\" as a real secret, not a command", () => {
  expect(buildSavePayload(fields, {}, { api_key: { kind: "set", value: "clear" } }).secrets).toEqual({ api_key: "clear" });
  expect(buildSavePayload(fields, {}, { api_key: { kind: "set", value: "keep" } }).secrets).toEqual({ api_key: "keep" });
});
