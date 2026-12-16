from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import Any as _Any, ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class ListNodeTypesRequest(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class ListNodeTypesResponse(_message.Message):
    __slots__ = ("catalog_json",)
    CATALOG_JSON_FIELD_NUMBER: _ClassVar[int]
    catalog_json: str
    def __init__(self, catalog_json: _Optional[str] = ...) -> None: ...

class ValidatePipelineRequest(_message.Message):
    __slots__ = ("graph_json",)
    GRAPH_JSON_FIELD_NUMBER: _ClassVar[int]
    graph_json: str
    def __init__(self, graph_json: _Optional[str] = ...) -> None: ...

class GraphError(_message.Message):
    __slots__ = ("node_id", "port", "message")
    NODE_ID_FIELD_NUMBER: _ClassVar[int]
    PORT_FIELD_NUMBER: _ClassVar[int]
    MESSAGE_FIELD_NUMBER: _ClassVar[int]
    node_id: str
    port: str
    message: str
    def __init__(self, node_id: _Optional[str] = ..., port: _Optional[str] = ..., message: _Optional[str] = ...) -> None: ...

class ValidatePipelineResponse(_message.Message):
    __slots__ = ("ok", "errors")
    OK_FIELD_NUMBER: _ClassVar[int]
    ERRORS_FIELD_NUMBER: _ClassVar[int]
    ok: bool
    errors: _containers.RepeatedCompositeFieldContainer[GraphError]
    def __init__(self, ok: _Optional[bool] = ..., errors: _Optional[_Iterable[_Union[GraphError, _Mapping[_Any, _Any]]]] = ...) -> None: ...

class RunPipelineRequest(_message.Message):
    __slots__ = ("graph_json", "params_json", "trigger", "conversation_id")
    GRAPH_JSON_FIELD_NUMBER: _ClassVar[int]
    PARAMS_JSON_FIELD_NUMBER: _ClassVar[int]
    TRIGGER_FIELD_NUMBER: _ClassVar[int]
    CONVERSATION_ID_FIELD_NUMBER: _ClassVar[int]
    graph_json: str
    params_json: str
    trigger: str
    conversation_id: str
    def __init__(self, graph_json: _Optional[str] = ..., params_json: _Optional[str] = ..., trigger: _Optional[str] = ..., conversation_id: _Optional[str] = ...) -> None: ...

class PipelineEvent(_message.Message):
    __slots__ = ("node_started", "node_finished", "output", "done", "invalid")
    NODE_STARTED_FIELD_NUMBER: _ClassVar[int]
    NODE_FINISHED_FIELD_NUMBER: _ClassVar[int]
    OUTPUT_FIELD_NUMBER: _ClassVar[int]
    DONE_FIELD_NUMBER: _ClassVar[int]
    INVALID_FIELD_NUMBER: _ClassVar[int]
    node_started: NodeStartedEvent
    node_finished: NodeFinishedEvent
    output: PipelineOutputEvent
    done: PipelineDoneEvent
    invalid: PipelineInvalidEvent
    def __init__(self, node_started: _Optional[_Union[NodeStartedEvent, _Mapping[_Any, _Any]]] = ..., node_finished: _Optional[_Union[NodeFinishedEvent, _Mapping[_Any, _Any]]] = ..., output: _Optional[_Union[PipelineOutputEvent, _Mapping[_Any, _Any]]] = ..., done: _Optional[_Union[PipelineDoneEvent, _Mapping[_Any, _Any]]] = ..., invalid: _Optional[_Union[PipelineInvalidEvent, _Mapping[_Any, _Any]]] = ...) -> None: ...

class NodeStartedEvent(_message.Message):
    __slots__ = ("node_id",)
    NODE_ID_FIELD_NUMBER: _ClassVar[int]
    node_id: str
    def __init__(self, node_id: _Optional[str] = ...) -> None: ...

class NodeFinishedEvent(_message.Message):
    __slots__ = ("node_id", "status", "ms", "rows", "preview_json", "error")
    NODE_ID_FIELD_NUMBER: _ClassVar[int]
    STATUS_FIELD_NUMBER: _ClassVar[int]
    MS_FIELD_NUMBER: _ClassVar[int]
    ROWS_FIELD_NUMBER: _ClassVar[int]
    PREVIEW_JSON_FIELD_NUMBER: _ClassVar[int]
    ERROR_FIELD_NUMBER: _ClassVar[int]
    node_id: str
    status: str
    ms: int
    rows: int
    preview_json: str
    error: str
    def __init__(self, node_id: _Optional[str] = ..., status: _Optional[str] = ..., ms: _Optional[int] = ..., rows: _Optional[int] = ..., preview_json: _Optional[str] = ..., error: _Optional[str] = ...) -> None: ...

class PipelineOutputEvent(_message.Message):
    __slots__ = ("node_id", "block_json")
    NODE_ID_FIELD_NUMBER: _ClassVar[int]
    BLOCK_JSON_FIELD_NUMBER: _ClassVar[int]
    node_id: str
    block_json: str
    def __init__(self, node_id: _Optional[str] = ..., block_json: _Optional[str] = ...) -> None: ...

class PipelineDoneEvent(_message.Message):
    __slots__ = ("status", "nodes_json")
    STATUS_FIELD_NUMBER: _ClassVar[int]
    NODES_JSON_FIELD_NUMBER: _ClassVar[int]
    status: str
    nodes_json: str
    def __init__(self, status: _Optional[str] = ..., nodes_json: _Optional[str] = ...) -> None: ...

class PipelineInvalidEvent(_message.Message):
    __slots__ = ("errors",)
    ERRORS_FIELD_NUMBER: _ClassVar[int]
    errors: _containers.RepeatedCompositeFieldContainer[GraphError]
    def __init__(self, errors: _Optional[_Iterable[_Union[GraphError, _Mapping[_Any, _Any]]]] = ...) -> None: ...

class TestProviderRequest(_message.Message):
    __slots__ = ("provider_id", "config_json")
    PROVIDER_ID_FIELD_NUMBER: _ClassVar[int]
    CONFIG_JSON_FIELD_NUMBER: _ClassVar[int]
    provider_id: str
    config_json: str
    def __init__(self, provider_id: _Optional[str] = ..., config_json: _Optional[str] = ...) -> None: ...

class TestProviderResponse(_message.Message):
    __slots__ = ("ok", "latency_ms", "error")
    OK_FIELD_NUMBER: _ClassVar[int]
    LATENCY_MS_FIELD_NUMBER: _ClassVar[int]
    ERROR_FIELD_NUMBER: _ClassVar[int]
    ok: bool
    latency_ms: int
    error: str
    def __init__(self, ok: _Optional[bool] = ..., latency_ms: _Optional[int] = ..., error: _Optional[str] = ...) -> None: ...
