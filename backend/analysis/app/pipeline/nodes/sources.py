"""Source nodes: one per provider; only outputs that have a wire are fetched."""

from __future__ import annotations

from collections.abc import Callable
from typing import Any, Literal

from pydantic import BaseModel, ConfigDict, Field

from app.pipeline.spec import (
    CANDLES,
    FUNDAMENTALS,
    NEWS,
    QUOTES,
    SYMBOLS,
    NodeDef,
    NodeError,
    Port,
    RunContext,
)
from app.pipeline.values import Symbols, Table
from app.providers.base import ProviderError

Fallback = Literal["vnstock", "ssi_fastconnect", "dnse"] | None


class MarketCfg(BaseModel):
    model_config = ConfigDict(extra="forbid")
    days: int = Field(default=120, ge=2, le=1500)
    period: Literal["quarter", "year"] = "quarter"
    fallback: Fallback = None


class NewsCfg(BaseModel):
    model_config = ConfigDict(extra="forbid")
    limit: int = Field(default=20, ge=1, le=100)


# port name -> (port type, method name, args builder)
_CALLS: dict[str, tuple[str, str, Callable[[list[str], Any], tuple]]] = {
    "quotes": (QUOTES, "quotes", lambda s, c: (s,)),
    "candles": (CANDLES, "candles", lambda s, c: (s, c.days)),
    "fundamentals": (FUNDAMENTALS, "fundamentals", lambda s, c: (s, c.period)),
    "news": (NEWS, "news", lambda s, c: (s, c.limit)),
}


def _fetch(ctx: RunContext, pid: str, method: str, args: tuple) -> Table:
    prov = ctx.services.providers.get(pid)
    load = lambda: getattr(prov, method)(*args)
    return ctx.services.providers.cache.get_or_load((pid, method, *args), load)


def _make(pid: str, label: str, ports: tuple[str, ...], cfg_model: type[BaseModel], symbols_required: bool) -> NodeDef:
    def run(inputs: dict[str, Any], cfg: Any, ctx: RunContext) -> dict[str, Any]:
        syms_v = inputs.get("symbols")
        syms = list(syms_v.items) if isinstance(syms_v, Symbols) else []
        out: dict[str, Any] = {}
        for port in ports:
            if ctx.wanted and port not in ctx.wanted:
                continue
            ctx.check()
            _, method, build = _CALLS[port]
            args = (syms, *build(syms, cfg)[1:])
            try:
                out[port] = _fetch(ctx, pid, method, args)
            except ProviderError as e:
                fb = getattr(cfg, "fallback", None)
                if not fb or fb == pid:
                    raise NodeError(str(e)) from e
                try:
                    out[port] = _fetch(ctx, fb, method, args)
                except ProviderError as e2:
                    raise NodeError(f"{e}; dự phòng {fb}: {e2}") from e2
        return out

    outs = tuple(Port(p, _CALLS[p][0]) for p in ports)
    return NodeDef(pid, "source", label, (Port("symbols", SYMBOLS, required=symbols_required),), outs, cfg_model,
                   run, provider=pid)


VNSTOCK = _make("vnstock", "vnstock", ("quotes", "candles", "fundamentals"), MarketCfg, True)
RSS = _make("rss", "RSS tin tức", ("news",), NewsCfg, False)
SSI_FASTCONNECT = _make("ssi_fastconnect", "SSI FastConnect", ("quotes", "candles"), MarketCfg, True)
DNSE = _make("dnse", "DNSE LightSpeed", ("quotes",), MarketCfg, True)
