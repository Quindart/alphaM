import time
from concurrent import futures

import grpc

from app.config import Settings
from app.grpc.client import StatusReporter, fetch_llm_keys
from app.grpc.gen.alpham.v1 import llmkeys_pb2, llmkeys_pb2_grpc
from app.llm.keypool import KeyPool, PoolKey
from app.llm.keysync import KeySync


class FakeKeys(llmkeys_pb2_grpc.LLMKeyServiceServicer):
    def __init__(self) -> None:
        self.reports: list = []
        self.tokens: list = []

    def GetLLMKeys(self, request, context):
        self.tokens.append(dict(context.invocation_metadata()).get("x-internal-token"))
        k = llmkeys_pb2.LLMKey(id="k1", api_key="sk-ant-xyz", priority=1, status="cooldown")
        k.cooldown_until.FromSeconds(2_000_000_000)
        return llmkeys_pb2.GetLLMKeysResponse(keys=[k])

    def ReportKeyStatus(self, request, context):
        self.reports.append((request.key_id, request.status, request.used))
        return llmkeys_pb2.ReportKeyStatusResponse()


def start_fake():
    fake = FakeKeys()
    srv = grpc.server(futures.ThreadPoolExecutor(max_workers=2))
    llmkeys_pb2_grpc.add_LLMKeyServiceServicer_to_server(fake, srv)
    port = srv.add_insecure_port("127.0.0.1:0")
    srv.start()
    return srv, fake, f"127.0.0.1:{port}"


def test_fetch_and_report_send_internal_token(settings: Settings):
    srv, fake, addr = start_fake()
    try:
        s = settings.model_copy(update={"api_grpc_addr": addr, "internal_grpc_token": "tok"})
        keys = fetch_llm_keys(s)
        assert [(k.id, k.api_key, k.status, k.cooldown_until) for k in keys] == [("k1", "sk-ant-xyz", "cooldown", 2_000_000_000)]
        assert fake.tokens == ["tok"]
        rep = StatusReporter(s)
        rep("k1", "invalid", None, "authentication_error", True)
        rep.close()
        assert fake.reports == [("k1", "invalid", True)]
    finally:
        srv.stop(None)


def test_keysync_refresh_and_message(settings: Settings):
    pool = KeyPool()
    calls = {"n": 0}

    def fetch():
        calls["n"] += 1
        return [PoolKey("k1", "sk-ant-1", 1)]

    ks = KeySync(settings, pool, fetch=fetch)
    assert ks.refresh() is True and pool.acquire().id == "k1"
    ks.handle_message({"type": "message", "data": b'{"provider":"anthropic"}'})
    ks.handle_message({"type": "message", "data": b'{"provider":"vnstock"}'})
    ks.handle_message({"type": "message", "data": b"not json"})
    assert calls["n"] == 2


def test_keysync_refresh_failure_keeps_old_keys(settings: Settings):
    pool = KeyPool()
    pool.replace([PoolKey("old", "sk-ant-old", 1)])

    def boom():
        raise RuntimeError("api down")

    assert KeySync(settings, pool, fetch=boom).refresh() is False
    assert pool.acquire().id == "old"


def test_keysync_start_stop_without_redis(settings: Settings):
    pool = KeyPool()
    ks = KeySync(settings.model_copy(update={"key_refresh_seconds": 0.05}), pool,
                 fetch=lambda: [PoolKey("k", "sk-ant-k", 1)], pubsub_factory=lambda: None)
    ks.start()
    time.sleep(0.15)
    ks.stop()
    assert pool.acquire().id == "k"
