import datetime

from google.protobuf import timestamp_pb2 as _timestamp_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import Any as _Any, ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class GetLLMKeysRequest(_message.Message):
    __slots__ = ("provider",)
    PROVIDER_FIELD_NUMBER: _ClassVar[int]
    provider: str
    def __init__(self, provider: _Optional[str] = ...) -> None: ...

class LLMKey(_message.Message):
    __slots__ = ("id", "api_key", "priority", "status", "cooldown_until")
    ID_FIELD_NUMBER: _ClassVar[int]
    API_KEY_FIELD_NUMBER: _ClassVar[int]
    PRIORITY_FIELD_NUMBER: _ClassVar[int]
    STATUS_FIELD_NUMBER: _ClassVar[int]
    COOLDOWN_UNTIL_FIELD_NUMBER: _ClassVar[int]
    id: str
    api_key: str
    priority: int
    status: str
    cooldown_until: _timestamp_pb2.Timestamp
    def __init__(self, id: _Optional[str] = ..., api_key: _Optional[str] = ..., priority: _Optional[int] = ..., status: _Optional[str] = ..., cooldown_until: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping[_Any, _Any]]] = ...) -> None: ...

class GetLLMKeysResponse(_message.Message):
    __slots__ = ("keys",)
    KEYS_FIELD_NUMBER: _ClassVar[int]
    keys: _containers.RepeatedCompositeFieldContainer[LLMKey]
    def __init__(self, keys: _Optional[_Iterable[_Union[LLMKey, _Mapping[_Any, _Any]]]] = ...) -> None: ...

class ReportKeyStatusRequest(_message.Message):
    __slots__ = ("key_id", "status", "cooldown_until", "error", "used")
    KEY_ID_FIELD_NUMBER: _ClassVar[int]
    STATUS_FIELD_NUMBER: _ClassVar[int]
    COOLDOWN_UNTIL_FIELD_NUMBER: _ClassVar[int]
    ERROR_FIELD_NUMBER: _ClassVar[int]
    USED_FIELD_NUMBER: _ClassVar[int]
    key_id: str
    status: str
    cooldown_until: _timestamp_pb2.Timestamp
    error: str
    used: bool
    def __init__(self, key_id: _Optional[str] = ..., status: _Optional[str] = ..., cooldown_until: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping[_Any, _Any]]] = ..., error: _Optional[str] = ..., used: _Optional[bool] = ...) -> None: ...

class ReportKeyStatusResponse(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...
