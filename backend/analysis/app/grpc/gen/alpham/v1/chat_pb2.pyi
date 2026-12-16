from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Mapping as _Mapping
from typing import Any as _Any, ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class ChatStreamRequest(_message.Message):
    __slots__ = ("conversation_id", "history_json", "user_content_json", "effort")
    CONVERSATION_ID_FIELD_NUMBER: _ClassVar[int]
    HISTORY_JSON_FIELD_NUMBER: _ClassVar[int]
    USER_CONTENT_JSON_FIELD_NUMBER: _ClassVar[int]
    EFFORT_FIELD_NUMBER: _ClassVar[int]
    conversation_id: str
    history_json: str
    user_content_json: str
    effort: str
    def __init__(self, conversation_id: _Optional[str] = ..., history_json: _Optional[str] = ..., user_content_json: _Optional[str] = ..., effort: _Optional[str] = ...) -> None: ...

class ChatEvent(_message.Message):
    __slots__ = ("token", "tool_step", "block", "done")
    TOKEN_FIELD_NUMBER: _ClassVar[int]
    TOOL_STEP_FIELD_NUMBER: _ClassVar[int]
    BLOCK_FIELD_NUMBER: _ClassVar[int]
    DONE_FIELD_NUMBER: _ClassVar[int]
    token: TokenEvent
    tool_step: ToolStepEvent
    block: BlockEvent
    done: DoneEvent
    def __init__(self, token: _Optional[_Union[TokenEvent, _Mapping[_Any, _Any]]] = ..., tool_step: _Optional[_Union[ToolStepEvent, _Mapping[_Any, _Any]]] = ..., block: _Optional[_Union[BlockEvent, _Mapping[_Any, _Any]]] = ..., done: _Optional[_Union[DoneEvent, _Mapping[_Any, _Any]]] = ...) -> None: ...

class TokenEvent(_message.Message):
    __slots__ = ("text",)
    TEXT_FIELD_NUMBER: _ClassVar[int]
    text: str
    def __init__(self, text: _Optional[str] = ...) -> None: ...

class ToolStepEvent(_message.Message):
    __slots__ = ("id", "name", "label", "status", "ms")
    ID_FIELD_NUMBER: _ClassVar[int]
    NAME_FIELD_NUMBER: _ClassVar[int]
    LABEL_FIELD_NUMBER: _ClassVar[int]
    STATUS_FIELD_NUMBER: _ClassVar[int]
    MS_FIELD_NUMBER: _ClassVar[int]
    id: str
    name: str
    label: str
    status: str
    ms: int
    def __init__(self, id: _Optional[str] = ..., name: _Optional[str] = ..., label: _Optional[str] = ..., status: _Optional[str] = ..., ms: _Optional[int] = ...) -> None: ...

class BlockEvent(_message.Message):
    __slots__ = ("id", "type", "v", "payload_json")
    ID_FIELD_NUMBER: _ClassVar[int]
    TYPE_FIELD_NUMBER: _ClassVar[int]
    V_FIELD_NUMBER: _ClassVar[int]
    PAYLOAD_JSON_FIELD_NUMBER: _ClassVar[int]
    id: str
    type: str
    v: int
    payload_json: str
    def __init__(self, id: _Optional[str] = ..., type: _Optional[str] = ..., v: _Optional[int] = ..., payload_json: _Optional[str] = ...) -> None: ...

class DoneEvent(_message.Message):
    __slots__ = ("turn_messages_json", "usage_json", "key_id", "model", "stop_reason")
    TURN_MESSAGES_JSON_FIELD_NUMBER: _ClassVar[int]
    USAGE_JSON_FIELD_NUMBER: _ClassVar[int]
    KEY_ID_FIELD_NUMBER: _ClassVar[int]
    MODEL_FIELD_NUMBER: _ClassVar[int]
    STOP_REASON_FIELD_NUMBER: _ClassVar[int]
    turn_messages_json: str
    usage_json: str
    key_id: str
    model: str
    stop_reason: str
    def __init__(self, turn_messages_json: _Optional[str] = ..., usage_json: _Optional[str] = ..., key_id: _Optional[str] = ..., model: _Optional[str] = ..., stop_reason: _Optional[str] = ...) -> None: ...

class TestLLMKeyRequest(_message.Message):
    __slots__ = ("api_key",)
    API_KEY_FIELD_NUMBER: _ClassVar[int]
    api_key: str
    def __init__(self, api_key: _Optional[str] = ...) -> None: ...

class TestLLMKeyResponse(_message.Message):
    __slots__ = ("ok", "status", "error")
    OK_FIELD_NUMBER: _ClassVar[int]
    STATUS_FIELD_NUMBER: _ClassVar[int]
    ERROR_FIELD_NUMBER: _ClassVar[int]
    ok: bool
    status: str
    error: str
    def __init__(self, ok: _Optional[bool] = ..., status: _Optional[str] = ..., error: _Optional[str] = ...) -> None: ...

class SuggestTitleRequest(_message.Message):
    __slots__ = ("text",)
    TEXT_FIELD_NUMBER: _ClassVar[int]
    text: str
    def __init__(self, text: _Optional[str] = ...) -> None: ...

class SuggestTitleResponse(_message.Message):
    __slots__ = ("title", "key_id", "usage_json", "model")
    TITLE_FIELD_NUMBER: _ClassVar[int]
    KEY_ID_FIELD_NUMBER: _ClassVar[int]
    USAGE_JSON_FIELD_NUMBER: _ClassVar[int]
    MODEL_FIELD_NUMBER: _ClassVar[int]
    title: str
    key_id: str
    usage_json: str
    model: str
    def __init__(self, title: _Optional[str] = ..., key_id: _Optional[str] = ..., usage_json: _Optional[str] = ..., model: _Optional[str] = ...) -> None: ...
