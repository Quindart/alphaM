"""Holds one configured instance per provider and its state for the admin UI."""

from __future__ import annotations

import threading
import time
from dataclasses import dataclass, field
from typing import Any

from app.providers.base import BaseProvider, NotConfigured, ProviderError, ProviderSchema
from app.providers.cache import SourceCache


@dataclass(frozen=True)
class ProviderConfig:
    id: str
    enabled: bool
    config: dict[str, Any] = field(default_factory=dict)


class ProviderRegistry:
    def __init__(self, classes: list[type[BaseProvider]], cache: SourceCache | None = None) -> None:
        self._classes = {c.schema.id: c for c in classes}
        self._lock = threading.Lock()
        self._instances: dict[str, BaseProvider] = {}
        self._states: dict[str, tuple[str, str]] = {pid: ("needs_key", "chưa nạp cấu hình") for pid in self._classes}
        self._routes: dict[str, dict[str, str | None]] = {}
        self.cache = cache or SourceCache(None)

    def set_routes(self, routes: dict[str, dict[str, str | None]]) -> None:
        """Route table: {capability: {"primary": id, "fallback": id | None}}."""
        with self._lock:
            self._routes = {cap: dict(r) for cap, r in routes.items()}

    def route(self, capability: str) -> BaseProvider:
        """Primary (keyed) provider if ready, else the first ready fallback, else NotConfigured."""
        with self._lock:
            r = self._routes.get(capability)
            insts = dict(self._instances)
        if r is None:
            raise NotConfigured(f"chưa có nguồn nào cho {capability}")
        for pid in (r.get("primary"), r.get("fallback")):
            if pid and pid in insts:
                return insts[pid]
        raise NotConfigured(f"chưa có nguồn khả dụng cho {capability}: hãy nhập key hoặc bật nguồn miễn phí")

    def schemas(self) -> list[ProviderSchema]:
        return [c.schema for c in self._classes.values()]

    def apply(self, configs: list[ProviderConfig]) -> None:
        by_id = {c.id: c for c in configs}
        instances: dict[str, BaseProvider] = {}
        states: dict[str, tuple[str, str]] = {}
        for pid, cls in self._classes.items():
            c = by_id.get(pid, ProviderConfig(pid, True, {}))
            if not c.enabled:
                states[pid] = ("disabled", f"nguồn {pid} đang tắt")
                continue
            inst = cls()
            try:
                inst.configure(c.config)
            except NotConfigured as e:
                states[pid] = ("needs_key", str(e))
                continue
            except ProviderError as e:
                states[pid] = ("error", str(e))
                continue
            instances[pid] = inst
            states[pid] = ("ready", "")
        with self._lock:
            self._instances, self._states = instances, states

    def state(self, pid: str) -> tuple[str, str]:
        with self._lock:
            return self._states.get(pid, ("error", "nguồn không tồn tại"))

    def get(self, pid: str) -> BaseProvider:
        with self._lock:
            inst = self._instances.get(pid)
            st = self._states.get(pid)
        if inst is not None:
            return inst
        if st is None:
            raise NotConfigured("nguồn không tồn tại")
        if st[0] == "needs_key":
            raise NotConfigured(f"nguồn {pid} chưa cấu hình: {st[1]}")
        raise NotConfigured(st[1] or f"nguồn {pid} không dùng được")

    def test(self, pid: str, cfg: dict[str, Any]) -> int:
        cls = self._classes.get(pid)
        if cls is None:
            raise ProviderError("nguồn không tồn tại")
        inst = cls()
        inst.configure(cfg)
        t0 = time.monotonic()
        inst.health()
        return int((time.monotonic() - t0) * 1000)
