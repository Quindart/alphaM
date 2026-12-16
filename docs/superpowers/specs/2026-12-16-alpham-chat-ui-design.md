# AlphaM — Chatbot UI, khối nội dung đa dạng và danh sách khóa API — Design Spec

- **Ngày:** 2026-12-16
- **Trạng thái:** Đã duyệt thiết kế, chờ review spec
- **Phụ thuộc:** #1 (SSE demo, auth, audit), #2 (token, app shell), #3 (Integrations, mã hóa secret, chart), #4 (`plan`), #5 (agent loop, RAG, hội thoại)
- **Vai trò dẫn:** Senior UI/UX + Senior Frontend (+ Python Finance, Go Backend)
- **Phạm vi:** UI chat (trang `/app/chat` + dock), mô hình tin nhắn gồm nhiều khối (text, biểu đồ, bảng, thẻ…), tool hiển thị phía Python, đính kèm file, trang quản lý danh sách khóa Anthropic và cơ chế xoay khóa
- **Không thuộc phạm vi:** bot tự sinh ảnh; BYOK (user tự nhập khóa); tuân thủ GDPR / EU AI Act; mobile
- **Quan hệ với spec cũ:** spec này **thay thế** #2 §5.1 (bố cục chat) và §5.2 (hợp đồng SSE), **bổ sung** #5 §3 (tool hiển thị, pool khóa, đính kèm), §8 (cột `messages.ui`), §9 (API) và #3 §3 (bảng `llm_keys`). Chỗ nào mâu thuẫn, spec này thắng. Spec cũ không bị sửa.

## 1. Quyết định đã chốt

| Chủ đề | Quyết định |
|---|---|
| Nền tảng | React + TypeScript trong `frontend/app`, module `features/chat/` |
| Phong cách | "Chuẩn châu Âu" = minimalist: đơn sắc, lưới 8, chữ làm trọng tâm, nhiều khoảng trắng trong vùng chat, không trang trí |
| Loại khối | Cả 10: text markdown, biểu đồ giá, biểu đồ chung, bảng, thẻ mã, trích dẫn, kế hoạch, hành động, bước gọi tool, đính kèm |
| Cách sinh khối | Registry khối có kiểu; Claude gọi tool hiển thị với **tham chiếu dữ liệu**, Python lấy số liệu thật → SSE `block`. Claude không tự đưa số vào khối |
| Khóa API | Admin nhập nhiều khóa Anthropic cho toàn hệ thống; ưu tiên theo thứ tự, tự chuyển khóa khi 429 / hết credit / không hợp lệ |
| LLM | Theo #5: `claude-opus-5-5` mặc định, Anthropic SDK, LangChain chỉ cho RAG |

## 2. Bố cục và ngôn ngữ thị giác

### 2.1 Trang `/app/chat`

```
┌ Topbar 40 ─────────────────────────────────────────────────────────────┐
├──────────────┬─────────────────────────────────────────┬───────────────┤
│ Hội thoại    │        cột nội dung tối đa 720px        │ Nguồn (ẩn mặc │
│ 240px        │                                         │ định, 320px)  │
│ + Mới   ⌘⇧O  │  Bạn                                    │ [1] CafeF ·   │
│ Hôm nay      │  ┌───────────────────────────────┐      │   12.12 09:30 │
│  So sánh HPG │  │ So sánh HPG và HSG quý 3      │      │ [2] BCTC Q3   │
│ 7 ngày qua   │  └───────────────────────────────┘      │   HPG, tr.14  │
│  …           │  AlphaM · AI                            │               │
│              │  ▸ Đã dùng 3 công cụ · 2,1s             │               │
│              │  HPG có biên lợi nhuận gộp cao hơn¹ …   │               │
│              │  ┌ Biểu đồ cột ──────────────────────┐  │               │
│              │  └───────────────────────────────────┘  │               │
│              │  Thông tin tham khảo, không phải …      │               │
│              │  ⧉ Sao chép  ↻ Hỏi lại  👍 👎           │               │
│              │ ┌ ô nhập ─────────────────────────────┐ │               │
│              │ │ [HPG ×] [Chart 1D ×]                │ │               │
│              │ │ Hỏi về mã, chiến lược…  / lệnh  @mã │ │               │
│              │ │ 📎                             [ ↑ ]│ │               │
│              │ └─────────────────────────────────────┘ │               │
└──────────────┴─────────────────────────────────────────┴───────────────┘
```

