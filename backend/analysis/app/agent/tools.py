"""Client tools for the chat agent. Display tools only reference data produced by a data tool in the same turn."""

from __future__ import annotations

import ast
import json
import math
import operator
import uuid
from collections.abc import Callable
from dataclasses import dataclass
from datetime import UTC, datetime
from typing import Any, Literal

from pydantic import BaseModel, ConfigDict, Field, ValidationError

TOOL_LABELS = {"calculator": "Đang tính toán", "show_chart": "Đang vẽ biểu đồ", "show_table": "Đang dựng bảng"}


# Strict tool schemas reject maxItems (and minItems other than 0/1); size limits live in the pydantic models below.
def _schema(props: dict, required: list[str]) -> dict:
    return {"type": "object", "properties": props, "required": required, "additionalProperties": False}


TOOL_DEFS: list[dict[str, Any]] = [
    {
        "name": "calculator",
        "description": "Tính các biểu thức số học (+ - * / ** %, sqrt, log, exp, abs, round, min, max) từ số liệu "
                       "người dùng cung cấp. Kết quả có source_ref để dùng cho show_chart / show_table.",
        "strict": True,
        "eager_input_streaming": True,
        "input_schema": _schema({"items": {"type": "array", "minItems": 1, "description": "Tối đa 50 biểu thức.", "items": _schema(
            {"label": {"type": "string"}, "expr": {"type": "string"}}, ["label", "expr"])}}, ["items"]),
    },
    {
        "name": "show_chart",
        "description": "Hiển thị biểu đồ cho người dùng từ dữ liệu của một lần gọi công cụ dữ liệu trước đó trong "
                       "lượt này (source_ref). x là tên trường trục hoành, y là các trường số.",
        "strict": True,
        "eager_input_streaming": True,
        "input_schema": _schema({
            "kind": {"type": "string", "enum": ["line", "bar", "area", "pie"]},
            "title": {"type": "string"},
            "source_ref": {"type": "string"},
            "x": {"type": "string"},
            "y": {"type": "array", "minItems": 1, "description": "Tối đa 6 trường.", "items": {"type": "string"}},
            "unit": {"type": "string"},
        }, ["kind", "title", "source_ref", "x", "y"]),
    },
    {
        "name": "show_table",
        "description": "Hiển thị bảng cho người dùng từ dữ liệu của một lần gọi công cụ dữ liệu trước đó (source_ref).",
        "strict": True,
        "eager_input_streaming": True,
        "input_schema": _schema({
            "title": {"type": "string"},
            "source_ref": {"type": "string"},
            "columns": {"type": "array", "minItems": 1, "description": "Tối đa 12 cột.", "items": _schema({
                "key": {"type": "string"},
                "label": {"type": "string"},
                "type": {"type": "string", "enum": ["text", "number", "pct", "price", "symbol"]},
            }, ["key", "label", "type"])},
        }, ["title", "source_ref", "columns"]),
    },
]


class TurnCache(dict[str, list[dict[str, Any]]]):
    """Rows produced by data tools in the current turn, keyed by tool_use_id."""


@dataclass
class ToolOutcome:
    content: str
    is_error: bool = False
    block: dict[str, Any] | None = None


class _Strict(BaseModel):
    model_config = ConfigDict(extra="forbid")


class CalcItem(_Strict):
    label: str = Field(min_length=1, max_length=60)
    expr: str = Field(min_length=1, max_length=200)


class CalculatorInput(_Strict):
    items: list[CalcItem] = Field(min_length=1, max_length=50)


class ShowChartInput(_Strict):
    kind: Literal["line", "bar", "area", "pie"]
    title: str = Field(min_length=1, max_length=120)
    source_ref: str
    x: str
    y: list[str] = Field(min_length=1, max_length=6)
    unit: str = Field(default="", max_length=20)


class Column(_Strict):
    key: str
    label: str = Field(min_length=1, max_length=60)
    type: Literal["text", "number", "pct", "price", "symbol"]


class ShowTableInput(_Strict):
    title: str = Field(min_length=1, max_length=120)
    source_ref: str
    columns: list[Column] = Field(min_length=1, max_length=12)


_BIN = {ast.Add: operator.add, ast.Sub: operator.sub, ast.Mult: operator.mul, ast.Div: operator.truediv,
        ast.Mod: operator.mod, ast.Pow: operator.pow}
_FUNCS: dict[str, Callable[..., Any]] = {"sqrt": math.sqrt, "log": math.log, "exp": math.exp, "abs": abs, "round": round, "min": min, "max": max}


