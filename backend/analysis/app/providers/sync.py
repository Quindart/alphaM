"""Keeps provider configs in sync with Go: register schemas, load configs, react to `integrations:changed`."""

from __future__ import annotations

import json
import logging
import threading
from collections.abc import Callable
from typing import Any

import redis

from app.config import Settings
from app.providers.registry import ProviderConfig, ProviderRegistry

log = logging.getLogger(__name__)
CHANNEL = "integrations:changed"


class ProviderSync:
    def __init__(self, settings: Settings, registry: ProviderRegistry,
                 fetch: Callable[[], list[ProviderConfig]] | None = None,
                 register: Callable[[], None] | None = None,
                 pubsub_factory: Callable[[], Any] | None = None) -> None:
        from app.grpc.client import fetch_provider_configs, register_providers

        self._s = settings
        self._reg = registry
        self._fetch = fetch or (lambda: fetch_provider_configs(settings))
        self._register = register or (lambda: register_providers(settings, registry.schemas()))
        self._pubsub_factory = pubsub_factory or self._default_pubsub
        self._stop = threading.Event()
        self._threads: list[threading.Thread] = []

    def _default_pubsub(self) -> Any:
        ps = redis.Redis.from_url(self._s.redis_url).pubsub(ignore_subscribe_messages=True)
        ps.subscribe(CHANNEL)
        return ps

    def register(self) -> bool:
        try:
            self._register()
            return True
        except Exception as e:  # noqa: BLE001 - api not ready yet
            log.warning("provider register failed: %s", type(e).__name__)
            return False

    def refresh(self) -> bool:
        try:
            configs = self._fetch()
        except Exception as e:  # noqa: BLE001
            log.warning("provider config refresh failed: %s", type(e).__name__)
            return False
        self._reg.apply(configs)
        log.info("provider configs loaded: %d", len(configs))
        return True

    def handle_message(self, msg: dict) -> None:
        if msg.get("type") != "message":
            return
        try:
            data = json.loads(msg.get("data") or b"{}")
        except ValueError:
            return
        if isinstance(data, dict) and data.get("provider") not in (None, "anthropic"):
            self.refresh()

    def _bootstrap_and_periodic(self) -> None:
        self._reg.apply([])  # defaults first: free sources work while the api is down
        while not self._stop.is_set() and not self.register():
            self._stop.wait(min(self._s.key_refresh_seconds, 5.0))
        self.refresh()
        while not self._stop.wait(self._s.key_refresh_seconds):
            self.refresh()

    def _listen(self) -> None:
        while not self._stop.is_set():
            try:
                ps = self._pubsub_factory()
                if ps is None:
                    return
                while not self._stop.is_set():
                    msg = ps.get_message(timeout=1.0)
                    if msg:
                        self.handle_message(msg)
            except Exception as e:  # noqa: BLE001
                log.warning("redis subscribe failed: %s", type(e).__name__)
                self._stop.wait(5.0)

    def start(self) -> None:
        for fn, name in ((self._bootstrap_and_periodic, "provider-sync"), (self._listen, "provider-listen")):
            t = threading.Thread(target=fn, daemon=True, name=name)
            t.start()
            self._threads.append(t)

    def stop(self) -> None:
        self._stop.set()
        for t in self._threads:
            t.join(timeout=2.0)
