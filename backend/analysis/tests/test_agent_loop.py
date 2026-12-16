from types import SimpleNamespace

import anthropic
import httpx
import pytest
from anthropic.types.beta import BetaMessage

from app.agent.loop import Cancelled, ChatAgent
from app.llm.keypool import KeyPool, NoKeyAvailable, PoolKey

REQ = httpx.Request("POST", "https://api.anthropic.com/v1/messages")


def msg(content, stop="end_turn"):
    return BetaMessage.model_validate({"id": "m", "type": "message", "role": "assistant", "model": "claude-opus-5-5",
                                       "content": content, "stop_reason": stop, "stop_sequence": None,
                                       "usage": {"input_tokens": 10, "output_tokens": 5, "cache_read_input_tokens": 3,
                                                 "cache_creation_input_tokens": 0}})


class FakeStream:
    def __init__(self, events, final, raise_before=None):
        self.events, self.final, self.raise_before = events, final, raise_before

    def __enter__(self):
        if self.raise_before:
            raise self.raise_before
        return self

    def __exit__(self, *a):
        return False

    def __iter__(self):
        return iter(self.events)

    def get_final_message(self):
        return self.final


class FakeClient:
    """Pops one scripted round per stream() call; records kwargs and the api_key used."""

    def __init__(self, script, log, api_key):
        self.script, self.log, self.api_key = script, log, api_key
        self.beta = SimpleNamespace(messages=SimpleNamespace(stream=self.stream))

    def stream(self, **kw):
        self.log.append((self.api_key, kw))
        return self.script.pop(0)


def agent(settings, script, keys=None):
    pool = KeyPool()
    pool.replace(keys if keys is not None else [PoolKey("k1", "sk-ant-1", 1), PoolKey("k2", "sk-ant-2", 2)])
    log: list = []
    a = ChatAgent(settings, pool, client_factory=lambda api_key, **_: FakeClient(script, log, api_key))
    return a, pool, log


def text_ev(t):
    return SimpleNamespace(type="text", text=t)


def tool_start(id, name):
    return SimpleNamespace(type="content_block_start", content_block=SimpleNamespace(type="tool_use", id=id, name=name))


def run(a, emitted, active=lambda: True):
    return a.run("conv1", [], [{"type": "text", "text": "hi"}], "low", emitted.append, active)


def test_text_only_turn(settings):
    a, _, log = agent(settings, [FakeStream([text_ev("Xin "), text_ev("chào")], msg([{"type": "text", "text": "Xin chào"}]))])
    emitted: list = []
    res = run(a, emitted)
    assert [e.token.text for e in emitted] == ["Xin ", "chào"]
    assert [m["role"] for m in res.turn_messages] == ["system", "assistant"]
    assert res.usage == {"input_tokens": 10, "output_tokens": 5, "cache_read_input_tokens": 3, "cache_creation_input_tokens": 0}
    kw = log[0][1]
    assert kw["model"] == "claude-opus-5-5" and kw["thinking"] == {"type": "adaptive"}
    assert kw["output_config"] == {"effort": "low"} and kw["fallbacks"] == "default"
    assert "temperature" not in kw and "tool_choice" not in kw
    assert kw["messages"][-1]["role"] == "system" and kw["messages"][-2]["role"] == "user"


def test_tool_rounds_emit_steps_and_blocks(settings):
    r1 = FakeStream([tool_start("tu1", "calculator")], msg([{"type": "tool_use", "id": "tu1", "name": "calculator",
        "input": {"items": [{"label": "A", "expr": "1+1"}]}}], stop="tool_use"))
    r2 = FakeStream([tool_start("tu2", "show_chart")], msg([{"type": "tool_use", "id": "tu2", "name": "show_chart",
        "input": {"kind": "bar", "title": "T", "source_ref": "tu1", "x": "label", "y": ["value"]}}], stop="tool_use"))
    r3 = FakeStream([text_ev("Xong")], msg([{"type": "text", "text": "Xong"}]))
    a, _, _ = agent(settings, [r1, r2, r3])
    emitted: list = []
    res = run(a, emitted)
    kinds = [e.WhichOneof("event") for e in emitted]
    assert kinds == ["tool_step", "tool_step", "tool_step", "tool_step", "block", "token"]
    assert [e.tool_step.status for e in emitted if e.WhichOneof("event") == "tool_step"] == ["running", "done", "running", "done"]
    assert emitted[4].block.type == "chart"
    assert [m["role"] for m in res.turn_messages] == ["system", "assistant", "user", "assistant", "user", "assistant"]
    assert res.turn_messages[2]["content"][0]["type"] == "tool_result"
    assert res.usage["input_tokens"] == 30


def test_key_failover_before_any_event(settings):
    rl = anthropic.RateLimitError("rl", response=httpx.Response(429, headers={"retry-after": "9"}, request=REQ),
                                  body={"type": "error", "error": {"type": "rate_limit_error", "message": "x"}})
    script = [FakeStream([], None, raise_before=rl), FakeStream([text_ev("ok")], msg([{"type": "text", "text": "ok"}]))]
    a, pool, log = agent(settings, script)
    res = run(a, [])
    assert [k for k, _ in log] == ["sk-ant-1", "sk-ant-2"] and res.key_id == "k2"
    assert pool.acquire("other").id == "k2"  # k1 cooling down


class FailingAfterEvent(FakeStream):
    def __iter__(self):
        yield text_ev("một phần")
        raise anthropic.APIStatusError("boom", response=httpx.Response(200, request=REQ),
                                       body={"type": "error", "error": {"type": "overloaded_error", "message": "x"}})


def test_error_after_emission_is_not_retried(settings):
    a, _, log = agent(settings, [FailingAfterEvent([], None), FakeStream([], None)])
    with pytest.raises(anthropic.APIStatusError):
        run(a, [])
    assert len(log) == 1


def test_refusal_emits_notice(settings):
    a, _, _ = agent(settings, [FakeStream([], msg([], stop="refusal"))])
    emitted: list = []
    res = run(a, emitted)
    assert emitted[-1].block.type == "notice" and res.stop_reason == "refusal"
    assert res.turn_messages[-1]["role"] == "assistant" and res.turn_messages[-1]["content"]


def test_max_rounds_appends_closing_assistant(settings):
    s = settings.model_copy(update={"chat_max_rounds": 1})
    r1 = FakeStream([], msg([{"type": "tool_use", "id": "tu1", "name": "calculator",
                              "input": {"items": [{"label": "A", "expr": "2"}]}}], stop="tool_use"))
    a, _, _ = agent(s, [r1])
    res = run(a, [])
    assert [m["role"] for m in res.turn_messages] == ["system", "assistant", "user", "assistant"]


def test_no_keys_and_cancel(settings):
    a, _, _ = agent(settings, [], keys=[])
    with pytest.raises(NoKeyAvailable):
        run(a, [])
    a, _, _ = agent(settings, [FakeStream([text_ev("x")], msg([{"type": "text", "text": "x"}]))])
    with pytest.raises(Cancelled):
        run(a, [], active=lambda: False)
