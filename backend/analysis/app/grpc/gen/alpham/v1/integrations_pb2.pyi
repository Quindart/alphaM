from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import Any as _Any, ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class ProviderSchemaMsg(_message.Message):
    __slots__ = ("id", "label", "category", "capabilities", "fields_json")
    ID_FIELD_NUMBER: _ClassVar[int]
    LABEL_FIELD_NUMBER: _ClassVar[int]
    CATEGORY_FIELD_NUMBER: _ClassVar[int]
    CAPABILITIES_FIELD_NUMBER: _ClassVar[int]
    FIELDS_JSON_FIELD_NUMBER: _ClassVar[int]
    id: str
    label: str
    category: str
    capabilities: _containers.RepeatedScalarFieldContainer[str]
    fields_json: str
    def __init__(self, id: _Optional[str] = ..., label: _Optional[str] = ..., category: _Optional[str] = ..., capabilities: _Optional[_Iterable[str]] = ..., fields_json: _Optional[str] = ...) -> None: ...

class RegisterProvidersRequest(_message.Message):
    __slots__ = ("providers",)
    PROVIDERS_FIELD_NUMBER: _ClassVar[int]
    providers: _containers.RepeatedCompositeFieldContainer[ProviderSchemaMsg]
    def __init__(self, providers: _Optional[_Iterable[_Union[ProviderSchemaMsg, _Mapping[_Any, _Any]]]] = ...) -> None: ...

class RegisterProvidersResponse(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class GetProviderConfigsRequest(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class ProviderConfigMsg(_message.Message):
    __slots__ = ("id", "enabled", "config_json")
    ID_FIELD_NUMBER: _ClassVar[int]
    ENABLED_FIELD_NUMBER: _ClassVar[int]
    CONFIG_JSON_FIELD_NUMBER: _ClassVar[int]
    id: str
    enabled: bool
    config_json: str
    def __init__(self, id: _Optional[str] = ..., enabled: _Optional[bool] = ..., config_json: _Optional[str] = ...) -> None: ...

class GetProviderConfigsResponse(_message.Message):
    __slots__ = ("providers",)
    PROVIDERS_FIELD_NUMBER: _ClassVar[int]
    providers: _containers.RepeatedCompositeFieldContainer[ProviderConfigMsg]
    def __init__(self, providers: _Optional[_Iterable[_Union[ProviderConfigMsg, _Mapping[_Any, _Any]]]] = ...) -> None: ...
