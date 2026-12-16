"""Output nodes: produce the same chat blocks the chat UI already renders (table, chart) plus text."""

from __future__ import annotations

import uuid
from typing import Any, Literal

from pydantic import BaseModel, ConfigDict, Field

from app.pipeline.spec import BLOCK, TABLE, TEXT, NodeDef, NodeError, Port, RunContext
from app.pipeline.values import Table, Text, now_iso

ColType = Literal["text", "number", "pct", "price", "symbol"]


def _bid() -> str:
    return "b_" + uuid.uuid4().hex[:8]


class Column(BaseModel):
    model_config = ConfigDict(extra="forbid")
    key: str
    label: str = Field(min_length=1, max_length=60)
    type: ColType = "text"


class TableCfg(BaseModel):
    model_config = ConfigDict(extra="forbid")
    title: str = Field(min_length=1, max_length=120)
    columns: list[Column] = Field(default_factory=list, max_length=12)


def _guess(t: Table, key: str) -> ColType:
    if key == "symbol":
        return "symbol"
    vals = [r.get(key) for r in t.rows[:20] if r.get(key) is not None]
    return "number" if vals and all(isinstance(v, int | float) and not isinstance(v, bool) for v in vals) else "text"


def _table(inputs: dict[str, Any], cfg: TableCfg, ctx: RunContext) -> dict[str, Any]:
    t: Table = inputs["table"]
    cols = [c.model_dump() for c in cfg.columns] or [
        {"key": k, "label": k, "type": _guess(t, k)} for k in t.columns()[:12]]
    keys = [c["key"] for c in cols]
    missing = [k for k in keys if t.rows and k not in t.columns()]
    if missing:
        raise NodeError("cột không có trong dữ liệu: " + ", ".join(missing))
    payload = {"title": cfg.title, "columns": cols, "rows": [{k: r.get(k) for k in keys} for r in t.rows[:200]],
               "source": t.source or "AlphaM", "asof": t.as_of or now_iso(), "stale": t.stale}
    return {BLOCK: {"id": _bid(), "type": "table", "v": 1, "payload": payload}}


OUT_TABLE = NodeDef("out_table", "output", "Bảng", (Port("table", TABLE),), (), TableCfg, _table)


class ChartCfg(BaseModel):
    model_config = ConfigDict(extra="forbid")
    kind: Literal["line", "bar", "area", "pie"]
    title: str = Field(min_length=1, max_length=120)
    x: str
    y: list[str] = Field(min_length=1, max_length=6)
    unit: str = Field(default="", max_length=20)
    skip_nulls: bool = True


def _chart(inputs: dict[str, Any], cfg: ChartCfg, ctx: RunContext) -> dict[str, Any]:
    t: Table = inputs["table"]
    rows = t.rows[:500]
    if cfg.skip_nulls:
        rows = [r for r in rows if all(r.get(f) is not None for f in cfg.y)]
    if not rows or any(cfg.x not in r for r in rows):
        raise NodeError(f"trường x '{cfg.x}' không có trong dữ liệu")
    for f in cfg.y:
        if any(not isinstance(r.get(f), int | float) or isinstance(r.get(f), bool) for r in rows):
            raise NodeError(f"trường y '{f}' phải là số ở mọi dòng")
    payload = {"kind": cfg.kind, "title": cfg.title, "x": {"label": cfg.x},
               "y": {"label": ", ".join(cfg.y), "unit": cfg.unit},
               "series": [{"name": f, "points": [{"x": r[cfg.x], "y": r[f]} for r in rows]} for f in cfg.y],
               "source": t.source or "AlphaM", "asof": t.as_of or now_iso()}
    return {BLOCK: {"id": _bid(), "type": "chart", "v": 1, "payload": payload}}


OUT_CHART = NodeDef("out_chart", "output", "Biểu đồ", (Port("table", TABLE),), (), ChartCfg, _chart)


class TextCfg(BaseModel):
    model_config = ConfigDict(extra="forbid")
    title: str = Field(default="", max_length=120)


def _text(inputs: dict[str, Any], cfg: TextCfg, ctx: RunContext) -> dict[str, Any]:
    v: Text = inputs["text"]
    payload = {"title": cfg.title, "md": v.text, "source": v.source, "asof": now_iso()}
    return {BLOCK: {"id": _bid(), "type": "text", "v": 1, "payload": payload}}


OUT_TEXT = NodeDef("out_text", "output", "Văn bản", (Port("text", TEXT),), (), TextCfg, _text)
