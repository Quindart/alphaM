"""Processing nodes: indicators, filter, sort/top N, join, computed column."""

from __future__ import annotations

from collections import defaultdict
from typing import Any, Literal

from pydantic import BaseModel, ConfigDict, Field

from app.expr import evaluate
from app.pipeline import indicators as ind
from app.pipeline.spec import CANDLES, TABLE, NodeDef, NodeError, Port, RunContext
from app.pipeline.values import Table, make_table


def _need(t: Table, *cols: str) -> None:
    have = set(t.columns())
    for c in cols:
        if c not in have:
            raise NodeError(f"không có cột {c}")


class IndicatorSpec(BaseModel):
    model_config = ConfigDict(extra="forbid")
    kind: Literal["sma", "ema", "rsi", "macd", "bollinger"]
    period: int = Field(default=14, ge=2, le=200, description="Window length; not used by macd (fixed 12/26/9).")


class IndicatorCfg(BaseModel):
    model_config = ConfigDict(extra="forbid")
    indicators: list[IndicatorSpec] = Field(min_length=1, max_length=6)
    latest_only: bool = False


def _r(v: float | None) -> float | None:
    return None if v is None else round(v, 4)


def _indicator(inputs: dict[str, Any], cfg: IndicatorCfg, ctx: RunContext) -> dict[str, Any]:
    t: Table = inputs["candles"]
    _need(t, "symbol", "date", "close")
    groups: dict[str, list[dict[str, Any]]] = defaultdict(list)
    for r in t.rows:
        groups[r["symbol"]].append(r)
    out: list[dict[str, Any]] = []
    for sym in sorted(groups):
        rows = sorted(groups[sym], key=lambda r: r["date"])
        closes = [float(r["close"]) for r in rows]
        cols: dict[str, list[float | None]] = {}
        for spec in cfg.indicators:
            n = spec.period
            if spec.kind == "sma":
                cols[f"sma_{n}"] = ind.sma(closes, n)
            elif spec.kind == "ema":
                cols[f"ema_{n}"] = ind.ema(closes, n)
            elif spec.kind == "rsi":
                cols[f"rsi_{n}"] = ind.rsi(closes, n)
            elif spec.kind == "macd":
                cols["macd"], cols["macd_signal"], cols["macd_hist"] = ind.macd(closes)
            else:
                cols[f"bb_mid_{n}"], cols[f"bb_upper_{n}"], cols[f"bb_lower_{n}"] = ind.bollinger(closes, n)
        enriched = [{**r, **{k: _r(v[i]) for k, v in cols.items()}} for i, r in enumerate(rows)]
        out.extend(enriched[-1:] if cfg.latest_only else enriched)
    return {"table": make_table("table", out, t.source, t.as_of, t.stale)}


INDICATOR = NodeDef("indicator", "process", "Chỉ báo", (Port("candles", CANDLES),), (Port("table", TABLE),),
                    IndicatorCfg, _indicator)


class Condition(BaseModel):
    model_config = ConfigDict(extra="forbid")
    column: str = Field(min_length=1, max_length=60)
    op: Literal["<", "<=", ">", ">=", "==", "!=", "contains"]
    value: float | str


class FilterCfg(BaseModel):
    model_config = ConfigDict(extra="forbid")
    conditions: list[Condition] = Field(min_length=1, max_length=10)
    mode: Literal["and", "or"] = "and"


def _num(v: Any) -> float | None:
    if isinstance(v, bool):
        return None
    try:
        return float(v)
    except (TypeError, ValueError):
        return None


def _match(cell: Any, c: Condition) -> bool:
    if c.op == "contains":
        return str(c.value).lower() in str(cell or "").lower()
    if cell is None:  # null (e.g. indicator warm-up) only matches "!="
        return c.op == "!="
    if isinstance(cell, int | float) and not isinstance(cell, bool) and _num(c.value) is not None:
        a, b = float(cell), float(_num(c.value))  # type: ignore[arg-type]
    else:
        a, b = str(cell), str(c.value)  # type: ignore[assignment]
    return {"<": a < b, "<=": a <= b, ">": a > b, ">=": a >= b, "==": a == b, "!=": a != b}[c.op]


