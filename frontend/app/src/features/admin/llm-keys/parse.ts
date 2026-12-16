export type DraftKey = { line: number; label: string; key: string; error?: string };

export const KEY_RE = /^sk-ant-\S{13,293}$/;

export function keyFormatError(key: string): string | undefined {
  if (!key) return "Thiếu khóa";
  if (!key.startsWith("sk-ant-")) return "Khóa phải bắt đầu bằng sk-ant-";
  if (!KEY_RE.test(key)) return "Khóa không hợp lệ";
  return undefined;
}

/**
 * One key per line: "label, key" or just "key". Blank lines and #comments are skipped;
 * duplicate keys are flagged so the same key is never saved twice.
 */
export function parseBulk(text: string): DraftKey[] {
  const out: DraftKey[] = [];
  const seen = new Set<string>();
  text.split(/\r?\n/).forEach((raw, i) => {
    const line = raw.trim();
    if (!line || line.startsWith("#")) return;
    const comma = line.lastIndexOf(",");
    const label = comma >= 0 ? line.slice(0, comma).trim().slice(0, 60) : "";
    const key = (comma >= 0 ? line.slice(comma + 1) : line).trim();
    let error = keyFormatError(key);
    if (!error && seen.has(key)) error = "Trùng khóa ở dòng trên";
    seen.add(key);
    out.push({ line: i + 1, label, key, error });
  });
  return out;
}

export const mask = (last4: string) => `••••${last4}`;
