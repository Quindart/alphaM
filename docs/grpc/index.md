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
  
- [alpham/v1/integrations.proto](#alpham_v1_integrations-proto)
    - [GetProviderConfigsRequest](#alpham-v1-GetProviderConfigsRequest)
    - [GetProviderConfigsResponse](#alpham-v1-GetProviderConfigsResponse)
    - [ProviderConfigMsg](#alpham-v1-ProviderConfigMsg)
    - [ProviderSchemaMsg](#alpham-v1-ProviderSchemaMsg)
    - [RegisterProvidersRequest](#alpham-v1-RegisterProvidersRequest)
    - [RegisterProvidersResponse](#alpham-v1-RegisterProvidersResponse)
  
    - [IntegrationService](#alpham-v1-IntegrationService)
  
- [alpham/v1/llmkeys.proto](#alpham_v1_llmkeys-proto)
    - [GetLLMKeysRequest](#alpham-v1-GetLLMKeysRequest)
    - [GetLLMKeysResponse](#alpham-v1-GetLLMKeysResponse)
    - [LLMKey](#alpham-v1-LLMKey)
    - [ReportKeyStatusRequest](#alpham-v1-ReportKeyStatusRequest)
    - [ReportKeyStatusResponse](#alpham-v1-ReportKeyStatusResponse)
  
    - [LLMKeyService](#alpham-v1-LLMKeyService)
  
- [alpham/v1/marketdata.proto](#alpham_v1_marketdata-proto)
    - [MarketDataService](#alpham-v1-MarketDataService)
  
- [alpham/v1/pipeline.proto](#alpham_v1_pipeline-proto)
    - [GraphError](#alpham-v1-GraphError)
    - [ListNodeTypesRequest](#alpham-v1-ListNodeTypesRequest)
    - [ListNodeTypesResponse](#alpham-v1-ListNodeTypesResponse)
    - [NodeFinishedEvent](#alpham-v1-NodeFinishedEvent)
    - [NodeStartedEvent](#alpham-v1-NodeStartedEvent)
    - [PipelineDoneEvent](#alpham-v1-PipelineDoneEvent)
    - [PipelineEvent](#alpham-v1-PipelineEvent)
    - [PipelineInvalidEvent](#alpham-v1-PipelineInvalidEvent)
    - [PipelineOutputEvent](#alpham-v1-PipelineOutputEvent)
    - [RunPipelineRequest](#alpham-v1-RunPipelineRequest)
    - [TestProviderRequest](#alpham-v1-TestProviderRequest)
    - [TestProviderResponse](#alpham-v1-TestProviderResponse)
    - [ValidatePipelineRequest](#alpham-v1-ValidatePipelineRequest)
    - [ValidatePipelineResponse](#alpham-v1-ValidatePipelineResponse)
  
    - [PipelineService](#alpham-v1-PipelineService)
  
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

 



<a name="alpham_v1_integrations-proto"></a>
<p align="right"><a href="#top">Top</a></p>

## alpham/v1/integrations.proto



<a name="alpham-v1-GetProviderConfigsRequest"></a>

### GetProviderConfigsRequest







<a name="alpham-v1-GetProviderConfigsResponse"></a>

### GetProviderConfigsResponse



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| providers | [ProviderConfigMsg](#alpham-v1-ProviderConfigMsg) | repeated |  |






<a name="alpham-v1-ProviderConfigMsg"></a>

### ProviderConfigMsg



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | [string](#string) |  |  |
| enabled | [bool](#bool) |  |  |
| config_json | [string](#string) |  | decrypted: plain fields &#43; secrets |






<a name="alpham-v1-ProviderSchemaMsg"></a>

### ProviderSchemaMsg



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | [string](#string) |  |  |
| label | [string](#string) |  |  |
| category | [string](#string) |  |  |
| capabilities | [string](#string) | repeated |  |
| fields_json | [string](#string) |  | JSON array of {key, label, type, required, help?, default?, options?} |






<a name="alpham-v1-RegisterProvidersRequest"></a>

### RegisterProvidersRequest



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| providers | [ProviderSchemaMsg](#alpham-v1-ProviderSchemaMsg) | repeated |  |






<a name="alpham-v1-RegisterProvidersResponse"></a>

### RegisterProvidersResponse






 

 

 


<a name="alpham-v1-IntegrationService"></a>

### IntegrationService
Implemented by the Go api for analysis only. Calls must carry x-internal-token.

| Method Name | Request Type | Response Type | Description |
| ----------- | ------------ | ------------- | ------------|
| RegisterProviders | [RegisterProvidersRequest](#alpham-v1-RegisterProvidersRequest) | [RegisterProvidersResponse](#alpham-v1-RegisterProvidersResponse) |  |
| GetProviderConfigs | [GetProviderConfigsRequest](#alpham-v1-GetProviderConfigsRequest) | [GetProviderConfigsResponse](#alpham-v1-GetProviderConfigsResponse) |  |

 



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

 



<a name="alpham_v1_pipeline-proto"></a>
<p align="right"><a href="#top">Top</a></p>

## alpham/v1/pipeline.proto



<a name="alpham-v1-GraphError"></a>

### GraphError



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| node_id | [string](#string) |  |  |
| port | [string](#string) |  |  |
| message | [string](#string) |  |  |






<a name="alpham-v1-ListNodeTypesRequest"></a>

### ListNodeTypesRequest







<a name="alpham-v1-ListNodeTypesResponse"></a>

### ListNodeTypesResponse
JSON array of node types: {type, group, label, provider, inputs, outputs, config_schema, provider_state?}.


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| catalog_json | [string](#string) |  |  |






<a name="alpham-v1-NodeFinishedEvent"></a>

### NodeFinishedEvent



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| node_id | [string](#string) |  |  |
| status | [string](#string) |  | ok | error | skipped |
| ms | [int32](#int32) |  |  |
| rows | [int32](#int32) |  |  |
| preview_json | [string](#string) |  |  |
| error | [string](#string) |  |  |






<a name="alpham-v1-NodeStartedEvent"></a>

### NodeStartedEvent



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| node_id | [string](#string) |  |  |






<a name="alpham-v1-PipelineDoneEvent"></a>

### PipelineDoneEvent



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| status | [string](#string) |  | ok | partial | error | cancelled |
| nodes_json | [string](#string) |  | {node_id: {status, ms, rows, error}} |






<a name="alpham-v1-PipelineEvent"></a>

### PipelineEvent



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| node_started | [NodeStartedEvent](#alpham-v1-NodeStartedEvent) |  |  |
| node_finished | [NodeFinishedEvent](#alpham-v1-NodeFinishedEvent) |  |  |
| output | [PipelineOutputEvent](#alpham-v1-PipelineOutputEvent) |  |  |
| done | [PipelineDoneEvent](#alpham-v1-PipelineDoneEvent) |  |  |
| invalid | [PipelineInvalidEvent](#alpham-v1-PipelineInvalidEvent) |  |  |






<a name="alpham-v1-PipelineInvalidEvent"></a>

### PipelineInvalidEvent



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| errors | [GraphError](#alpham-v1-GraphError) | repeated |  |






<a name="alpham-v1-PipelineOutputEvent"></a>

### PipelineOutputEvent



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| node_id | [string](#string) |  |  |
| block_json | [string](#string) |  |  |






<a name="alpham-v1-RunPipelineRequest"></a>

### RunPipelineRequest



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| graph_json | [string](#string) |  |  |
| params_json | [string](#string) |  | JSON object |
| trigger | [string](#string) |  | manual | chat |
| conversation_id | [string](#string) |  |  |






<a name="alpham-v1-TestProviderRequest"></a>

### TestProviderRequest



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| provider_id | [string](#string) |  |  |
| config_json | [string](#string) |  | full config incl. secrets (draft or saved) |






<a name="alpham-v1-TestProviderResponse"></a>

### TestProviderResponse



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| ok | [bool](#bool) |  |  |
| latency_ms | [int32](#int32) |  |  |
| error | [string](#string) |  |  |






<a name="alpham-v1-ValidatePipelineRequest"></a>

### ValidatePipelineRequest



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| graph_json | [string](#string) |  |  |






<a name="alpham-v1-ValidatePipelineResponse"></a>

### ValidatePipelineResponse



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| ok | [bool](#bool) |  |  |
| errors | [GraphError](#alpham-v1-GraphError) | repeated |  |





 

 

 


<a name="alpham-v1-PipelineService"></a>

### PipelineService
Implemented by analysis (Python). The Go api is the only caller.

| Method Name | Request Type | Response Type | Description |
| ----------- | ------------ | ------------- | ------------|
| ListNodeTypes | [ListNodeTypesRequest](#alpham-v1-ListNodeTypesRequest) | [ListNodeTypesResponse](#alpham-v1-ListNodeTypesResponse) |  |
| ValidatePipeline | [ValidatePipelineRequest](#alpham-v1-ValidatePipelineRequest) | [ValidatePipelineResponse](#alpham-v1-ValidatePipelineResponse) |  |
| RunPipeline | [RunPipelineRequest](#alpham-v1-RunPipelineRequest) | [PipelineEvent](#alpham-v1-PipelineEvent) stream |  |
| TestProvider | [TestProviderRequest](#alpham-v1-TestProviderRequest) | [TestProviderResponse](#alpham-v1-TestProviderResponse) |  |

 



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

