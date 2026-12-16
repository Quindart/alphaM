"""Short-lived Redis cache for provider results; serves the last good value as stale when the source fails."""

from __future__ import annotations

import hashlib
import json
import logging
import time
from collections.abc import Callable
from datetime import UTC, datetime, timedelta
from typing import Any

from app.pipeline.values import Table
from app.providers.base import ProviderError

log = logging.getLogger(__name__)
VN = timedelta(hours=7)
STALE_KEEP_S = 7 * 24 * 3600


def _in_session(ts: float) -> bool:
    t = datetime.fromtimestamp(ts, UTC) + VN
    return t.weekday() < 5 and (9, 0) <= (t.hour, t.minute) <= (15, 0)


class SourceCache:
    def __init__(self, redis_client: Any | None, clock: Callable[[], float] = time.time) -> None:
        self._r = redis_client
        self._clock = clock

    def _key(self, parts: tuple) -> str:
        h = hashlib.sha1(json.dumps(parts, sort_keys=True, default=str).encode()).hexdigest()[:24]
        return f"pl:src:{parts[0]}:{h}"

    def get_or_load(self, parts: tuple, load: Callable[[], Table]) -> Table:
        if self._r is None:
            return load()
        key = self._key(parts)
        now = self._clock()
        cached: dict[str, Any] | None = None
        try:
            raw = self._r.get(key)
            cached = json.loads(raw) if raw else None
        except Exception as e:  # noqa: BLE001 - cache is optional
            log.warning("source cache read failed: %s", type(e).__name__)
        ttl = 15 if _in_session(now) else 600
        if cached and now - cached["at"] < ttl:
            return Table(**cached["t"])
        try:
            t = load()
        except ProviderError:
            if cached:
                return Table(**{**cached["t"], "stale": True})
            raise
        try:
            self._r.setex(key, STALE_KEEP_S, json.dumps({"at": now, "t": t.__dict__}, default=str))
        except Exception as e:  # noqa: BLE001
            log.warning("source cache write failed: %s", type(e).__name__)
        return t