- Sidebar hội thoại: nhóm Hôm nay / 7 ngày qua / Cũ hơn; tìm kiếm; đổi tên, lưu trữ, xóa trong menu `⋯`.
- Panel Nguồn: mở khi bấm số trích dẫn hoặc nút "Nguồn"; liệt kê citation của tin đang xem.

### 2.2 Dock phải

- `⌘J` hoặc icon topbar; **mặc định 400px**, kéo 320–560px (thay giá trị 360px của #2).
- Một cột; danh sách hội thoại thành dropdown ở header dock; panel Nguồn hiện dạng popover.
- Cùng component với trang đầy đủ, chỉ khác mật độ (mục 2.3).

### 2.3 Ngôn ngữ minimalist

- **Không bong bóng, không avatar.** Tin bot: văn bản trải hết cột. Tin user: khối `surface-raised`, căn phải, rộng tối đa 80%. Nhãn vai trò 12px `text-muted`: "Bạn", "AlphaM · AI" (nhãn AI luôn hiện).
- **Đơn sắc:** màu chỉ dùng cho dữ liệu giá (5 màu VN, #2 §2.2). Nút chính nền trắng chữ đen; nút phụ viền 1px. Focus ring 1px trắng, offset 2px.
- **Chữ:** trang chat 14/22 Poppins; dock 13/20. Số: Roboto Mono, `tabular-nums`.
- **Khoảng cách:** lưới 8; 32px giữa các lượt; 12px giữa các khối trong một tin.
- **Khối:** viền 1px `border`, radius 2px, không shadow; header 32px (tiêu đề + `⋯`: phóng to, tải CSV/PNG, mở ở panel); chân khối 12px `text-muted` "Nguồn: … · HH:mm dd.MM.yyyy".
- **Chuyển động:** token hiện thẳng + con trỏ `▍`; khối fade-in 150ms; `prefers-reduced-motion` tắt mọi chuyển động.
- **Ô nhập:** tự giãn tới 8 dòng; `Enter` gửi, `Shift+Enter` xuống dòng; `/` mở lệnh (`/plan`, `/risk`, `/compare`, `/analyze`); `@` tìm mã; kéo thả / dán file; chip ngữ cảnh (#2) phía trên; khi stream nút ↑ thành ■.
- **Trạng thái trống:** một dòng "Hỏi AlphaM về thị trường, mã hoặc kế hoạch của bạn" + 3 chip gợi ý viền mảnh; không minh họa.
- Câu trả lời có gợi ý mua/bán kết thúc bằng dòng `text-muted` "Thông tin tham khảo, không phải khuyến nghị đầu tư." (giữ từ #2).

## 3. Mô hình tin nhắn và khối

### 3.1 Mô hình FE

```ts
type Part =
  | { kind: "text"; md: string }
  | { kind: "block"; id: string; type: BlockType; v: number; payload: unknown }
  | { kind: "tools"; steps: ToolStep[] };
type ChatMessage = { id: string; role: "user" | "assistant"; parts: Part[];
  status: "streaming" | "done" | "stopped" | "error"; createdAt: string };
```

- Khối nằm **theo thứ tự stream**: text → tool hiển thị → khối chèn tại chỗ → text tiếp. Không dùng mốc trong text.
- `token` nối vào part `text` cuối; nếu part cuối không phải text thì mở part text mới.
- `tool_step` gom vào part `tools` gần nhất của cùng đoạn (giữa hai đoạn text).

### 3.2 Hợp đồng SSE (thay #2 §5.2)

| Event | Dữ liệu |
|---|---|
| `token` | `{text}` |
| `tool_step` | `{id, name, label, status: "running" \| "done" \| "error", ms?}` |
| `block` | `{id, type, v, payload}` |
| `citation` | `{index, title, source, url, published_at, snippet}` |
| `ui_action` | `{id, type, payload}` — FE thực thi theo registry #2 §5.3 rồi thêm khối `action` |
| `done` | `{message_id, usage}` |
| `error` | problem+json (#1) |

`plan_card` không còn là event riêng: thành `block` với `type: "plan"`. Tên `type` khối và schema payload khai báo trong proto (`analysis.proto`), FE giữ zod tương ứng.

### 3.3 Danh mục khối

| `type` | Payload chính | Hiển thị |
|---|---|---|
| `price_chart` | `symbol, timeframe, candles[], indicators[], asof, source` | Lightweight Charts (#3), cao 240 (dock) / 320 (trang); nút ⤢ mở panel chart |
| `chart` | `kind: line\|bar\|area\|pie, title, x{label}, y{label, unit}, series[{name, points[]}]` | Thư viện chart nhẹ cho React; cao 200 / 280; bảng màu chuỗi theo #3, mặc định thang xám |
| `table` | `columns[{key, label, type: text\|number\|pct\|price\|symbol}], rows[]` | Hàng 24px, header dính, sắp xếp phía client; > 50 dòng → [Xem tất cả] (modal); cột `symbol` bấm được |
| `symbol_card` | `symbol, name, price, ref, ceil, floor, change, pct, volume, asof` | Một hàng ngang, Roboto Mono, màu theo quy ước VN; bấm → `open_symbol` |
| `plan` | theo #4 (`symbol, strategy_id, entry_lo, entry_hi, stop, tp1, tp2, qty, expected, warnings[]`) | Lưới vào/cắt lỗ/TP1/TP2, cảnh báo; [Lưu kế hoạch] do user bấm |
| `action` | `description, undoable, action_id` | Một dòng "↗ Đã mở chart HPG 1D" + [Hoàn tác] |
| `tools` | (part `tools`) | "▸ Đã dùng N công cụ · x,xs", mở ra thấy từng bước với nhãn tiếng Việt |
| `citation` | như event | Số mũ trong câu; danh sách "Nguồn" cuối tin; panel Nguồn |
| `attachment` | user: `{file_id, name, size, mime, thumb_url}`; bot: `{url, alt, source}` | Thẻ file / ảnh thu nhỏ, bấm để xem lớn |
| `notice` | `{level: stale\|limit\|failed\|info, text}` | Một dòng `text-muted` có ký hiệu |

### 3.4 Quy tắc

- Mỗi `type` có schema zod + số `v`. Payload sai hoặc `type` lạ → khối dự phòng "Không hiển thị được khối này", ghi log; phần còn lại của tin vẫn hiển thị.
- Xem lại hội thoại cũ: khối hiển thị **ảnh chụp dữ liệu lúc trả lời** + mốc thời gian; nút ↻ trong `⋯` lấy số liệu mới (gọi API thị trường của #3, không qua LLM).
- Biểu đồ có `aria-label` tóm tắt và nút "Xem dạng bảng".
- Khối dữ liệu `stale` (#3) hiển thị kèm `notice` "Dữ liệu chậm N phút".

## 4. Backend

### 4.1 Tool hiển thị (Python, bổ sung #5 §3.3)

| Tool | Input | Ra khối |
|---|---|---|
| `show_price_chart` | `symbol, timeframe, range, indicators[]` | `price_chart` |
| `show_chart` | `kind, title, source_ref, x, y[]` | `chart` |
| `show_table` | `source_ref, columns[]` | `table` |
| `show_symbol_card` | `symbol` | `symbol_card` |
| `show_image` | `source_ref` | `attachment` (bot) |

- `source_ref` = `tool_use_id` của một tool dữ liệu đã chạy trong **cùng lượt**. Python giữ cache kết quả tool theo lượt; kiểm tra `source_ref` tồn tại và các trường `x`/`y`/`columns` có trong dữ liệu. Sai → `tool_result` lỗi (`is_error: true`) để Claude sửa; không phát khối.
- Tool `strict: true`, pydantic kiểm tra lại (theo #5).
- `tool_result` trả về Claude chỉ là câu ngắn "Đã hiển thị biểu đồ b3 (cột, 4 quý)", không lặp lại dữ liệu.
- `propose_plan` (#5) phát `block` `plan` thay cho `plan_card`.
- Mỗi tool (dữ liệu hoặc hiển thị) phát `tool_step` running/done kèm nhãn tiếng Việt từ bảng nhãn cố định.

### 4.2 Lưu trữ (bổ sung #5 §8)

- `core.messages` thêm `ui jsonb`: mảng `Part` đã render (gồm payload khối). `content` vẫn giữ khối gốc của Claude.
- Go lưu `ui` từ các event đã gửi; khi hủy/mất kết nối lưu phần đã sinh với `interrupted`.

### 4.3 Đính kèm

- `POST /api/v1/chat/attachments` (multipart) → `{file_id, name, size, mime}`; Go kiểm tra magic bytes.
- Giới hạn: ảnh png/jpg/webp ≤ 10MB; PDF ≤ 20MB và ≤ 100 trang; ≤ 5 file/tin.
- Lưu trên volume `uploads` do Go quản lý; bảng `core.chat_attachments` (`id, user_id, conversation_id, name, mime, size, sha256, path, created_at`); `GET /api/v1/chat/attachments/{id}` chỉ chủ sở hữu.
- Tin nhắn gửi kèm `attachment_ids[]`; Go đọc file, chuyển qua gRPC `ChatStream`; Python gửi Claude dạng khối `image` / `document`.
- File đính kèm **không** tự vào RAG; nút [Lưu vào kho tài liệu] gọi luồng upload tài liệu user của #5 §4.
- Ảnh bot hiển thị (từ tin) đi qua proxy `GET /api/v1/chat/media?ref=` của Go (allowlist domain nguồn, giới hạn kích thước, cache).

### 4.4 Danh sách khóa Anthropic

**Dữ liệu (Go sở hữu, bổ sung #3 §3.2):** `core.llm_keys` — `id`, `provider` (`anthropic`), `label`, `ciphertext`, `nonce`, `last4`, `priority`, `enabled`, `status` (`ok\|cooldown\|quota_exhausted\|invalid\|untested`), `cooldown_until`, `last_used_at`, `last_error`, `created_by`, `created_at`, `updated_at`. Mã hóa AES-256-GCM bằng `INTEGRATIONS_MASTER_KEY`. Bảng usage của #5 thêm `key_id`.

**Phân phối:** thay đổi → Redis `integrations:changed {provider: "anthropic"}` → Python lấy danh sách khóa đã giải mã qua gRPC nội bộ, giữ trong bộ nhớ, không ghi đĩa, không log.

**Chọn khóa:**
- Khóa `enabled`, không `cooldown` / `invalid` / `quota_exhausted`, `priority` cao nhất.
- **Bám khóa theo hội thoại** khi khóa còn tốt (giữ prompt cache; cache gắn với tổ chức/workspace Anthropic).

**Xử lý lỗi:**

| Lỗi | Xử lý |
|---|---|
| 429 | `cooldown` theo `retry-after` (mặc định 60s), chuyển khóa kế tiếp |
| Hết credit / vượt hạn mức | `quota_exhausted`, tự kiểm tra lại sau 1 giờ, cảnh báo admin |
| 401 / 403 | `invalid`, tắt khóa, cảnh báo admin |
| 5xx / 529 | Không phải lỗi khóa: SDK retry, rồi dự phòng OpenAI theo #5 |

- Chỉ đổi khóa khi **chưa phát token nào** cho lượt đó; lỗi giữa stream → `error`, lưu phần đã sinh, `interrupted`.
- Hết khóa dùng được → khối `notice` (`limit`) "AI tạm thời quá tải, thử lại sau ~N phút" (N = `cooldown_until` gần nhất); cảnh báo admin.
- Python báo trạng thái qua gRPC `ReportKeyStatus(key_id, status, cooldown_until, error)`; Go cập nhật bảng.

## 5. Trang quản lý khóa

Đường dẫn `/app/admin/integrations/anthropic` (chỉ admin), vào từ tab AI của trang Integrations (#2 §6).

```
Anthropic                                              [Kiểm tra tất cả] [+ Thêm khóa]
Model mặc định  [claude-opus-5-5 ▾]      Tác vụ theo lô  [claude-haiku-5-5 ▾]

Khóa API · 3                       Thứ tự = ưu tiên. Kéo ⠿ để đổi thứ tự.
 ⠿  Nhãn          Khóa        Trạng thái              Hôm nay        Lần cuối   Bật
 ⠿  Chính         ••••a1F3    ● Hoạt động              412 · 1,8M tk   14:32     [■]  ⋯
 ⠿  Dự phòng 1    ••••9kQ2    ◐ Tạm nghỉ đến 14:36     88 · 0,3M tk    14:30     [■]  ⋯
 ⠿  Cũ            ••••x7Lm    ✕ Không hợp lệ (401)     0               11.12     [ ]  ⋯
```

- Trạng thái = ký hiệu + chữ, không dựa vào màu; trang đơn sắc.
- Đổi thứ tự: kéo ⠿ hoặc bàn phím (`Space` chọn, `↑/↓` di chuyển, `Space` thả).
- `⋯`: Kiểm tra, Đổi nhãn, Xóa (hộp xác nhận nêu nhãn + `last4`).
- **Thêm khóa** (sheet, hai tab):
  - *Một khóa:* Nhãn, Khóa (input password, kiểm tra tiền tố `sk-ant-`).
  - *Nhiều khóa:* textarea, mỗi dòng `nhãn, khóa` hoặc `khóa` (nhãn tự đặt "Khóa N"); kết quả ✓/✕ theo từng dòng.
  - [Kiểm tra] gọi request tối thiểu tới Anthropic qua Go → Python `TestProvider`; [Lưu] bật khi có ≥ 1 khóa hợp lệ; dòng lỗi không được lưu.
- Sau khi lưu không bao giờ hiển thị lại khóa đầy đủ; API chỉ trả `last4`.
- Mọi thao tác ghi `audit_logs` (#1), không chứa khóa.

## 6. Trạng thái tương tác

| Trạng thái | Hiển thị |
|---|---|
| Đang gửi | Tin user hiện ngay (optimistic); ô nhập khóa |
| Chờ token đầu | "AlphaM · AI" + `text-muted` "Đang suy nghĩ…" 3 chấm nhịp chậm |
| Đang gọi tool | Part `tools` mở; "○ Đang lấy giá HPG…" → "✓ … 0,4s" |
| Đang stream | Chữ + `▍`; `Esc` hoặc ■ dừng |
| Đã dừng | Giữ phần đã sinh; nhãn "Đã dừng" + [Tiếp tục] (gửi "tiếp tục") |
| Lỗi | Khối `notice` (`failed`) "Không trả lời được · mã yêu cầu …" + [Thử lại] |
| Mất kết nối | "Mất kết nối, đang tải lại…" → lấy lại tin đã lưu từ `GET …/messages` |

- Tiêu đề hội thoại tự sinh sau tin đầu (Haiku, #5). "↻ Hỏi lại" = nhánh mới (#5 §8).
- 👍/👎 → `POST /api/v1/chat/messages/{id}/feedback`, 👎 mở ô góp ý tùy chọn.
- Phím tắt: `⌘J` dock, `⌘⇧O` hội thoại mới, `/` lệnh, `@` mã, `Esc` dừng, `⌘Z` hoàn tác hành động bot (#2).
- Vùng tin `aria-live="polite"`, cập nhật theo câu.

## 7. API (bổ sung #5 §9)

| Method | Path | Quyền |
|---|---|---|
| POST | `/api/v1/chat/conversations/{id}/messages` (body thêm `attachment_ids[]`; SSE theo mục 3.2) | user |
| POST | `/api/v1/chat/attachments` | user |
| GET | `/api/v1/chat/attachments/{id}` | user (của mình) |
| GET | `/api/v1/chat/media?ref=` | user |
| GET | `/api/v1/admin/llm-keys?provider=anthropic` | admin |
| POST | `/api/v1/admin/llm-keys` (một hoặc nhiều khóa) | admin |
| PATCH | `/api/v1/admin/llm-keys/{id}` (nhãn, bật/tắt) | admin |
| PUT | `/api/v1/admin/llm-keys/order` | admin |
| DELETE | `/api/v1/admin/llm-keys/{id}` | admin |
| POST | `/api/v1/admin/llm-keys/test` (khóa nháp hoặc `id`) | admin |

gRPC thêm: Python `ReportKeyStatus` gọi Go; Go cung cấp `GetLLMKeys` (nội bộ, chỉ cho analysis); `ChatStream` request thêm `attachments[]`, stream response thêm `ToolStep`, `Block`.

## 8. Cấu trúc FE

```
features/chat/
  api/          hooks TanStack Query (conversations, messages, attachments)
  stream/       useChatStream: streamSSE (#1 lib/sse.ts) → reducer ghép parts
  blocks/       registry: {type → zod schema, component}; fallback.tsx
    price-chart.tsx chart.tsx table.tsx symbol-card.tsx plan.tsx
    action.tsx tools.tsx citation.tsx attachment.tsx notice.tsx
  actions/      registry ui_action (#2 §5.3)
  composer/     ô nhập, lệnh /, mention @, đính kèm, chip ngữ cảnh
  layout/       chat-page.tsx, chat-dock.tsx, conversation-list.tsx, sources-panel.tsx
features/admin/llm-keys/
  llm-keys-page.tsx, add-keys-sheet.tsx
```

## 9. Kiểm thử

- **Vitest:** reducer ghép `parts` từ chuỗi event (token xen block, tool_step gom nhóm); registry khối (payload sai → fallback, `type` lạ); render từng khối; composer (`/`, `@`, dán file); parse textarea nhiều khóa.
- **Python (pytest):** tool hiển thị từ chối `source_ref` không tồn tại hoặc trường sai; `tool_result` ngắn; pool khóa: 429 → cooldown + đổi khóa, 401 → `invalid`, hết credit → `quota_exhausted`, bám khóa theo hội thoại, lỗi giữa stream không đổi khóa, hết khóa → `notice`.
- **Go:** mã hóa/giải mã `llm_keys`; API không trả ciphertext hay khóa đầy đủ; audit log không chứa khóa; upload sai loại/quá cỡ bị chặn; attachment của user khác → 404; proxy media chỉ allowlist.
- **Playwright:** stream giả lập đủ 10 loại khối; dừng / thử lại / mất kết nối; dock `⌘J`; admin dán 3 khóa → kiểm tra → đổi thứ tự → tắt; axe a11y trên `/app/chat` và trang khóa.

## 10. Tiêu chí hoàn thành

1. Trang `/app/chat` và dock theo mục 2, dùng chung component.
2. Đủ 10 loại khối với zod + fallback; xem lại hội thoại cũ hiển thị ảnh chụp dữ liệu.
3. 5 tool hiển thị; Claude không thể đưa số liệu tự viết vào khối.
4. Đính kèm ảnh/PDF tới Claude; proxy ảnh bot.
5. Trang khóa: thêm một/nhiều, kiểm tra, đổi thứ tự, bật/tắt, xóa; khóa không bao giờ về FE.
6. Xoay khóa đúng bảng lỗi mục 4.4; trạng thái hiện trên trang admin.
7. Test mục 9 xanh; axe không có lỗi nghiêm trọng.

## 11. Câu hỏi còn mở

- Thư viện cho khối `chart` (ứng viên: Recharts, visx) — chốt khi viết plan, tiêu chí: kích thước bundle, theme bằng token, a11y.
- Thời hạn giữ file đính kèm trên volume `uploads`.
- Allowlist domain cho proxy ảnh bot (theo nguồn tin của #3).
