"""Input nodes: parameters filled by the caller, and symbol lists."""

from __future__ import annotations

import re
from typing import Any, Literal

from pydantic import BaseModel, ConfigDict, Field

from app.pipeline.spec import PARAMS, SYMBOLS, NodeDef, NodeError, Port, RunContext
from app.pipeline.values import Param, Symbols

_SYM = re.compile(r"^[A-Z0-9]{1,10}$")


def _symbols(raw: Any) -> tuple[str, ...]:
    items = raw.split(",") if isinstance(raw, str) else list(raw or [])
    out: list[str] = []
    for it in items:
        s = str(it).strip().upper()
        if not s:
            continue
        if not _SYM.match(s):
            raise NodeError(f"mã không hợp lệ: {s[:12]}")
        if s not in out:
            out.append(s)
    if len(out) > 200:
        raise NodeError("tối đa 200 mã")
    return tuple(out)


class ParamCfg(BaseModel):
    model_config = ConfigDict(extra="forbid")
    name: str = Field(pattern=r"^[a-z][a-z0-9_]{0,30}$")
    kind: Literal["string", "int", "symbol", "symbols"] = "string"
    description: str = Field(default="", max_length=200)
    default: str | int | list[str] | None = None
    required: bool = True


def _param(inputs: dict[str, Any], cfg: ParamCfg, ctx: RunContext) -> dict[str, Any]:
    raw = ctx.params.get(cfg.name, cfg.default)
    if raw is None or raw == "":
        if cfg.required:
            raise NodeError(f"thiếu tham số {cfg.name}")
        return {"value": Param(None)}
    try:
        if cfg.kind == "int":
            return {"value": Param(int(raw))}
        if cfg.kind == "symbol":
            syms = _symbols(str(raw))
            if len(syms) != 1:
                raise NodeError(f"tham số {cfg.name} phải là một mã")
            return {"value": Param(syms[0])}
        if cfg.kind == "symbols":
            return {"value": Param(list(_symbols(raw)))}
        return {"value": Param(str(raw)[:500])}
    except (TypeError, ValueError) as e:
        raise NodeError(f"tham số {cfg.name} sai kiểu") from e


PARAM = NodeDef("param", "input", "Tham số", (), (Port("value", PARAMS),), ParamCfg, _param)


class SymbolListCfg(BaseModel):
    model_config = ConfigDict(extra="forbid")
    preset: Literal["manual", "VN30", "HNX30"] = "manual"
    symbols: list[str] = Field(default_factory=list)


def _symbol_list(inputs: dict[str, Any], cfg: SymbolListCfg, ctx: RunContext) -> dict[str, Any]:
    p = inputs.get("params")
    if isinstance(p, Param) and p.value not in (None, "", []):
        return {"symbols": Symbols(_symbols(p.value))}
    if cfg.preset != "manual":
        return {"symbols": Symbols(_symbols(ctx.services.providers.get("vnstock").group_symbols(cfg.preset)))}
    syms = _symbols(cfg.symbols)
    if not syms:
        raise NodeError("danh sách mã trống")
    return {"symbols": Symbols(syms)}


SYMBOL_LIST = NodeDef("symbol_list", "input", "Danh sách mã", (Port("params", PARAMS, required=False),),
                      (Port("symbols", SYMBOLS),), SymbolListCfg, _symbol_list)
