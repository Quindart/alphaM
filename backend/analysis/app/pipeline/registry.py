"""All node types, and the catalog the admin UI and Go read."""

from __future__ import annotations

from typing import Any

from app.pipeline.nodes import claude, inputs, outputs, process, sources
from app.pipeline.spec import NodeDef

NODES: dict[str, NodeDef] = {d.type: d for d in (
    inputs.PARAM, inputs.SYMBOL_LIST,
    sources.VNSTOCK, sources.RSS, sources.SSI_FASTCONNECT, sources.DNSE,
    process.INDICATOR, process.FILTER, process.SORT_TOP, process.JOIN, process.COMPUTE,
    claude.CLAUDE,
    outputs.OUT_TABLE, outputs.OUT_CHART, outputs.OUT_TEXT,
)}


def catalog(providers: Any) -> list[dict[str, Any]]:
    out = []
    for d in NODES.values():
        item = d.catalog()
        if d.provider:
            state, msg = providers.state(d.provider)
            item["provider_state"] = {"state": state, "message": msg}
        out.append(item)
    return out
