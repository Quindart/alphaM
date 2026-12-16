import json
import time
from concurrent import futures

import grpc

from app.grpc.client import fetch_provider_configs, register_providers
from app.grpc.gen.alpham.v1 import integrations_pb2, integrations_pb2_grpc
from app.providers import DEFAULT_PROVIDERS
from app.providers.registry import ProviderConfig, ProviderRegistry
from app.providers.sync import ProviderSync


class FakeGo(integrations_pb2_grpc.IntegrationServiceServicer):
    def __init__(self):
        self.registered = []
        self.tokens = []

    def RegisterProviders(self, request, context):
        self.tokens.append(dict(context.invocation_metadata()).get("x-internal-token"))
        self.registered = [(p.id, json.loads(p.fields_json)[0]["key"]) for p in request.providers]
        return integrations_pb2.RegisterProvidersResponse()

    def GetProviderConfigs(self, request, context):
        return integrations_pb2.GetProviderConfigsResponse(providers=[
            integrations_pb2.ProviderConfigMsg(id="vnstock", enabled=False, config_json="{}")])


def test_register_and_fetch_send_token(settings):
    fake = FakeGo()
    srv = grpc.server(futures.ThreadPoolExecutor(max_workers=2))
    integrations_pb2_grpc.add_IntegrationServiceServicer_to_server(fake, srv)
    port = srv.add_insecure_port("127.0.0.1:0")
    srv.start()
    try:
        s = settings.model_copy(update={"api_grpc_addr": f"127.0.0.1:{port}", "internal_grpc_token": "tok"})
        register_providers(s, [c.schema for c in DEFAULT_PROVIDERS])
        assert ("vnstock", "source") in fake.registered and fake.tokens == ["tok"]
        assert fetch_provider_configs(s) == [ProviderConfig("vnstock", False, {})]
    finally:
        srv.stop(None)


def test_sync_refresh_and_messages(settings):
    reg = ProviderRegistry(DEFAULT_PROVIDERS)
    calls = {"fetch": 0, "register": 0}

    def fetch():
        calls["fetch"] += 1
        return [ProviderConfig("vnstock", False, {})]

    def register():
        calls["register"] += 1

    sync = ProviderSync(settings, reg, fetch=fetch, register=register, pubsub_factory=lambda: None)
    assert sync.register() and sync.refresh()
    assert reg.state("vnstock")[0] == "disabled"
    sync.handle_message({"type": "message", "data": b'{"provider":"anthropic"}'})
    sync.handle_message({"type": "message", "data": b'{"provider":"rss"}'})
    assert calls["fetch"] == 2


def test_sync_start_retries_until_api_up(settings):
    reg = ProviderRegistry(DEFAULT_PROVIDERS)
    attempts = {"n": 0}

    def register():
        attempts["n"] += 1
        if attempts["n"] < 2:
            raise RuntimeError("api down")

    s = settings.model_copy(update={"key_refresh_seconds": 0.05})
    sync = ProviderSync(s, reg, fetch=list, register=register, pubsub_factory=lambda: None)
    sync.start()
    time.sleep(0.3)
    sync.stop()
    assert attempts["n"] >= 2 and reg.state("rss")[0] == "ready"


def test_defaults_apply_while_api_down(settings):
    reg = ProviderRegistry(DEFAULT_PROVIDERS)

    def register():
        raise RuntimeError("api down")

    s = settings.model_copy(update={"key_refresh_seconds": 0.05})
    sync = ProviderSync(s, reg, fetch=list, register=register, pubsub_factory=lambda: None)
    sync.start()
    time.sleep(0.3)
    try:
        assert reg.state("rss")[0] == "ready"
        assert sync._threads[0].is_alive()
    finally:
        sync.stop()
