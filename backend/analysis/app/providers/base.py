"""Provider schema (drives the admin config modal) and the base adapter."""

from __future__ import annotations

from dataclasses import dataclass
from typing import Any, ClassVar

from app.pipeline.values import Table

FIELD_TYPES = ("string", "int", "url", "enum", "list", "secret", "secret_multiline")
SECRET_TYPES = ("secret", "secret_multiline")


class ProviderError(Exception):
    """A provider failure with a message safe to show."""


class NotConfigured(ProviderError):
    pass


@dataclass(frozen=True)
class Field:
    key: str
    label: str
    type: str
    required: bool = False
    help: str = ""
    default: Any = None
    options: tuple[str, ...] = ()

    def to_json(self) -> dict[str, Any]:
        d: dict[str, Any] = {"key": self.key, "label": self.label, "type": self.type, "required": self.required}
        if self.help:
            d["help"] = self.help
        if self.default is not None:
            d["default"] = list(self.default) if isinstance(self.default, tuple) else self.default
        if self.options:
            d["options"] = list(self.options)
        return d


@dataclass(frozen=True)
class ProviderSchema:
    id: str
    label: str
    category: str  # market | news
    capabilities: tuple[str, ...]
    fields: tuple[Field, ...]

    def to_json(self) -> dict[str, Any]:
        return {"id": self.id, "label": self.label, "category": self.category,
                "capabilities": list(self.capabilities), "fields": [f.to_json() for f in self.fields]}


class BaseProvider:
    schema: ClassVar[ProviderSchema]

    def __init__(self) -> None:
        self.cfg: dict[str, Any] = {}

    def configure(self, cfg: dict[str, Any]) -> None:
        merged: dict[str, Any] = {}
        for f in self.schema.fields:
            v = cfg.get(f.key, f.default)
            if isinstance(v, str):
                v = v.strip()
            if f.type in SECRET_TYPES and not isinstance(v, str):
                v = None
            if f.required and (v is None or v == "" or v == []):
                raise NotConfigured(f"thiếu {f.label}")
            if v is not None:
                merged[f.key] = v
        self.cfg = merged
        self._on_configure()

    def _on_configure(self) -> None:
        return None

    def _unsupported(self) -> ProviderError:
        return ProviderError(f"{self.schema.label} không hỗ trợ dữ liệu này")

    def health(self) -> None:
        raise ProviderError(f"{self.schema.label} chưa hỗ trợ kiểm tra kết nối")

    def quotes(self, symbols: list[str]) -> Table:
        raise self._unsupported()

    def candles(self, symbols: list[str], days: int) -> Table:
        raise self._unsupported()

    def fundamentals(self, symbols: list[str], period: str) -> Table:
        raise self._unsupported()

    def news(self, symbols: list[str], limit: int) -> Table:
        raise self._unsupported()

    def group_symbols(self, group: str) -> list[str]:
        raise self._unsupported()
