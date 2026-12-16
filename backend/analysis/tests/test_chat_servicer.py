import json
from types import SimpleNamespace

import anthropic
import grpc
import httpx
import pytest

from app.agent import events
from app.agent.loop import TurnResult
from app.grpc.gen.alpham.v1 import chat_pb2, chat_pb2_grpc
from app.grpc_server import build_server
from app.llm.keypool import KeyPool, NoKeyAvailable, PoolKey

REQ = httpx.Request("GET", "https://api.anthropic.com/v1/models/x")


class FakeAgent:
    def __init__(self, behavior):
        self.behavior = behavior
        self.calls: list = []

    def run(self, cid, history, user_content, effort, emit, is_active):
        self.calls.append((cid, history, user_content, effort))
        return self.behavior(emit)


def start(settings, agent=None, client_factory=None, keys=None):
    pool = KeyPool()
    pool.replace(keys if keys is not None else [PoolKey("k1", "sk-ant-1", 1)])
    server = build_server(settings, port="127.0.0.1:0", pool=pool, agent=agent, client_factory=client_factory)
    port = server.add_insecure_port("127.0.0.1:0")
    server.start()
    return server, chat_pb2_grpc.ChatServiceStub(grpc.insecure_channel(f"127.0.0.1:{port}"))


def req():
    return chat_pb2.ChatStreamRequest(conversation_id="c1", history_json="[]",
                                      user_content_json=json.dumps([{"type": "text", "text": "hi"}]), effort="medium")


def test_chat_stream_relays_events_then_done(settings):
    def ok(emit):
        emit(events.token("Xin chào"))
        return TurnResult(turn_messages=[{"role": "assistant", "content": [{"type": "text", "text": "Xin chào"}]}],
                          usage={"input_tokens": 1}, key_id="k1", model="claude-opus-5-5", stop_reason="end_turn")

    agent = FakeAgent(ok)
    server, stub = start(settings, agent=agent)
    try:
        out = list(stub.ChatStream(req(), timeout=5))
        assert [e.WhichOneof("event") for e in out] == ["token", "done"]
        assert json.loads(out[1].done.turn_messages_json)[0]["role"] == "assistant"
        assert out[1].done.key_id == "k1" and json.loads(out[1].done.usage_json)["input_tokens"] == 1
        assert agent.calls[0][3] == "medium"
    finally:
        server.stop(None)


def test_chat_stream_no_keys_sends_notice_and_resource_exhausted(settings):
    def none(emit):
        raise NoKeyAvailable(None)

    server, stub = start(settings, agent=FakeAgent(none))
    try:
        got = []
        with pytest.raises(grpc.RpcError) as err:
            for e in stub.ChatStream(req(), timeout=5):
                got.append(e)  # noqa: PERF402 - must keep events received before the abort
        assert err.value.code() == grpc.StatusCode.RESOURCE_EXHAUSTED
        assert got and got[0].block.type == "notice" and json.loads(got[0].block.payload_json)["level"] == "limit"
    finally:
        server.stop(None)


def test_chat_stream_bad_json_is_invalid_argument(settings):
    server, stub = start(settings, agent=FakeAgent(lambda emit: None))
    try:
        with pytest.raises(grpc.RpcError) as err:
            list(stub.ChatStream(chat_pb2.ChatStreamRequest(conversation_id="c", history_json="{", user_content_json="[]"), timeout=5))
        assert err.value.code() == grpc.StatusCode.INVALID_ARGUMENT
    finally:
        server.stop(None)


class ModelsClient:
    def __init__(self, exc=None):
        self.exc = exc
        self.models = SimpleNamespace(retrieve=self.retrieve)
        self.messages = SimpleNamespace(create=self.create)

    def retrieve(self, model):
        if self.exc:
            raise self.exc
        return SimpleNamespace(id=model)

    def create(self, **kw):
        return SimpleNamespace(stop_reason="end_turn", model="claude-haiku-5-5",
                               content=[SimpleNamespace(type="text", text='"So sánh HPG và HSG"')],
                               usage=SimpleNamespace(input_tokens=5, output_tokens=3, cache_read_input_tokens=0,
                                                     cache_creation_input_tokens=0))


def test_test_llm_key_maps_errors_and_never_echoes_key(settings):
    auth = anthropic.AuthenticationError("bad", response=httpx.Response(401, request=REQ),
                                         body={"type": "error", "error": {"type": "authentication_error", "message": "x"}})
    for exc, want_ok, want_status in [(None, True, "ok"), (auth, False, "invalid"),
                                      (anthropic.APIConnectionError(request=REQ), False, "error")]:
        server, stub = start(settings, client_factory=lambda exc=exc, **_: ModelsClient(exc))
        try:
            res = stub.TestLLMKey(chat_pb2.TestLLMKeyRequest(api_key="sk-ant-secret-123"), timeout=5)
            assert (res.ok, res.status) == (want_ok, want_status)
            assert "sk-ant-secret-123" not in res.error
        finally:
            server.stop(None)


def test_suggest_title_strips_quotes(settings):
    server, stub = start(settings, client_factory=lambda **_: ModelsClient())
    try:
        res = stub.SuggestTitle(chat_pb2.SuggestTitleRequest(text="so sánh HPG HSG quý 3"), timeout=5)
        assert res.title == "So sánh HPG và HSG" and res.key_id == "k1" and res.model == "claude-haiku-5-5"
    finally:
        server.stop(None)
