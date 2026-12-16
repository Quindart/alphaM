"""Port types, node definitions and the per-run context."""

from __future__ import annotations

import threading
from collections.abc import Callable
from dataclasses import dataclass, field
from typing import Any

from pydantic import BaseModel

SYMBOLS, QUOTES, CANDLES, FUNDAMENTALS = "symbols", "quotes", "candles", "fundamentals"
NEWS, TABLE, TEXT, PARAMS, ANY = "news", "table", "text", "params", "any"
TABULAR = frozenset({QUOTES, CANDLES, FUNDAMENTALS, NEWS, TABLE})
BLOCK = "_block"  # output nodes return {BLOCK: chat block dict}
MAX_MULTI = 8


def compatible(out_type: str, in_type: str) -> bool:
    if in_type == ANY:
        return out_type != PARAMS
    if in_type == TABLE:
        return out_type in TABULAR
    return out_type == in_type


class NodeError(Exception):
    """A failure whose message is safe to show to the admin and to Claude."""


class Cancelled(Exception):
    """The run was stopped."""


@dataclass(frozen=True)
class Port:
    name: str
    type: str
    required: bool = True
    multi: bool = False


@dataclass
class Services:
    providers: Any = None  # app.providers.registry.ProviderRegistry
    claude: Callable[[str, str, str, int], str] | None = None  # (system, user, effort, max_tokens) -> text


@dataclass
class RunContext:
    params: dict[str, Any] = field(default_factory=dict)
    services: Services = field(default_factory=Services)
    cancel: threading.Event = field(default_factory=threading.Event)
    trigger: str = "manual"
    node_id: str = ""
    wanted: frozenset[str] = frozenset()  # output ports that have at least one wire

    def check(self) -> None:
        if self.cancel.is_set():
            raise Cancelled()


ConfigModel = type[BaseModel]
NodeRun = Callable[[dict[str, Any], Any, RunContext], dict[str, Any]]


@dataclass(frozen=True)
class NodeDef:
    type: str
    group: str  # input | source | process | ai | output
    label: str
    inputs: tuple[Port, ...]
    outputs: tuple[Port, ...]
    config: ConfigModel
    run: NodeRun
    provider: str | None = None

    def input(self, name: str) -> Port | None:
        return next((p for p in self.inputs if p.name == name), None)

    def output(self, name: str) -> Port | None:
        return next((p for p in self.outputs if p.name == name), None)

    def catalog(self) -> dict[str, Any]:
        def ports(ps: tuple[Port, ...]) -> list[dict[str, Any]]:
            return [{"name": p.name, "type": p.type, "required": p.required, "multi": p.multi} for p in ps]
        return {"type": self.type, "group": self.group, "label": self.label, "provider": self.provider,
                "inputs": ports(self.inputs), "outputs": ports(self.outputs),
                "config_schema": self.config.model_json_schema()}
