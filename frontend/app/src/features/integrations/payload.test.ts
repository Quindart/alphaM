import { expect, it } from "vitest";
import { buildSavePayload, type SecretField } from "./payload";

const fields: SecretField[] = [
  { key: "api_key", label: "API key", type: "secret", required: true },
  { key: "account", label: "Tài khoản", type: "string", required: false },
  { key: "source", label: "Nguồn", type: "enum", required: false, options: ["KBS", "VCI"] },
];

it("keeps untouched secrets, clears on request, sets trimmed new values and drops blank plain fields", () => {
  const p = buildSavePayload(fields, { account: "  0001 ", source: "KBS" }, { api_key: "keep" }, true);
  expect(p).toEqual({ config: { account: "0001", source: "KBS" }, secrets: { api_key: "" }, enabled: true });
  expect(buildSavePayload(fields, {}, { api_key: "clear" }).secrets).toEqual({ api_key: null });
  expect(buildSavePayload(fields, {}, { api_key: "  NEWKEY  " }).secrets).toEqual({ api_key: "NEWKEY" });
  expect(buildSavePayload(fields, { account: "   " }, {}).config).toEqual({});
});
