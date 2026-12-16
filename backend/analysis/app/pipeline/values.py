"""Typed values that flow along pipeline wires."""

from __future__ import annotations

from dataclasses import dataclass, field
from datetime import UTC, datetime
from typing import Any

MAX_ROWS = 5000


def now_iso() -> str:
    return datetime.now(UTC).isoformat(timespec="seconds")


@dataclass(frozen=True)
class Table:
    kind: str  # quotes | candles | fundamentals | news | table
    rows: list[dict[str, Any]] = field(default_factory=list)
    source: str = ""
    as_of: str = ""
    stale: bool = False
    truncated: bool = False

    def columns(self) -> list[str]:
        cols: list[str] = []
        for r in self.rows[:50]:
            for k in r:
                if k not in cols:
                    cols.append(k)
        return cols


def make_table(kind: str, rows: list[dict[str, Any]], source: str = "", as_of: str = "", stale: bool = False) -> Table:
    truncated = len(rows) > MAX_ROWS
    return Table(kind, list(rows[:MAX_ROWS]), source, as_of, stale, truncated)


@dataclass(frozen=True)
class Symbols:
    items: tuple[str, ...]


@dataclass(frozen=True)
class Text:
    text: str
    source: str = ""


@dataclass(frozen=True)
class Param:
    value: Any


def rows_of(v: Any) -> int:
    if isinstance(v, Table):
        return len(v.rows)
    if isinstance(v, Symbols):
        return len(v.items)
    return 1 if v is not None else 0


def preview(v: Any, n: int = 20) -> Any:
    if isinstance(v, Table):
        return {"kind": v.kind, "columns": v.columns(), "rows": v.rows[:n], "source": v.source, "as_of": v.as_of,
                "stale": v.stale, "truncated": v.truncated}
    if isinstance(v, Symbols):
        return {"symbols": list(v.items[:n])}
    if isinstance(v, Text):
        return {"text": v.text[:2000]}
    if isinstance(v, Param):
        return {"value": v.value}
    return None
