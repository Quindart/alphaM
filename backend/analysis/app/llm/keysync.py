"""Keeps the KeyPool in sync with Go: initial load, Redis `integrations:changed`, periodic safety refresh."""

from __future__ import annotations

import json
import logging
import threading
from collections.abc import Callable
from typing import Any

import redis

from app.config import Settings
from app.llm.keypool import KeyPool, PoolKey

log = logging.getLogger(__name__)
CHANNEL = "integrations:changed"


class KeySync:
    def __init__(
        self,
        settings: Settings,
        pool: KeyPool,
        fetch: Callable[[], list[PoolKey]] | None = None,
        pubsub_factory: Callable[[], Any] | None = None,
    ) -> None:
        from app.grpc.client import fetch_llm_keys

        self._settings = settings
        self._pool = pool
        self._fetch = fetch or (lambda: fetch_llm_keys(settings))
        self._pubsub_factory = pubsub_factory or self._default_pubsub
        self._stop = threading.Event()
        self._threads: list[threading.Thread] = []
        self._pubsub: Any = None

    def _default_pubsub(self) -> Any:
        ps = redis.Redis.from_url(self._settings.redis_url).pubsub(ignore_subscribe_messages=True)
        ps.subscribe(CHANNEL)
        return ps

    def refresh(self) -> bool:
        try:
            keys = self._fetch()
        except Exception as e:  # noqa: BLE001 - api down or not ready: keep the current keys
            log.warning("llm key refresh failed: %s", type(e).__name__)
            return False
        self._pool.replace(keys)
        log.info("llm keys loaded: %d", len(keys))
        return True

    def handle_message(self, msg: dict) -> None:
        if msg.get("type") != "message":
            return
        try:
            data = json.loads(msg.get("data") or b"{}")
        except ValueError:
            return
        if isinstance(data, dict) and data.get("provider") == "anthropic":
            self.refresh()

    def _periodic(self) -> None:
        while not self._stop.wait(self._settings.key_refresh_seconds):
            self.refresh()

    def _listen(self) -> None:
        while not self._stop.is_set():
            try:
                self._pubsub = self._pubsub_factory()
                if self._pubsub is None:
                    return
                while not self._stop.is_set():
                    msg = self._pubsub.get_message(timeout=1.0)
                    if msg:
                        self.handle_message(msg)
            except Exception as e:  # noqa: BLE001 - redis restart: back off and resubscribe
                log.warning("redis subscribe failed: %s", type(e).__name__)
                self._stop.wait(5.0)

    def start(self) -> None:
        self.refresh()
        for target in (self._periodic, self._listen):
            t = threading.Thread(target=target, daemon=True, name=f"keysync-{target.__name__}")
            t.start()
            self._threads.append(t)

    def stop(self) -> None:
        self._stop.set()
        if self._pubsub is not None:
            try:
                self._pubsub.close()
            except Exception as e:  # noqa: BLE001 - best effort on shutdown
                log.debug("pubsub close failed: %s", type(e).__name__)
        for t in self._threads:
            t.join(timeout=2.0)
