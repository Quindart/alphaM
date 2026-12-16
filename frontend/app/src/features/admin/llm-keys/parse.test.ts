import { expect, it } from "vitest";
import { keyFormatError, parseBulk } from "./parse";

const K1 = "sk-ant-api03-AAAAAAAAAAAAAAAAAAAAa1F3";
const K2 = "sk-ant-api03-BBBBBBBBBBBBBBBBBBBB9kQ2";

it("parses 'label, key' and bare keys, skipping blanks and comments", () => {
  expect(parseBulk(`Chính, ${K1}\n\n# ghi chú\n${K2}\n`)).toEqual([
    { line: 1, label: "Chính", key: K1, error: undefined },
    { line: 4, label: "", key: K2, error: undefined },
  ]);
});

it("flags bad prefixes, short keys and duplicates", () => {
  const got = parseBulk(`a, sk-live-xxxxxxxxxxxxxxxxxxxx\nsk-ant-short\n${K1}\nlại, ${K1}`);
  expect(got.map((d) => d.error)).toEqual(["Khóa phải bắt đầu bằng sk-ant-", "Khóa không hợp lệ", undefined, "Trùng khóa ở dòng trên"]);
});

it("keyFormatError", () => {
  expect(keyFormatError("")).toBe("Thiếu khóa");
  expect(keyFormatError(K1)).toBeUndefined();
  expect(keyFormatError("sk-ant-has space inside-xxxxxxxx")).toBe("Khóa không hợp lệ");
});
