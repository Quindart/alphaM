import { useState } from "react";
import type { JsonSchema, JsonSchemaProp } from "../api/catalog";

type Props = { schema: JsonSchema; value: Record<string, unknown>; onChange: (next: Record<string, unknown>) => void; disabled?: boolean };
const field = "h-8 w-full rounded-sm border border-border bg-surface px-2 text-sm";

export function SchemaForm({ schema, value, onChange, disabled }: Props) {
  const props = schema.properties ?? {};
  const set = (key: string, v: unknown) => onChange({ ...value, [key]: v });
  return (
    <div className="flex flex-col gap-3">
      {Object.entries(props).map(([key, p]) => {
        const label = p.title ?? key;
        const current = key in value ? value[key] : p.default;
        return (
          <div key={key} className="flex flex-col gap-1 text-sm">
            <span className="text-text">{label}</span>
            {p.description && <span className="text-xs text-text-muted">{p.description}</span>}
            <Control prop={p} label={label} current={current} disabled={disabled} onSet={(v) => set(key, v)} />
          </div>
        );
      })}
    </div>
  );
}

function Control({ prop, label, current, disabled, onSet }: { prop: JsonSchemaProp; label: string; current: unknown; disabled?: boolean; onSet: (v: unknown) => void }) {
  if (prop.enum) {
    return (
      <select aria-label={label} className={field} disabled={disabled} value={String(current ?? "")} onChange={(e) => onSet(e.target.value)}>
        {prop.enum.map((o) => <option key={String(o)} value={String(o)}>{String(o)}</option>)}
      </select>
    );
  }
  if (prop.type === "integer" || prop.type === "number") {
    return (
      <input aria-label={label} type="number" className={field} disabled={disabled} min={prop.minimum} max={prop.maximum}
        value={current === undefined ? "" : String(current)}
        onChange={(e) => onSet(e.target.value === "" ? undefined : Number(e.target.value))} />
    );
  }
  if (prop.type === "boolean") {
    return <input aria-label={label} type="checkbox" disabled={disabled} checked={Boolean(current)} onChange={(e) => onSet(e.target.checked)} />;
  }
  if (prop.type === "array" && prop.items?.type === "string") {
    return <LinesInput label={label} current={current} disabled={disabled} onSet={onSet} />;
  }
  if (prop.type === "array" && prop.items) {
    return <ObjectList itemSchema={prop.items} items={Array.isArray(current) ? (current as Record<string, unknown>[]) : []} disabled={disabled} onSet={onSet} label={label} />;
  }
  return (
    <input aria-label={label} className={field} disabled={disabled} value={String(current ?? "")}
      onChange={(e) => onSet(e.target.value)} />
  );
}

function ObjectList({ itemSchema, items, disabled, onSet, label }: { itemSchema: JsonSchemaProp; items: Record<string, unknown>[]; disabled?: boolean; onSet: (v: unknown) => void; label: string }) {
  const [ids, setIds] = useState<number[]>(() => items.map((_, i) => i));
  const [nextId, setNextId] = useState(items.length);
  if (ids.length !== items.length) {
    // External length change (undo/redo): pad or truncate; add/remove below keep ids aligned explicitly.
    const padded = ids.slice(0, items.length);
    let n = nextId;
    while (padded.length < items.length) padded.push(n++);
    setIds(padded);
    setNextId(n);
  }
  const sub: JsonSchema = { type: "object", properties: (itemSchema as { properties?: Record<string, JsonSchemaProp> }).properties ?? {} };
  return (
    <div className="flex flex-col gap-2" role="group" aria-label={label}>
      {items.map((item, i) => (
        <div key={ids[i] ?? `i${i}`} className="flex flex-col gap-2 rounded-sm border border-border p-2">
          <SchemaForm schema={sub} value={item} disabled={disabled}
            onChange={(next) => onSet(items.map((x, j) => (j === i ? next : x)))} />
          <button type="button" className="self-end text-xs text-text-muted" disabled={disabled}
            onClick={() => { setIds(ids.filter((_, j) => j !== i)); onSet(items.filter((_, j) => j !== i)); }}>Xóa mục</button>
        </div>
      ))}
      <button type="button" className="text-sm underline" disabled={disabled} onClick={() => { setIds([...ids, nextId]); setNextId(nextId + 1); onSet([...items, {}]); }}>Thêm mục</button>
    </div>
  );
}

/** Keeps the raw text locally so typing a newline is not swallowed by the trim/filter round-trip. */
function LinesInput({ label, current, disabled, onSet }: { label: string; current: unknown; disabled?: boolean; onSet: (v: unknown) => void }) {
  const lines = Array.isArray(current) ? (current as string[]) : [];
  const [text, setText] = useState(lines.join("\n"));
  // Re-derive the text only when the value changed from outside (undo/redo); compare parsed lines so a trailing newline typed locally survives.
  const [prev, setPrev] = useState(current);
  if (prev !== current) {
    setPrev(current);
    const parsed = text.split("\n").map((s) => s.trim()).filter(Boolean);
    if (parsed.length !== lines.length || parsed.some((l, i) => l !== lines[i])) setText(lines.join("\n"));
  }
  return (
    <textarea aria-label={label} className={`${field} h-20 py-1`} disabled={disabled} value={text}
      onChange={(e) => {
        setText(e.target.value);
        onSet(e.target.value.split("\n").map((s) => s.trim()).filter(Boolean));
      }} />
  );
}
