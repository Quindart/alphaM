import json
import logging
import queue
import threading
import time
from collections.abc import Callable, Iterator
from typing import Any

import anthropic
import grpc

from app.agent import events
from app.agent.loop import Cancelled, ChatAgent, dumps_usage
from app.config import Settings
from app.grpc.gen.alpham.v1 import chat_pb2, chat_pb2_grpc
from app.llm.errors import classify
from app.llm.keypool import KeyPool, NoKeyAvailable

log = logging.getLogger(__name__)
_END = object()
TITLE_SYSTEM = ("Đặt tiêu đề tiếng Việt ngắn gọn (tối đa 8 từ) cho cuộc hội thoại bắt đầu bằng tin nhắn của người dùng. "
                "Chỉ trả về tiêu đề, không dấu ngoặc kép, không giải thích.")


class ChatServicer(chat_pb2_grpc.ChatServiceServicer):
    def __init__(self, settings: Settings, pool: KeyPool, agent: Any = None,
                 client_factory: Callable[..., Any] = anthropic.Anthropic) -> None:
        self._s = settings
        self._pool = pool
        self._factory = client_factory
        self._agent = agent or ChatAgent(settings, pool, client_factory)

    def ChatStream(self, request: chat_pb2.ChatStreamRequest, context: grpc.ServicerContext) -> Iterator[chat_pb2.ChatEvent]:
        try:
            history = json.loads(request.history_json or "[]")
            user_content = json.loads(request.user_content_json or "[]")
            if not isinstance(history, list) or not isinstance(user_content, list) or not user_content:
                raise ValueError("expected JSON arrays")
        except ValueError:
            context.abort(grpc.StatusCode.INVALID_ARGUMENT, "history_json/user_content_json must be JSON arrays")
        effort = request.effort if request.effort in ("low", "medium") else "low"
        q: queue.Queue = queue.Queue()
        outcome: dict[str, Any] = {}

        def work() -> None:
            try:
                outcome["result"] = self._agent.run(request.conversation_id, history, user_content, effort,
                                                    q.put, context.is_active)
            except BaseException as e:  # noqa: BLE001 - surfaced to the stream below
                outcome["error"] = e
            finally:
                q.put(_END)

        threading.Thread(target=work, daemon=True, name="chat-turn").start()
        while (item := q.get()) is not _END:
            yield item
        err = outcome.get("error")
        if isinstance(err, Cancelled):
            return
        if isinstance(err, NoKeyAvailable):
            mins = max(1, round((err.retry_at - time.time()) / 60)) if err.retry_at else None
            text = f"AI tạm thời quá tải, thử lại sau ~{mins} phút." if mins else "Không có khóa AI nào dùng được (hết credit hoặc lỗi), hãy báo quản trị viên."
            yield events.notice("limit", text)
            context.abort(grpc.StatusCode.RESOURCE_EXHAUSTED, "no llm key available")
        if err is not None:
            log.error("chat turn failed: %s", type(err).__name__, exc_info=err)
            context.abort(grpc.StatusCode.INTERNAL, "chat failed")
        res = outcome["result"]
        yield chat_pb2.ChatEvent(done=chat_pb2.DoneEvent(
            turn_messages_json=json.dumps(res.turn_messages, ensure_ascii=False), usage_json=dumps_usage(res.usage),
            key_id=res.key_id, model=res.model, stop_reason=res.stop_reason))

    def TestLLMKey(self, request: chat_pb2.TestLLMKeyRequest, context: grpc.ServicerContext) -> chat_pb2.TestLLMKeyResponse:
        client = self._factory(api_key=request.api_key, max_retries=0, timeout=15.0)
        try:
            client.models.retrieve(self._s.chat_model)
            return chat_pb2.TestLLMKeyResponse(ok=True, status="ok")
        except anthropic.APIError as e:
            f = classify(e)
            if f.status == "transient":
                return chat_pb2.TestLLMKeyResponse(ok=False, status="error", error="Không kết nối được Anthropic")
            return chat_pb2.TestLLMKeyResponse(ok=False, status=f.status, error=f.error)

    def SuggestTitle(self, request: chat_pb2.SuggestTitleRequest, context: grpc.ServicerContext) -> chat_pb2.SuggestTitleResponse:
        try:
            key = self._pool.acquire(None)
        except NoKeyAvailable:
            context.abort(grpc.StatusCode.RESOURCE_EXHAUSTED, "no llm key available")
        client = self._factory(api_key=key.api_key, max_retries=1, timeout=30.0)
        try:
            resp = client.messages.create(model=self._s.title_model, max_tokens=1024, system=TITLE_SYSTEM,
                                          output_config={"effort": "low"},
                                          messages=[{"role": "user", "content": request.text[:2000]}])
        except anthropic.APIError as e:
            self._pool.mark_failed(key.id, classify(e))
            context.abort(grpc.StatusCode.UNAVAILABLE, "title failed")
        self._pool.mark_ok(key.id)
        if resp.stop_reason == "refusal":
            return chat_pb2.SuggestTitleResponse(key_id=key.id, model=resp.model)
        text = "".join(b.text for b in resp.content if b.type == "text").strip().strip('"“”\'').strip()
        usage = {k: int(getattr(resp.usage, k, 0) or 0) for k in ("input_tokens", "output_tokens",
                                                                   "cache_read_input_tokens", "cache_creation_input_tokens")}
        return chat_pb2.SuggestTitleResponse(title=text[:60], key_id=key.id, usage_json=json.dumps(usage), model=resp.model)
