# AlphaM — Pipeline dữ liệu kéo thả (canvas nối dây) — Design Spec

- **Ngày:** 2026-12-16
- **Trạng thái:** Đã duyệt thiết kế, chờ review spec
- **Phụ thuộc:** #1 Nền tảng, chat-1 (backend chat), chat UI; dùng lại registry provider của #3
- **Phạm vi:** canvas kéo thả cho admin dựng pipeline dữ liệu (nguồn → xử lý → Claude → đầu ra), engine chạy pipeline, pipeline thành công cụ của Claude trong chat, cấu hình key động cho từng nguồn (modal theo schema), adapter vnstock / RSS / SSI FastConnect / DNSE LightSpeed
- **Không thuộc phạm vi:** user thường tạo pipeline; chạy theo lịch; vòng lặp / nhánh điều kiện; bảng điện realtime; đặt lệnh; nhiều bộ key xoay vòng cho cùng một nguồn

## 1. Bối cảnh

AI chat hiện chỉ có `calculator`, `show_chart`, `show_table`; không có công cụ dữ liệu thị trường, nên Claude từ chối trả lời các câu như "phiên sáng nay thế nào" (đúng theo system prompt: không tự tạo số liệu). Spec này cho admin dựng các pipeline lấy và xử lý dữ liệu bằng giao diện nối dây, và đưa chúng cho Claude dùng như công cụ.

## 2. Quyết định đã chốt

| Chủ đề | Quyết định |
|---|---|
| Ý nghĩa dây | Luồng dữ liệu của pipeline xử lý (kiểu n8n / Node-RED), không chỉ là bật/tắt nguồn |
| Cách chạy | Nút **Chạy** trên canvas; **Claude gọi** pipeline trong chat. Không chạy theo lịch (để sau) |
| Ai dựng | Chỉ admin. User dùng gián tiếp qua chat |
| Canvas | `@xyflow/react` (React Flow, MIT) |
| Engine | Tự viết trong Python (`analysis`), DAG, không vòng lặp |
| Nguồn v1 | vnstock, RSS (chạy thật); SSI FastConnect, DNSE LightSpeed (adapter theo tài liệu, test bằng fixture, bật khi có key — hiện chưa có tài khoản) |
| Phong cách | Đơn sắc theo design system #2; kiểu dữ liệu phân biệt bằng **hình ổ cắm** + nhãn, không bằng màu |
| Key nguồn | Cấu hình **động** qua UI (không qua `.env`, không restart); mỗi nguồn một **modal riêng** sinh từ `config_schema()` của adapter; **một bộ key mỗi nguồn** cho cả hệ thống |

## 3. Nguồn dữ liệu (nghiên cứu 2026-12-16)

Không có API công khai trực tiếp từ HOSE/HNX; mọi nguồn đi qua công ty chứng khoán hoặc bên thứ ba.

