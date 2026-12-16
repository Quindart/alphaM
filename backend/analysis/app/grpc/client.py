import json
import logging
from concurrent.futures import ThreadPoolExecutor

import grpc
from google.protobuf.timestamp_pb2 import Timestamp

from app.config import Settings
from app.grpc.gen.alpham.v1 import (
    common_pb2,
    integrations_pb2,
    integrations_pb2_grpc,
    llmkeys_pb2,
    llmkeys_pb2_grpc,
    marketdata_pb2_grpc,
)
from app.llm.keypool import PoolKey
from app.providers.base import ProviderSchema
from app.providers.registry import ProviderConfig


def ping_api(addr: str, message: str, timeout: float = 5.0) -> common_pb2.PingResponse:
    with grpc.insecure_channel(addr) as ch:
        stub = marketdata_pb2_grpc.MarketDataServiceStub(ch)
        return stub.Ping(
            common_pb2.PingRequest(message=message), timeout=timeout, metadata=(("x-caller", "analysis"),)
        )


def _internal_md(settings: Settings) -> tuple[tuple[str, str], ...]:
    return (("x-internal-token", settings.internal_grpc_token), ("x-caller", "analysis"))


def fetch_llm_keys(settings: Settings, timeout: float = 5.0) -> list[PoolKey]:
    with grpc.insecure_channel(settings.api_grpc_addr) as ch:
        stub = llmkeys_pb2_grpc.LLMKeyServiceStub(ch)
        resp = stub.GetLLMKeys(
            llmkeys_pb2.GetLLMKeysRequest(provider="anthropic"),
            timeout=timeout,
            metadata=_internal_md(settings),
        )
    return [
        PoolKey(
            id=k.id,
            api_key=k.api_key,
            priority=k.priority,
            status=k.status or "ok",
            cooldown_until=float(k.cooldown_until.seconds) if k.HasField("cooldown_until") else 0.0,
        )
        for k in resp.keys
    ]


def register_providers(settings: Settings, schemas: list[ProviderSchema], timeout: float = 5.0) -> None:
    req = integrations_pb2.RegisterProvidersRequest(providers=[
        integrations_pb2.ProviderSchemaMsg(id=s.id, label=s.label, category=s.category,
                                           capabilities=list(s.capabilities),
                                           fields_json=json.dumps(s.to_json()["fields"], ensure_ascii=False))
        for s in schemas])
    with grpc.insecure_channel(settings.api_grpc_addr) as ch:
        integrations_pb2_grpc.IntegrationServiceStub(ch).RegisterProviders(req, timeout=timeout,
                                                                           metadata=_internal_md(settings))


def fetch_provider_configs(settings: Settings, timeout: float = 5.0) -> list[ProviderConfig]:
    with grpc.insecure_channel(settings.api_grpc_addr) as ch:
        resp = integrations_pb2_grpc.IntegrationServiceStub(ch).GetProviderConfigs(
            integrations_pb2.GetProviderConfigsRequest(), timeout=timeout, metadata=_internal_md(settings))
    return [ProviderConfig(p.id, p.enabled, json.loads(p.config_json or "{}")) for p in resp.providers]


class StatusReporter:
    """Sends key status to Go off the request path (fire-and-forget, logged on failure)."""

    def __init__(self, settings: Settings) -> None:
        self._settings = settings
        self._channel = grpc.insecure_channel(settings.api_grpc_addr)
        self._stub = llmkeys_pb2_grpc.LLMKeyServiceStub(self._channel)
        self._pool = ThreadPoolExecutor(max_workers=2, thread_name_prefix="key-report")

    def __call__(self, key_id: str, status: str, until: float | None, error: str, used: bool) -> None:
        req = llmkeys_pb2.ReportKeyStatusRequest(key_id=key_id, status=status, error=error[:200], used=used)
        if until:
            ts = Timestamp()
            ts.FromSeconds(int(until))
            req.cooldown_until.CopyFrom(ts)
        self._pool.submit(self._send, req)

    def _send(self, req: llmkeys_pb2.ReportKeyStatusRequest) -> None:
        try:
            self._stub.ReportKeyStatus(req, timeout=5.0, metadata=_internal_md(self._settings))
        except grpc.RpcError as e:
            logging.getLogger(__name__).warning("report key status failed: %s", e.code())

    def close(self) -> None:
        self._pool.shutdown(wait=True)
        self._channel.close()
