export type SecretField = { key: string; label: string; type: string; required: boolean; options?: string[] };
export type SecretEdit = { kind: "keep" } | { kind: "clear" } | { kind: "set"; value: string };

/** Mirrors the API contract (spec §9a): "" keeps a stored secret, null deletes it, a string sets it. */
export function buildSavePayload(fields: SecretField[], form: Record<string, unknown>, secretEdits: Record<string, SecretEdit>, enabled?: boolean) {
  const config: Record<string, unknown> = {};
  const secrets: Record<string, string | null> = {};
  for (const f of fields) {
    if (f.type === "secret" || f.type === "secret_multiline") {
      const edit: SecretEdit = secretEdits[f.key] ?? { kind: "keep" };
      if (edit.kind === "keep") secrets[f.key] = "";
      else if (edit.kind === "clear") secrets[f.key] = null;
      else secrets[f.key] = edit.value.trim();
      continue;
    }
    const raw = form[f.key];
    if (typeof raw === "string") {
      const t = raw.trim();
      if (t !== "") config[f.key] = t;
    } else if (raw !== undefined && raw !== null) {
      config[f.key] = raw;
    }
  }
  return { config, secrets, enabled };
}