def _filter(inputs: dict[str, Any], cfg: FilterCfg, ctx: RunContext) -> dict[str, Any]:
    t: Table = inputs["table"]
    _need(t, *[c.column for c in cfg.conditions])
    agg = all if cfg.mode == "and" else any
    rows = [r for r in t.rows if agg(_match(r.get(c.column), c) for c in cfg.conditions)]
    return {"table": make_table(t.kind, rows, t.source, t.as_of, t.stale)}


FILTER = NodeDef("filter", "process", "Lọc", (Port("table", TABLE),), (Port("table", TABLE),), FilterCfg, _filter)


class SortCfg(BaseModel):
    model_config = ConfigDict(extra="forbid")
    column: str = Field(min_length=1, max_length=60)
    desc: bool = True
    limit: int = Field(default=10, ge=1, le=5000)


def _sort(inputs: dict[str, Any], cfg: SortCfg, ctx: RunContext) -> dict[str, Any]:
    t: Table = inputs["table"]
    _need(t, cfg.column)
    present = [r for r in t.rows if r.get(cfg.column) is not None]
    missing = [r for r in t.rows if r.get(cfg.column) is None]
    try:
        present.sort(key=lambda r: r[cfg.column], reverse=cfg.desc)
    except TypeError as e:
        raise NodeError(f"cột {cfg.column} có kiểu lẫn lộn") from e
    return {"table": make_table(t.kind, (present + missing)[:cfg.limit], t.source, t.as_of, t.stale)}


SORT_TOP = NodeDef("sort_top", "process", "Sắp xếp / Top N", (Port("table", TABLE),), (Port("table", TABLE),),
                   SortCfg, _sort)


class JoinCfg(BaseModel):
    model_config = ConfigDict(extra="forbid")
    key: str = Field(default="symbol", min_length=1, max_length=60)
    how: Literal["inner", "left"] = "inner"


def _join(inputs: dict[str, Any], cfg: JoinCfg, ctx: RunContext) -> dict[str, Any]:
    left: Table = inputs["left"]
    right: Table = inputs["right"]
    _need(left, cfg.key)
    _need(right, cfg.key)
    by_key: dict[Any, dict[str, Any]] = {}
    for r in right.rows:
        by_key.setdefault(r[cfg.key], r)
    rows: list[dict[str, Any]] = []
    for lr in left.rows:
        rr = by_key.get(lr[cfg.key])
        if rr is None and cfg.how == "inner":
            continue
        row = dict(lr)
        for k, v in (rr or {}).items():
            if k == cfg.key:
                continue
            row[f"r_{k}" if k in lr else k] = v
        rows.append(row)
    stale = left.stale or right.stale
    source = ", ".join(s for s in dict.fromkeys([left.source, right.source]) if s)
    return {"table": make_table("table", rows, source, min(left.as_of, right.as_of), stale)}


JOIN = NodeDef("join", "process", "Ghép", (Port("left", TABLE), Port("right", TABLE)), (Port("table", TABLE),),
               JoinCfg, _join)


class ComputeCfg(BaseModel):
    model_config = ConfigDict(extra="forbid")
    column: str = Field(pattern=r"^[a-z][a-z0-9_]{0,40}$")
    expr: str = Field(min_length=1, max_length=200)


def _compute(inputs: dict[str, Any], cfg: ComputeCfg, ctx: RunContext) -> dict[str, Any]:
    t: Table = inputs["table"]
    rows: list[dict[str, Any]] = []
    for r in t.rows:
        names = {k: v for k, v in r.items() if isinstance(v, int | float) and not isinstance(v, bool)}
        try:
            val: float | None = round(evaluate(cfg.expr, names), 10)
        except ValueError:
            val = None
        rows.append({**r, cfg.column: val})
    if rows and all(r[cfg.column] is None for r in rows):
        raise NodeError("biểu thức không tính được trên dòng nào")
    return {"table": make_table("table", rows, t.source, t.as_of, t.stale)}


COMPUTE = NodeDef("compute", "process", "Tính toán", (Port("table", TABLE),), (Port("table", TABLE),),
                  ComputeCfg, _compute)
