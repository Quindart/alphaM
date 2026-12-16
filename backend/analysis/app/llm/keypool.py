"""In-memory pool of Anthropic keys: priority order, per-conversation stickiness, cooldowns."""

from __future__ import annotations

import threading
import time
from collections.abc import Callable
from dataclasses import dataclass

Reporter = Callable[[str, str, float | None, str, bool], None]


@dataclass
class PoolKey:
    id: str
    api_key: str
    priority: int
    status: str = "ok"
    cooldown_until: float = 0.0

    def usable(self, now: float) -> bool:
        if self.status == "invalid":
            return False
        return not (self.status in ("cooldown", "quota_exhausted") and self.cooldown_until > now)


@dataclass(frozen=True)
class Failure:
    status: str  # cooldown | quota_exhausted | invalid | transient
    cooldown_s: float = 0.0
    error: str = ""


class NoKeyAvailable(Exception):
    def __init__(self, retry_at: float | None) -> None:
        super().__init__("no LLM key available")
        self.retry_at = retry_at


class KeyPool:
    QUOTA_RECHECK_S = 3600.0

    def __init__(self, reporter: Reporter | None = None, clock: Callable[[], float] = time.time) -> None:
        self._lock = threading.Lock()
        self._keys: list[PoolKey] = []
        self._sticky: dict[str, str] = {}
        self._reporter = reporter
        self._clock = clock

    def replace(self, keys: list[PoolKey]) -> None:
        with self._lock:
            self._keys = sorted(keys, key=lambda k: k.priority)
            ids = {k.id for k in self._keys}
            self._sticky = {c: k for c, k in self._sticky.items() if k in ids}

    def acquire(self, conversation_id: str | None = None) -> PoolKey:
        now = self._clock()
        with self._lock:
            if conversation_id and (kid := self._sticky.get(conversation_id)):
                for k in self._keys:
                    if k.id == kid and k.usable(now):
                        return k
            for k in self._keys:
                if k.usable(now):
                    if conversation_id:
                        self._sticky[conversation_id] = k.id
                    return k
            waits = [k.cooldown_until for k in self._keys if k.status in ("cooldown", "quota_exhausted")]
            raise NoKeyAvailable(min(waits) if waits else None)

    def mark_ok(self, key_id: str) -> None:
        with self._lock:
            for k in self._keys:
                if k.id == key_id:
                    k.status, k.cooldown_until = "ok", 0.0
        self._report(key_id, "ok", None, "", True)

    def mark_failed(self, key_id: str, failure: Failure) -> None:
        if failure.status == "transient":
            return
        now = self._clock()
        until: float | None = None
        with self._lock:
            for k in self._keys:
                if k.id != key_id:
                    continue
                k.status = failure.status
                if failure.status == "cooldown":
                    k.cooldown_until = now + max(failure.cooldown_s, 1.0)
                elif failure.status == "quota_exhausted":
                    k.cooldown_until = now + self.QUOTA_RECHECK_S
                else:
                    k.cooldown_until = 0.0
                until = k.cooldown_until or None
            self._sticky = {c: kid for c, kid in self._sticky.items() if kid != key_id}
        self._report(key_id, failure.status, until, failure.error, True)

    def _report(self, key_id: str, status: str, until: float | None, error: str, used: bool) -> None:
        if self._reporter is not None:
            self._reporter(key_id, status, until, error, used)