| Nguồn | Loại | Dữ liệu | Điều kiện / rủi ro | Trong spec này |
|---|---|---|---|---|
| vnstock (nguồn KBS, VCI) | Thư viện Python mã nguồn mở | Giá, nến, BCTC, danh mục mã, chỉ số | Giấy phép chỉ cá nhân/nghiên cứu/phi thương mại — đọc LICENSE trước khi triển khai; VCI có thể chặn IP cloud, KBS ổn định hơn | P1, chạy thật |
| RSS (CafeF, Vietstock, …) | Tin tức | Tin doanh nghiệp, thị trường | Miễn phí; tôn trọng điều khoản từng trang | P1, chạy thật |
| SSI FastConnect Data | API chính thức (REST + WebSocket) | Giá, nến, chỉ số | Cần tài khoản SSI, key (ConsumerID, ConsumerSecret, PrivateKey) và IP cố định | P4, fixture |
| DNSE LightSpeed API | API chính thức (WebSocket) | Market data; có topic công khai không cần đăng nhập (`wss://datafeed-lts.dnse.com.vn/wss`) | Phần đầy đủ cần tài khoản DNSE; có hai bản tài liệu (trước/sau KRX) — kiểm tra bản hiện hành | P4, fixture |
| SSI MCP | MCP server chính thức, 56 tool chỉ đọc | Giá, BCTC, tin, khuyến nghị SSI100 | Thiết kế cho trợ lý cá nhân; dùng từ backend là vùng xám điều khoản (spec #3) | Không trong spec này |
| iTick, Kun Data | Trả phí | REST/WebSocket HOSE, HNX; iTick có L2 cho VN30 | Thông tin chủ yếu từ nhà cung cấp, cần kiểm chứng | Ứng viên sau |
| FiinGroup (FiinQuantX) | Trả phí | Dữ liệu cơ bản | Không công khai giá | Ứng viên sau |
| Feed không tài liệu (VPS, …) | Endpoint JSON | Giá realtime | Không SLA, dễ hỏng | **Không dùng** |

Tham khảo: https://hdsd.dnse.com.vn/san-pham-dich-vu/lightspeed-api/iii.-market-data/2.-dac-ta-thong-tin-cac-message/2.1.-moi-truong · https://developers.ssi.com.vn/docs/tutorials/websocket-data · https://github.com/thinh-vu/vnstock · https://github.com/StockerAPI/vietnam-stock-market-api · https://blog.itick.org/en/stock-api/2026-vietnam-stock-exchange-api-python-tutorial

## 4. Node và cổng

### 4.1 Kiểu dữ liệu của cổng

| Kiểu | Nội dung | Hình ổ cắm |
|---|---|---|
| `symbols` | Danh sách mã | tam giác |
| `quotes` | Bảng giá hiện tại: `symbol, price, change_pct, volume, value, as_of` | tròn |
| `candles` | Nến OHLCV: `symbol, date, open, high, low, close, volume` | vuông |
| `fundamentals` | Chỉ số / BCTC: `symbol, period, metric, value` | vuông bo góc |
| `news` | Tin: `title, url, source, published_at, summary, symbols` | thoi |
| `table` | Bảng chung (đầu ra của node xử lý) | lục giác |
| `text` | Văn bản | gạch ngang |
| `params` | Giá trị tham số (chuỗi / số / danh sách mã) | chấm nhỏ |

Quy tắc tương thích: cổng vào kiểu `table` nhận mọi kiểu dạng bảng (`quotes`, `candles`, `fundamentals`, `news`, `table`); cổng vào của node Claude nhận mọi kiểu; các cặp khác phải trùng kiểu. Mỗi giá trị bảng mang theo `source` và `as_of`; thêm `stale: true` khi lấy từ cache cũ.

### 4.2 Danh mục node

| Nhóm | Node | Vào | Ra | Cấu hình |
|---|---|---|---|---|
| Đầu vào | `param` | — | `params` | tên, kiểu (`string` / `int` / `symbol` / `symbols`), mô tả, giá trị mặc định, bắt buộc |
| | `symbol_list` | `params`? | `symbols` | VN30 / ngành ICB / nhập tay |
| Nguồn | `vnstock` | `symbols` | `quotes`, `candles`, `fundamentals` | số ngày nến, kỳ BCTC, nguồn KBS/VCI |
| | `rss` | `symbols`? | `news` | danh sách feed, số tin, chỉ tin có gắn mã |
| | `ssi_fastconnect` | `symbols` | `quotes`, `candles` | — (key ở trang cấu hình nguồn) |
| | `dnse` | `symbols` | `quotes` | — |
| Xử lý | `indicator` | `candles` | `table` | MA, EMA, RSI, MACD, Bollinger; tham số chu kỳ |
| | `filter` | `table` | `table` | điều kiện `cột toán_tử giá_trị`, nối AND/OR |
| | `sort_top` | `table` | `table` | cột, tăng/giảm, N |
| | `join` | `table` ×2 | `table` | cột khóa (mặc định `symbol`) |
| | `compute` | `table` | `table` | cột mới = biểu thức (bộ đánh giá an toàn của `calculator`) |
| AI | `claude` | nhiều | `text` | hướng dẫn phân tích, effort (`low` / `medium` / `high`) |
| Đầu ra | `out_table` | `table` | — | tiêu đề, cột |
| | `out_chart` | `table` / `candles` | — | loại, x, y |
| | `out_text` | `text` | — | — |

Node nguồn có cấu hình **nguồn dự phòng** tùy chọn (ví dụ `ssi_fastconnect` → `vnstock`) khi lỗi hoặc timeout.

### 4.3 Ràng buộc graph

- DAG: không vòng; tối đa 30 node; mỗi cổng vào nhận đúng một dây (trừ node `claude`, tối đa 8).
- Mỗi giá trị bảng tối đa 5.000 dòng; dữ liệu đưa vào node `claude` cắt còn 500 dòng / cổng kèm ghi chú đã cắt.
- Ít nhất một node đầu ra. Node thiếu đầu vào bắt buộc → graph không hợp lệ, nút Chạy khóa và hiện lý do.

## 5. Lưu trữ (Go, schema `core`)

| Bảng | Cột |
|---|---|
| `pipelines` | `id` uuid PK, `slug` UNIQUE (`^[a-z][a-z0-9_]{2,40}$`, tên công cụ cho Claude), `title`, `description` (mô tả để Claude biết khi nào gọi), `enabled_for_chat` bool, `graph` jsonb, `version` int, `updated_by`, `created_at`, `updated_at` |
| `pipeline_runs` | `id` uuid PK, `pipeline_id`, `pipeline_version`, `trigger` (`manual` / `chat`), `conversation_id` NULL, `params` jsonb, `status` (`running` / `ok` / `partial` / `error` / `cancelled`), `node_results` jsonb (trạng thái, thời gian, số dòng, lỗi theo node; không lưu dữ liệu), `error`, `started_at`, `finished_at` |

- `graph`: `{ "nodes": [{ "id", "type", "config", "position": {x, y} }], "edges": [{ "id", "from": {node, port}, "to": {node, port} }] }`.
- Lưu dùng optimistic lock theo `version` (409 khi lệch). Mọi thay đổi ghi `audit_logs`.
- Go kiểm tra graph khi lưu (kiểu ở hai đầu dây, DAG, giới hạn). Danh mục node và kiểu cổng nằm trong code Python (`app/pipeline/registry.py`) — một nguồn sự thật. Go kiểm tra graph bằng gRPC `ValidatePipeline`; FE lấy danh mục qua `GET /api/v1/admin/pipeline-node-types`.
- Cấu hình và secret của nguồn: bảng `integration_providers` / `integration_secrets` theo spec #3 §3.2 (AES-256-GCM, `INTEGRATIONS_MASTER_KEY`), tạo ở P1 — chi tiết ở §9a.

## 6. Engine (Python `analysis`, `app/pipeline/`)

```
app/pipeline/
  graph.py      # parse + validate (kiểu, DAG), topological sort
  runner.py     # chạy theo tầng, song song trong tầng, timeout, hủy
  values.py     # kiểu giá trị (Table với source/as_of/stale, Text, Params)
  nodes/        # mỗi node một hàm: run(inputs, config, ctx) -> outputs
app/providers/  # adapter theo protocol MarketDataProvider của spec #3
  vnstock.py, rss.py, ssi_fastconnect.py, dnse.py
```

- Chạy theo tầng của topological sort; node trong cùng tầng chạy song song (thread pool, tối đa 4).
- Timeout: 20s mỗi node, 60s cả pipeline; hủy khi caller ngắt (nút Dừng hoặc chat bị hủy).
- Node lỗi → các node phụ thuộc đánh dấu `skipped`; nhánh độc lập vẫn chạy; kết quả `partial`.
- Node `claude` dùng `KeyPool` hiện có; chỉ 1 cấp lồng (pipeline gọi từ chat có node Claude là được; node Claude không có tool gọi pipeline).
- Rate limit theo provider (vnstock 2 req/s, token bucket) và cache Redis `pl:src:<provider>:<hash(input)>` TTL 15s trong phiên, 10 phút ngoài phiên.
- Nội dung bên ngoài (tin RSS, BCTC) đưa vào Claude bọc trong khối dữ liệu, kèm nhắc rằng đó là dữ liệu chứ không phải chỉ dẫn.

### gRPC (`proto/alpham/v1/pipeline.proto`, Python phục vụ)

- `RunPipeline(graph, params, trigger, conversation_id) → stream PipelineEvent` với `node_started {node_id}`, `node_finished {node_id, status, ms, rows, preview_rows (≤20), error}`, `output {node_id, block}`, `done {status, run_summary}`.
- `ValidatePipeline(graph) → {ok, errors[{node_id, port, message}]}`.
- `ListNodeTypes() → catalog` (kèm trạng thái nguồn: `ready` / `needs_key` / `error`).

## 7. API admin (Go)

| Method | Path | Mô tả |
|---|---|---|
| GET | `/api/v1/admin/pipelines` | danh sách + lần chạy cuối |
| POST | `/api/v1/admin/pipelines` | tạo (từ trống hoặc mẫu) |
| GET / PUT / DELETE | `/api/v1/admin/pipelines/{id}` | đọc / lưu (kèm `version`) / xóa |
| PATCH | `/api/v1/admin/pipelines/{id}` | bật/tắt `enabled_for_chat` |
| POST | `/api/v1/admin/pipelines/{id}/run` | chạy với `params`, trả SSE các `PipelineEvent` |
| POST | `/api/v1/admin/pipelines/runs/{run_id}/cancel` | dừng |
| GET | `/api/v1/admin/pipelines/{id}/runs` | lịch sử chạy |
| GET | `/api/v1/admin/pipeline-node-types` | danh mục node + trạng thái nguồn |
| GET | `/api/v1/admin/integrations` | mọi nguồn: schema, config không bí mật, `last4` của secret, trạng thái, lần kiểm tra cuối |
| PUT | `/api/v1/admin/integrations/{id}` | lưu config + secret (secret trống = giữ nguyên) |
| PATCH | `/api/v1/admin/integrations/{id}` | bật/tắt nguồn |
| POST | `/api/v1/admin/integrations/{id}/test` | kiểm tra kết nối bằng config nháp (chưa lưu) |

Mọi route yêu cầu role admin. Lỗi trả theo problem+json hiện có.

## 8. Claude dùng pipeline trong chat

- Pipeline có `enabled_for_chat = true` thành một tool: `name = slug`, `description = description`, `input_schema` sinh từ các node `param` (strict, `additionalProperties: false`; không dùng `maxItems` — xem lỗi đã sửa ở `8774b85`).
- Python giữ danh sách tool pipeline trong bộ nhớ; tải lúc khởi động và khi nhận Redis `pipelines:changed` (cùng cơ chế `integrations:changed` của key Claude).
- Khi Claude gọi: chạy pipeline (`trigger = chat`), phát `tool_step` như tool hiện có; mỗi `output` từ `out_table` / `out_chart` thành block trong chat; `tool_result` trả cho Claude là JSON gọn các bảng (≤200 dòng / bảng) kèm `source`, `as_of`, `stale`, cùng `text` của `out_text`.
- Lỗi pipeline → `tool_result` có `is_error: true` và lý do ngắn; system prompt bổ sung: nói rõ khi dữ liệu `stale` hoặc không lấy được.
- Hai pipeline mẫu tạo sẵn (bật cho chat): `market_overview` (chỉ số + top tăng/giảm + tin thị trường → Claude tóm tắt) và `symbol_analysis` (tham số `symbol`: nến 120 ngày + RSI/MA + tin của mã → Claude phân tích).

## 9. Giao diện (`frontend/app/src/features/pipelines/`)

- Route `/app/admin/pipelines` (danh sách) và `/app/admin/pipelines/$id` (chỉnh sửa); thêm mục "Pipeline" vào menu admin.
- **Danh sách:** tên, slug, công tắc "Dùng trong chat", lần chạy cuối + trạng thái, nút "Tạo pipeline" (trống / từ mẫu).
- **Chỉnh sửa:** thanh trên (quay lại, tên, `vN · đã lưu`/`chưa lưu`, công tắc chat, Chạy, Dừng, Lưu); trái là thư viện node có ô tìm, nhóm theo §4.2, nguồn hiện `✓` hoặc `◌ cần key`; giữa là canvas React Flow (lưới, minimap, zoom); phải là bảng thuộc tính node đang chọn (cấu hình bằng form, xem 20 dòng đầu ra, lỗi); dưới là thanh lần chạy (tổng thời gian, thời gian từng node, link log).
- **Nối dây:** kéo từ ổ cắm; trong lúc kéo chỉ ổ tương thích sáng lên; thả sai → dây rút về. Dây cong Bézier. Chọn dây + Delete để rút; kéo đầu dây sang ổ khác để cắm lại.
- **Trạng thái ổ cắm:** rỗng = chưa nối; đặc = đã nối; nét đứt = nguồn chưa có key. Node thiếu đầu vào bắt buộc có viền nét đứt.
- **Khi chạy:** chấm chạy dọc dây theo hướng dữ liệu; node xong `✓ 0.8s`; node lỗi viền đậm `⚠`; node bị bỏ qua mờ đi.
- Hoàn tác / làm lại (Ctrl+Z / Ctrl+Shift+Z), chọn nhiều, copy/paste, tự căn bố cục; cảnh báo khi rời trang chưa lưu.
- Dialog "Chạy" hỏi giá trị cho các node `param` (điền sẵn mặc định).
- Bấm node nguồn (nhất là node `◌ cần key`) mở modal cấu hình của nguồn đó (§9a).

## 9a. Cấu hình key động cho từng nguồn

- **Schema:** mỗi adapter khai báo `config_schema()` (spec #3 §3.1): danh sách trường `{key, label, type, required, help, default}`; `type` ∈ `string`, `int`, `url`, `enum`, `list`, `secret`, `secret_multiline`. Python đăng ký schema với Go qua `RegisterProviders` khi khởi động; nguồn mới chỉ cần adapter là có modal, không sửa FE.
- **Schema v1:** SSI FastConnect `consumer_id` (secret), `consumer_secret` (secret), `private_key` (secret_multiline), `api_url` (url); DNSE `api_key` (secret), `api_secret` (secret), `account` (string) — xác minh lại theo tài liệu DNSE hiện hành; vnstock `source` (enum KBS/VCI), `rate_limit_per_s` (int); RSS `feeds` (list url).
- **Modal** (`features/integrations/ProviderConfigModal.tsx`, một component, form sinh từ schema): công tắc bật/tắt; field `secret` là ô mật khẩu, đã lưu thì hiện `••••1234` (last4), để trống = giữ nguyên, có nút "Xóa"; `secret_multiline` là ô dán; field khác có kiểm tra định dạng; nút **Kiểm tra kết nối** (dùng giá trị đang nhập, gọi `TestProvider` → `health()`, hiện ✓ + độ trễ hoặc lỗi cụ thể); nút **Lưu**; trạng thái lần kiểm tra cuối.
- **Mở từ:** node nguồn trên canvas; tab **Nguồn dữ liệu** (`/app/admin/integrations`) liệt kê mọi nguồn với trạng thái `ready` / `needs_key` / `disabled` / `error`.
- **Áp dụng ngay:** lưu → Go mã hóa secret, ghi `audit_logs` (không ghi giá trị), phát Redis `integrations:changed {provider}` → Python `GetProviderConfig` → `configure()` → đóng client cũ êm; canvas cập nhật `◌` → `✓` khi tải lại danh mục node.
- **An toàn:** secret không bao giờ trả về FE (chỉ `last4`), không ghi log; Python giữ trong bộ nhớ; `GetProviderConfig` chỉ qua gRPC nội bộ có `INTERNAL_GRPC_TOKEN`.

## 10. Xử lý lỗi

| Tình huống | Hành vi |
|---|---|
| Graph không hợp lệ | Lưu bị từ chối 422 kèm danh sách lỗi theo node; canvas tô node lỗi |
| Node lỗi | Node phụ thuộc `skipped`; nhánh khác chạy tiếp; run `partial` |
| Nguồn lỗi / timeout | Dùng nguồn dự phòng nếu có; không thì lỗi node; cache cũ → `stale: true` + `as_of` |
| Nguồn chưa có key | Không chạy được; lỗi rõ "nguồn chưa cấu hình" |
| Key sai / hết hạn | `health()` hoặc lần gọi trả 401/403 → nguồn `error` kèm lý do; modal hiện lỗi; node hiện `⚠` |
| Sai `INTEGRATIONS_MASTER_KEY` | Không giải mã được → nguồn `error` "không đọc được secret", không trả dữ liệu rác |
| Quá giới hạn dòng | Cắt + ghi chú trong kết quả |
| Hủy | Node đang chạy nhận tín hiệu dừng; run `cancelled` |
| Pipeline lỗi trong chat | `is_error` cho Claude; Claude báo không lấy được dữ liệu, không bịa |

## 11. Test

- **Engine:** topological sort, phát hiện vòng, kiểm tra kiểu, chạy song song theo tầng, node lỗi → `skipped` / `partial`, timeout, hủy, giới hạn dòng.
- **Node xử lý:** chỉ báo (so với giá trị tính tay), filter / sort / join / compute.
- **Adapter:** vnstock và RSS bằng fixture ghi sẵn; SSI và DNSE bằng fixture dựng theo tài liệu. Không gọi mạng trong CI.
- **Go:** validate graph, optimistic lock, quyền admin, SSE chạy; integrations: mã hóa / giải mã, secret trống = giữ nguyên, API không bao giờ trả secret.
- **Modal:** form sinh đúng từ schema mẫu; secret hiện last4; Kiểm tra kết nối gửi config nháp.
- **Chat:** tool sinh đúng schema từ node `param`; kết quả thành block; lỗi thành `is_error`.
- **FE:** quy tắc tương thích cổng, lưu / tải graph, undo; e2e: kéo node → nối dây → Chạy → thấy bảng kết quả.

## 12. Thứ tự làm (mỗi phần một plan)

| Plan | Nội dung | Xong thì có |
|---|---|---|
| **P1** | Danh mục node dùng chung, engine, adapter vnstock + RSS, node xử lý + Claude + đầu ra, bảng `pipelines` / `pipeline_runs`, bảng + API integrations (schema, secret mã hóa, test, hot-reload), API admin (chưa có canvas), 2 pipeline mẫu | Chạy pipeline mẫu bằng JSON qua API; cấu hình nguồn qua API |
| **P2** | Canvas React Flow: thư viện node, kéo thả, nối dây, thuộc tính, lưu, Chạy / Dừng, xem kết quả; modal cấu hình nguồn + tab Nguồn dữ liệu | Admin dựng pipeline và nhập key bằng UI |
| **P3** | Pipeline thành tool của Claude trong chat | AI chat trả lời bằng số liệu thật |
| **P4** | Adapter SSI FastConnect + DNSE (schema + `health()` + lấy dữ liệu, fixture) | Nguồn chính thức, bật khi nhập key vào modal |

P1 + P3 đủ để chat hết trả lời "không lấy được số liệu", kể cả khi P2 chưa xong.

## 13. Việc cần xác minh khi triển khai

- Giấy phép vnstock hiện hành (LICENSE trong repo) có cho phép cách dùng này không.
- Nguồn vnstock nào hoạt động từ IP của server (KBS / VCI).
- Tài liệu DNSE bản hiện hành (trước / sau KRX) và các topic công khai.
- Feed RSS còn hoạt động của CafeF / Vietstock và điều khoản sử dụng.

## 14. Khóa nguồn bên thứ ba và nguồn miễn phí dự phòng (bổ sung 2026-12-16)

- **Coi mọi nguồn có key là API bên thứ ba:** vnstock (gói trả phí hoặc gói miễn phí `vnstock-oapi`), DNSE, SSI. Mỗi nguồn có key riêng, lưu mã hóa theo §9a.
- **Cập nhật key lúc chạy:** dán key vào modal là áp dụng ngay (hot-reload qua `integrations:changed`), không restart, không sửa code. Key trống hoặc bị xóa thì nguồn coi như "không có key".
- **Trạng thái nguồn:** `ready` khi có key và kiểm tra kết nối được; `needs_key` khi không có key; `error` khi key sai hoặc hết hạn.
- **Định tuyến theo khả năng (capability):** mỗi khả năng (giá, nến, tin, chỉ số) có `primary` (nguồn có key) và `fallback` (nguồn miễn phí). Khi primary `needs_key`, `error` hoặc lỗi lúc chạy, dùng fallback. Nếu cả hai không dùng được, node báo lỗi rõ ràng.
- **Nguồn miễn phí:** tin RSS không cần key. Với giá cổ phiếu Việt Nam, nguồn miễn phí phải được xác minh trước khi bật làm fallback; cấu hình định tuyến cho phép chọn nguồn này mà không sửa code.
- **Giới hạn đã biết:** theo giấy phép Community, gói miễn phí chỉ dùng cho cá nhân, học tập và nghiên cứu. Triển khai phục vụ nhiều người dùng cần gói phù hợp.