def _eval(node: ast.AST) -> float:
    if isinstance(node, ast.Expression):
        return _eval(node.body)
    if isinstance(node, ast.Constant) and isinstance(node.value, int | float) and not isinstance(node.value, bool):
        return float(node.value)
    if isinstance(node, ast.UnaryOp) and isinstance(node.op, ast.USub | ast.UAdd):
        v = _eval(node.operand)
        return -v if isinstance(node.op, ast.USub) else v
    if isinstance(node, ast.BinOp) and type(node.op) in _BIN:
        left, right = _eval(node.left), _eval(node.right)
        if isinstance(node.op, ast.Pow) and (abs(right) > 100 or abs(left) > 1e6):
            raise ValueError("exponent too large")
        return float(_BIN[type(node.op)](left, right))
    if (isinstance(node, ast.Call) and isinstance(node.func, ast.Name) and node.func.id in _FUNCS
            and not node.keywords and len(node.args) <= 8):
        args = [_eval(a) for a in node.args]
        if node.func.id == "round" and len(args) == 2:
            return float(round(args[0], int(args[1])))
        return float(_FUNCS[node.func.id](*args))
    raise ValueError("unsupported expression")


def _calc(expr: str) -> float:
    v = _eval(ast.parse(expr, mode="eval"))
    if not math.isfinite(v):
        raise ValueError("result is not finite")
    return v


def _now() -> str:
    return datetime.now(UTC).isoformat(timespec="seconds")


def _err(msg: str) -> ToolOutcome:
    return ToolOutcome(content=msg, is_error=True)


def _rows(cache: TurnCache, ref: str) -> list[dict[str, Any]] | None:
    return cache.get(ref)


def run_tool(name: str, tool_use_id: str, raw_input: object, cache: TurnCache) -> ToolOutcome:
    try:
        if name == "calculator":
            inp = CalculatorInput.model_validate(raw_input)
            calc_rows: list[dict[str, Any]] = []
            for it in inp.items:
                try:
                    calc_rows.append({"label": it.label, "value": round(_calc(it.expr), 10)})
                except (ValueError, ZeroDivisionError, SyntaxError, TypeError, OverflowError) as e:
                    return _err(f"Biểu thức '{it.label}' không hợp lệ: {type(e).__name__}")
            cache[tool_use_id] = calc_rows
            return ToolOutcome(content=json.dumps({"source_ref": tool_use_id, "rows": calc_rows}, ensure_ascii=False))
        if name == "show_chart":
            c = ShowChartInput.model_validate(raw_input)
            rows = _rows(cache, c.source_ref)
            if rows is None:
                return _err("source_ref không tồn tại trong lượt này; hãy gọi công cụ dữ liệu trước.")
            if not rows or any(c.x not in r for r in rows):
                return _err(f"Trường x '{c.x}' không có trong dữ liệu.")
            for f in c.y:
                if any(not isinstance(r.get(f), int | float) or isinstance(r.get(f), bool) for r in rows):
                    return _err(f"Trường y '{f}' phải là số ở mọi dòng.")
            if len(rows) > 500:
                return _err("Tối đa 500 điểm dữ liệu.")
            payload = {"kind": c.kind, "title": c.title, "x": {"label": c.x}, "y": {"label": ", ".join(c.y), "unit": c.unit},
                       "series": [{"name": f, "points": [{"x": r[c.x], "y": r[f]} for r in rows]} for f in c.y],
                       "source": "AlphaM · tính toán", "asof": _now()}
            bid = "b_" + uuid.uuid4().hex[:8]
            return ToolOutcome(content=f"Đã hiển thị biểu đồ {bid} ({c.kind}, {len(rows)} điểm).",
                               block={"id": bid, "type": "chart", "v": 1, "payload": payload})
        if name == "show_table":
            t = ShowTableInput.model_validate(raw_input)
            rows = _rows(cache, t.source_ref)
            if rows is None:
                return _err("source_ref không tồn tại trong lượt này; hãy gọi công cụ dữ liệu trước.")
            keys = [col.key for col in t.columns]
            if not rows or any(k not in rows[0] for k in keys):
                return _err("Cột không có trong dữ liệu: " + ", ".join(k for k in keys if not rows or k not in rows[0]))
            payload = {"title": t.title, "columns": [col.model_dump() for col in t.columns],
                       "rows": [{k: r.get(k) for k in keys} for r in rows[:200]],
                       "source": "AlphaM · tính toán", "asof": _now()}
            bid = "b_" + uuid.uuid4().hex[:8]
            return ToolOutcome(content=f"Đã hiển thị bảng {bid} ({len(payload['rows'])} dòng).",
                               block={"id": bid, "type": "table", "v": 1, "payload": payload})
    except ValidationError as e:
        return _err("Tham số không hợp lệ: " + "; ".join(f"{'.'.join(map(str, x['loc']))}: {x['msg']}" for x in e.errors()[:5]))
    return _err(f"Công cụ không tồn tại: {name}")
