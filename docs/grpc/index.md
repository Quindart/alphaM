# Protocol Documentation
<a name="top"></a>

## Table of Contents

- [alpham/v1/common.proto](#alpham_v1_common-proto)
    - [PingRequest](#alpham-v1-PingRequest)
    - [PingResponse](#alpham-v1-PingResponse)
  
- [alpham/v1/analysis.proto](#alpham_v1_analysis-proto)
    - [StreamDemoChunk](#alpham-v1-StreamDemoChunk)
    - [StreamDemoRequest](#alpham-v1-StreamDemoRequest)
  
    - [AnalysisService](#alpham-v1-AnalysisService)
  
- [alpham/v1/chat.proto](#alpham_v1_chat-proto)
    - [BlockEvent](#alpham-v1-BlockEvent)
    - [ChatEvent](#alpham-v1-ChatEvent)
    - [ChatStreamRequest](#alpham-v1-ChatStreamRequest)
    - [DoneEvent](#alpham-v1-DoneEvent)
    - [SuggestTitleRequest](#alpham-v1-SuggestTitleRequest)
    - [SuggestTitleResponse](#alpham-v1-SuggestTitleResponse)
    - [TestLLMKeyRequest](#alpham-v1-TestLLMKeyRequest)
    - [TestLLMKeyResponse](#alpham-v1-TestLLMKeyResponse)
    - [TokenEvent](#alpham-v1-TokenEvent)
    - [ToolStepEvent](#alpham-v1-ToolStepEvent)
  
    - [ChatService](#alpham-v1-ChatService)
  
- [alpham/v1/llmkeys.proto](#alpham_v1_llmkeys-proto)
    - [GetLLMKeysRequest](#alpham-v1-GetLLMKeysRequest)
    - [GetLLMKeysResponse](#alpham-v1-GetLLMKeysResponse)
    - [LLMKey](#alpham-v1-LLMKey)
    - [ReportKeyStatusRequest](#alpham-v1-ReportKeyStatusRequest)
    - [ReportKeyStatusResponse](#alpham-v1-ReportKeyStatusResponse)
  
    - [LLMKeyService](#alpham-v1-LLMKeyService)
  
- [alpham/v1/marketdata.proto](#alpham_v1_marketdata-proto)
    - [MarketDataService](#alpham-v1-MarketDataService)
  
- [Scalar Value Types](#scalar-value-types)



<a name="alpham_v1_common-proto"></a>
<p align="right"><a href="#top">Top</a></p>

## alpham/v1/common.proto



<a name="alpham-v1-PingRequest"></a>

### PingRequest



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| message | [string](#string) |  |  |






<a name="alpham-v1-PingResponse"></a>

### PingResponse



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| message | [string](#string) |  |  |
| service | [string](#string) |  |  |
| server_time | [google.protobuf.Timestamp](#google-protobuf-Timestamp) |  |  |





 

 

 

 



<a name="alpham_v1_analysis-proto"></a>
<p align="right"><a href="#top">Top</a></p>

## alpham/v1/analysis.proto



<a name="alpham-v1-StreamDemoChunk"></a>

### StreamDemoChunk



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| text | [string](#string) |  |  |
| done | [bool](#bool) |  |  |






<a name="alpham-v1-StreamDemoRequest"></a>

### StreamDemoRequest



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| prompt | [string](#string) |  |  |





 

 

 


<a name="alpham-v1-AnalysisService"></a>

### AnalysisService


| Method Name | Request Type | Response Type | Description |
| ----------- | ------------ | ------------- | ------------|
| Ping | [PingRequest](#alpham-v1-PingRequest) | [PingResponse](#alpham-v1-PingResponse) |  |
| StreamDemo | [StreamDemoRequest](#alpham-v1-StreamDemoRequest) | [StreamDemoChunk](#alpham-v1-StreamDemoChunk) stream |  |

 



<a name="alpham_v1_chat-proto"></a>
<p align="right"><a href="#top">Top</a></p>

## alpham/v1/chat.proto



<a name="alpham-v1-BlockEvent"></a>

### BlockEvent



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | [string](#string) |  |  |
| type | [string](#string) |  | chart | table | notice | ... |
| v | [int32](#int32) |  |  |
| payload_json | [string](#string) |  |  |






<a name="alpham-v1-ChatEvent"></a>

### ChatEvent



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| token | [TokenEvent](#alpham-v1-TokenEvent) |  |  |
| tool_step | [ToolStepEvent](#alpham-v1-ToolStepEvent) |  |  |
| block | [BlockEvent](#alpham-v1-BlockEvent) |  |  |
| done | [DoneEvent](#alpham-v1-DoneEvent) |  |  |






<a name="alpham-v1-ChatStreamRequest"></a>

### ChatStreamRequest



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| conversation_id | [string](#string) |  |  |
| history_json | [string](#string) |  | JSON array of prior Anthropic messages ({role, content}); replayed unchanged. |
| user_content_json | [string](#string) |  | JSON array of the new user message&#39;s content blocks (image/document blocks first, text last). |
| effort | [string](#string) |  | &#34;low&#34; | &#34;medium&#34; |






<a name="alpham-v1-DoneEvent"></a>

### DoneEvent



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| turn_messages_json | [string](#string) |  | JSON array of the Anthropic messages this turn appended after the user message. |
| usage_json | [string](#string) |  | {&#34;input_tokens&#34;,&#34;output_tokens&#34;,&#34;cache_read_input_tokens&#34;,&#34;cache_creation_input_tokens&#34;} |
| key_id | [string](#string) |  |  |
| model | [string](#string) |  |  |
| stop_reason | [string](#string) |  |  |






<a name="alpham-v1-SuggestTitleRequest"></a>

### SuggestTitleRequest



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| text | [string](#string) |  |  |






<a name="alpham-v1-SuggestTitleResponse"></a>

### SuggestTitleResponse



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| title | [string](#string) |  |  |
| key_id | [string](#string) |  |  |
| usage_json | [string](#string) |  |  |
| model | [string](#string) |  |  |






<a name="alpham-v1-TestLLMKeyRequest"></a>

### TestLLMKeyRequest



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| api_key | [string](#string) |  |  |






<a name="alpham-v1-TestLLMKeyResponse"></a>

### TestLLMKeyResponse



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| ok | [bool](#bool) |  |  |
| status | [string](#string) |  | ok | invalid | quota_exhausted | cooldown | error |
| error | [string](#string) |  |  |






<a name="alpham-v1-TokenEvent"></a>

### TokenEvent



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| text | [string](#string) |  |  |






<a name="alpham-v1-ToolStepEvent"></a>

### ToolStepEvent



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | [string](#string) |  |  |
| name | [string](#string) |  |  |
| label | [string](#string) |  |  |
| status | [string](#string) |  | running | done | error |
| ms | [int32](#int32) |  |  |





 

 

 


<a name="alpham-v1-ChatService"></a>

### ChatService
Implemented by analysis (Python). The Go api is the only caller.

| Method Name | Request Type | Response Type | Description |
| ----------- | ------------ | ------------- | ------------|
| ChatStream | [ChatStreamRequest](#alpham-v1-ChatStreamRequest) | [ChatEvent](#alpham-v1-ChatEvent) stream |  |
| TestLLMKey | [TestLLMKeyRequest](#alpham-v1-TestLLMKeyRequest) | [TestLLMKeyResponse](#alpham-v1-TestLLMKeyResponse) |  |
| SuggestTitle | [SuggestTitleRequest](#alpham-v1-SuggestTitleRequest) | [SuggestTitleResponse](#alpham-v1-SuggestTitleResponse) |  |

 



<a name="alpham_v1_llmkeys-proto"></a>
<p align="right"><a href="#top">Top</a></p>

## alpham/v1/llmkeys.proto



<a name="alpham-v1-GetLLMKeysRequest"></a>

### GetLLMKeysRequest



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| provider | [string](#string) |  |  |






<a name="alpham-v1-GetLLMKeysResponse"></a>

### GetLLMKeysResponse



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| keys | [LLMKey](#alpham-v1-LLMKey) | repeated |  |






<a name="alpham-v1-LLMKey"></a>

### LLMKey



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | [string](#string) |  |  |
| api_key | [string](#string) |  |  |
| priority | [int32](#int32) |  |  |
| status | [string](#string) |  |  |
| cooldown_until | [google.protobuf.Timestamp](#google-protobuf-Timestamp) |  |  |






<a name="alpham-v1-ReportKeyStatusRequest"></a>

### ReportKeyStatusRequest



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| key_id | [string](#string) |  |  |
| status | [string](#string) |  | ok | cooldown | quota_exhausted | invalid |
| cooldown_until | [google.protobuf.Timestamp](#google-protobuf-Timestamp) |  |  |
| error | [string](#string) |  |  |
| used | [bool](#bool) |  |  |






<a name="alpham-v1-ReportKeyStatusResponse"></a>

### ReportKeyStatusResponse






 

 

 


<a name="alpham-v1-LLMKeyService"></a>

### LLMKeyService
Implemented by the Go api for analysis only. Calls must carry x-internal-token.

| Method Name | Request Type | Response Type | Description |
| ----------- | ------------ | ------------- | ------------|
| GetLLMKeys | [GetLLMKeysRequest](#alpham-v1-GetLLMKeysRequest) | [GetLLMKeysResponse](#alpham-v1-GetLLMKeysResponse) |  |
| ReportKeyStatus | [ReportKeyStatusRequest](#alpham-v1-ReportKeyStatusRequest) | [ReportKeyStatusResponse](#alpham-v1-ReportKeyStatusResponse) |  |

 



<a name="alpham_v1_marketdata-proto"></a>
<p align="right"><a href="#top">Top</a></p>

## alpham/v1/marketdata.proto


 

 

 


<a name="alpham-v1-MarketDataService"></a>

### MarketDataService


| Method Name | Request Type | Response Type | Description |
| ----------- | ------------ | ------------- | ------------|
| Ping | [PingRequest](#alpham-v1-PingRequest) | [PingResponse](#alpham-v1-PingResponse) |  |

 



## Scalar Value Types

| .proto Type | Notes | C++ | Java | Python | Go | C# | PHP | Ruby |
| ----------- | ----- | --- | ---- | ------ | -- | -- | --- | ---- |
| <a name="double" /> double |  | double | double | float | float64 | double | float | Float |
| <a name="float" /> float |  | float | float | float | float32 | float | float | Float |
| <a name="int32" /> int32 | Uses variable-length encoding. Inefficient for encoding negative numbers – if your field is likely to have negative values, use sint32 instead. | int32 | int | int | int32 | int | integer | Bignum or Fixnum (as required) |
| <a name="int64" /> int64 | Uses variable-length encoding. Inefficient for encoding negative numbers – if your field is likely to have negative values, use sint64 instead. | int64 | long | int/long | int64 | long | integer/string | Bignum |
| <a name="uint32" /> uint32 | Uses variable-length encoding. | uint32 | int | int/long | uint32 | uint | integer | Bignum or Fixnum (as required) |
| <a name="uint64" /> uint64 | Uses variable-length encoding. | uint64 | long | int/long | uint64 | ulong | integer/string | Bignum or Fixnum (as required) |
| <a name="sint32" /> sint32 | Uses variable-length encoding. Signed int value. These more efficiently encode negative numbers than regular int32s. | int32 | int | int | int32 | int | integer | Bignum or Fixnum (as required) |
| <a name="sint64" /> sint64 | Uses variable-length encoding. Signed int value. These more efficiently encode negative numbers than regular int64s. | int64 | long | int/long | int64 | long | integer/string | Bignum |
| <a name="fixed32" /> fixed32 | Always four bytes. More efficient than uint32 if values are often greater than 2^28. | uint32 | int | int | uint32 | uint | integer | Bignum or Fixnum (as required) |
| <a name="fixed64" /> fixed64 | Always eight bytes. More efficient than uint64 if values are often greater than 2^56. | uint64 | long | int/long | uint64 | ulong | integer/string | Bignum |
| <a name="sfixed32" /> sfixed32 | Always four bytes. | int32 | int | int | int32 | int | integer | Bignum or Fixnum (as required) |
| <a name="sfixed64" /> sfixed64 | Always eight bytes. | int64 | long | int/long | int64 | long | integer/string | Bignum |
| <a name="bool" /> bool |  | bool | boolean | boolean | bool | bool | boolean | TrueClass/FalseClass |
| <a name="string" /> string | A string must always contain UTF-8 encoded or 7-bit ASCII text. | string | String | str/unicode | string | string | string | String (UTF-8) |
| <a name="bytes" /> bytes | May contain any arbitrary sequence of bytes. | string | ByteString | str | []byte | ByteString | string | String (ASCII-8BIT) |

