# AlphaM — Dự án con #2: Design System — Design Spec

- **Ngày:** 2026-12-15
- **Trạng thái:** Đã duyệt thiết kế, chờ review spec
- **Phụ thuộc:** #1 Nền tảng
- **Phạm vi:** token, typography, component, app shell, mẫu tương tác, UI chatbot + registry hành động, UI trang Integrations, a11y
- **Không thuộc phạm vi:** bảng màu chuỗi dữ liệu chart (#3), backend Integrations (#3), sinh hành động từ LLM (#5), kéo thả workspace (#6), mobile

## 1. Quyết định đã chốt

| Chủ đề | Quyết định |
|---|---|
| Màu | Chrome đơn sắc (thang xám theo logo); màu chỉ cho dữ liệu giá theo 5 màu quy ước VN |
| Theme | Chỉ Dark (token qua biến CSS để mở Light sau) |
| Font | Poppins cho chữ, Roboto Mono cho số |
| Cỡ chữ | 12 / 13 / 14px trong app; landing được phép lớn hơn ở hero |
| Hình khối | Kiểu Swiss: radius 2px, kẻ 1px, không shadow, mật độ dày (hàng 24px) |
| Chuyển động | framer-motion cho UI; CSS nháy ô giá 600ms (tùy chọn, chỉ watchlist/panel chi tiết); react-spring chỉ cho chỉ số tổng quan |
| Bảng điện | **Không có** (quyết định ở #3): giá lấy khi cần, không polling liên tục |
| Catalog component | Không có (không Storybook); spec + code trong `shared/ui/` |
| Chatbot | Dock phải; bot chỉ điều hướng/hiển thị, tự thực hiện, có hoàn tác |
| Integrations | Chỉ admin, toàn hệ thống; form sinh động từ schema provider |

## 2. Design tokens

File: `frontend/app/src/app/styles/tokens.css` → ánh xạ vào `tailwind.config` (thay hẳn bảng màu mặc định).

### 2.1 Màu giao diện
| Token | Giá trị | Dùng cho |
|---|---|---|
| `bg` | `#0B0B0B` | nền app |
| `surface` | `#111111` | panel, card |
| `surface-raised` | `#181818` | dropdown, popover, hover |
| `border` | `#232323` | kẻ 1px |
| `border-strong` | `#333333` | viền input, ô đang chọn |
| `text` | `#EDEDED` | chữ chính |
| `text-muted` | `#8C8C8C` | nhãn, chữ phụ |
| `text-disabled` | `#555555` | disabled |
| `primary` / `primary-fg` | `#FFFFFF` / `#0B0B0B` | nút chính |
| `focus` | `#FFFFFF`, 1px, offset 1px | focus ring |

### 2.2 Màu thị trường (chỉ cho số liệu và chart giá)
| Token | Giá trị ban đầu | Nghĩa |
|---|---|---|
| `mkt-ceiling` | `#C084FC` | trần |
| `mkt-up` | `#22C55E` | tăng |
| `mkt-ref` | `#EAB308` | tham chiếu |
| `mkt-down` | `#EF4444` | giảm |
| `mkt-floor` | `#38BDF8` | sàn |
| `mkt-*-flash` | cùng màu, alpha 20% | nền nháy |

Yêu cầu: mỗi màu đạt tương phản ≥ 4.5:1 trên `bg` và `surface`; chỉnh độ sáng nếu không đạt. Kiểm tra tự động (mục 7).

### 2.3 Typography
| Token | Font | Cỡ / line-height | Weight | Dùng cho |
|---|---|---|---|---|
| `text-xs` | Poppins | 12 / 16 | 400 | nhãn, header bảng |
| `text-sm` | Poppins | 13 / 20 | 400 | nội dung, chat |
| `text-md` | Poppins | 14 / 20 | 500 | tiêu đề panel, trang |
| `num-xs` | Roboto Mono | 12 / 16 | 400 | ô số trong bảng, trục chart |
| `num-md` | Roboto Mono | 14 / 20 | 500 | chỉ số tổng quan |

- Weight cho phép: 400, 500, 600.
- Font tự host, subset Latin + Vietnamese (woff2), `font-display: swap`.

### 2.4 Khoảng cách và hình khối
- Thang 4px: 2, 4, 8, 12, 16, 24.
- Radius 2px; ô bảng 0.
- Không shadow; phân lớp bằng nền + kẻ.
- Chiều cao: hàng bảng 24, input/nút 28, header panel 32, topbar 40, statusbar 24.

## 3. App shell

```
Topbar 40px: logo │ VN-Index · HNX · UPCoM │ ⌘K │ cảnh báo (chuông, #4) │ chat │ user
Nav trái 48px (icon) ↔ 200px (ghim)   │ Vùng nội dung: lưới Panel, gap 8px │ Chat dock phải 360px
Statusbar 24px: phiên giao dịch · nguồn dữ liệu đang dùng · kết nối · giờ
```

- **Panel:** header 32px (tiêu đề + menu `⋯`), nội dung scroll riêng. Là đơn vị widget cho #6.
- **Command palette `⌘K`** (`cmdk`): tìm mã, điều hướng, lệnh.
- Màn hình tối thiểu 1280px; nhỏ hơn hiển thị thông báo dùng máy tính.
- Statusbar hiển thị nguồn dữ liệu hiện tại, kể cả khi đang ở nguồn dự phòng (từ #3).

## 4. Component

### 4.1 Danh mục (`shared/ui/`)
| Nhóm | Component |
|---|---|
| Cơ bản | Button (`primary`, `secondary`, `ghost`), Input, Select, Checkbox, Switch, Tooltip, Popover, Dialog, Sheet, Tabs, Badge |
| Dữ liệu | `DataTable` (TanStack Table + virtual scroll, header dính, sort, cột ghim), `PriceCell`, `ChangeCell`, `VolumeCell`, `Sparkline` |
| Phản hồi | Toast (sonner), Skeleton, EmptyState, ErrorState (hiển thị `request_id`) |
| Form | `Form` (react-hook-form + zod), nhãn trên, lỗi dưới field; `SchemaForm` (mục 6) |

### 4.2 `PriceCell`
- **Màu chữ** so với TC/trần/sàn: `= trần` tím · `> TC` xanh lá · `= TC` vàng · `< TC` đỏ · `= sàn` xanh lam.
- **Nháy nền (tùy chọn, prop `flash`)** — chỉ bật ở watchlist và panel chi tiết mã khi giá được làm mới; so với giá liền trước: lên → `mkt-up-flash`, xuống → `mkt-down-flash`, chỉ đổi khối lượng → xám; 600ms, CSS transition.
- Trần/sàn thêm ký hiệu `▲▲` / `▼▼`.
- `aria-label` đầy đủ, ví dụ "FPT 121.5, tăng 1.2%".
- Định dạng (`shared/lib/format.ts`): giá theo nghìn đồng, 2 chữ số thập phân; khối lượng phân tách hàng nghìn hoặc rút gọn (K/M/B).

### 4.3 Icon
lucide-react, stroke 1.5, 14px trong bảng / 16px ở nav, `currentColor`, luôn có tooltip hoặc nhãn.

### 4.4 Trạng thái
Hover → `surface-raised`; chọn → `border-strong`; focus → ring trắng 1px; disabled → `text-disabled`. Không scale, không shadow.

### 4.5 Chuyển động
| Công cụ | Phạm vi | Thông số |
|---|---|---|
| framer-motion | dialog, sheet, popover, chuyển trang, (#6) kéo thả | 150–200ms, ease-out, chỉ opacity/transform |
| CSS transition | nháy ô giá (tùy chọn) | 600ms |
| react-spring | VN-Index, điểm rủi ro, P/L | spring không nảy |
| `prefers-reduced-motion` | toàn app | tắt chuyển động; ô giá chỉ đổi màu |

## 5. Chatbot UI

### 5.1 Bố cục
- **Dock phải** 360px (kéo 320–560px), `⌘J` hoặc icon topbar để mở/đóng; trang `/app/chat` toàn màn hình cho lịch sử dài.
- Thành phần: chọn/tạo hội thoại; **chip ngữ cảnh** (mã/panel đang chọn, tự gắn, bỏ bằng `×`); tin nhắn stream (nút ■ dừng); **thẻ hành động** (mô tả + [Hoàn tác]); **thẻ nguồn** (trích dẫn RAG từ #5); ô nhập với lệnh tắt `/plan`, `/risk`, `/compare` và `@<mã>`.
- Mọi câu trả lời có gợi ý mua/bán kết thúc bằng dòng `text-muted`: "Thông tin tham khảo, không phải khuyến nghị đầu tư."
- Vùng tin nhắn `aria-live="polite"`, cập nhật theo câu.

### 5.2 Hợp đồng sự kiện SSE
Luồng SSE (endpoint chat do #5 định nghĩa) gồm các event:
| Event | Dữ liệu |
|---|---|
| `token` | `{text}` |
| `ui_action` | `{id, type, payload}` |
| `citation` | `{index, title, source, url, published_at}` |
| `plan_card` | `{symbol, strategy_id, entry_lo, entry_hi, stop, tp1, tp2, qty, expected, warnings[]}` — thẻ kế hoạch, nút [Lưu kế hoạch] do user bấm (#4/#5) |
| `done` | `{message_id}` |
| `error` | problem+json |

Tên `type` và schema payload của `ui_action` được khai báo trong proto (`analysis.proto`) để Python và FE dùng chung; FE giữ schema zod tương ứng.

### 5.3 Registry hành động
Module `features/chat/actions/`: mỗi `type` = schema zod + handler (gọi store zustand hoặc router) + hàm snapshot cho hoàn tác.

| `type` | Payload | Tác động |
|---|---|---|
| `open_symbol` | `{symbol}` | chọn mã, mở panel chi tiết |
| `open_chart` | `{symbol, timeframe}` | mở/đưa panel chart lên trước |
| `set_timeframe` | `{panelId?, timeframe}` | đổi khung thời gian |
| `toggle_indicator` | `{panelId?, indicator, params?, on}` | thêm/bỏ chỉ báo |
| `highlight` | `{target, symbol?}` | viền sáng panel/hàng 1.5s |
| `navigate` | `{route}` | chỉ route trong allowlist |
| `filter_ideas` | `{group?, zone?, strategy?}` | lọc trang gợi ý (#4) |

Quy tắc:
- Chỉ hành động điều hướng/hiển thị; tự thực hiện. Không sửa dữ liệu lưu trữ của user, không đặt lệnh.
- Payload sai schema hoặc `type` lạ → bỏ qua, ghi log, hiển thị thẻ "Không thực hiện được".
- Stack hoàn tác trong zustand, tối đa 20 bước; `⌘Z` hoàn tác hành động gần nhất của bot.
- Vùng bị tác động được highlight 1.5s.
- Mở rộng sau: thêm cờ `requiresConfirm` để hỗ trợ hành động cần xác nhận.

## 6. UI trang Integrations (`/app/admin/integrations`, chỉ admin)

- Tab lọc theo nhóm: Giá thị trường, Tin tức, Vĩ mô, AI, Thông báo.
- **Định tuyến nguồn:** mỗi loại dữ liệu chọn nguồn chính + nguồn dự phòng (Select).
- **Bảng nhà cung cấp:** tên, loại, trạng thái (`●` kết nối / `○` chưa cấu hình / `✕` lỗi + mô tả), kiểm tra lần cuối + độ trễ, bật/tắt.
- **Sheet chi tiết:** `SchemaForm` dựng form từ schema cấu hình provider do backend trả về; zod sinh từ schema.
- Trường `secret`: chỉ ghi, hiển thị `••••••<last4>`; không bao giờ đọc lại giá trị đầy đủ.
- Nút [Kiểm tra kết nối] trước khi lưu; [Lưu] chỉ bật khi form hợp lệ.
- Mọi thay đổi ghi `audit_logs` (#1).
- Backend (mã hóa AES-256-GCM với `INTEGRATIONS_MASTER_KEY` trong `.env`, schema provider, hot-reload qua Redis Pub/Sub, circuit breaker + failover, mô hình dữ liệu chuẩn hóa) thiết kế ở **#3**. Khóa master đã được chốt.

Provider đã chốt ở #3: `vnstock` + `rss` hoạt động; `ssi_fastconnect` (secret: `consumer_id`, `consumer_secret`, `private_key` nhiều dòng; `api_url`, `stream_url`) và `ssi_mcp` (kiểu `oauth`) hiển thị "Chưa khả dụng" cho tới khi có adapter. `SchemaForm` hỗ trợ kiểu field: `string`, `url`, `secret`, `secret_multiline`, `string_list`, `oauth` (nút "Kết nối").

Danh sách provider ứng viên khác (chưa xác minh): SSI FastConnect, DNSE OpenAPI, FiinGroup, FireAnt, vnstock, TCBS/VNDirect public (chỉ dự phòng); RSS CafeF/Vietstock/VnExpress/NDH, công bố thông tin HOSE/HNX; FRED, World Bank, Vietcombank/NHNN; Finnhub, Twelve Data, Alpha Vantage; OpenAI, Anthropic, Gemini, embedding (OpenAI, Voyage, Cohere, bge-m3 local); Telegram, Slack, Email.

## 7. Accessibility và tuân thủ

- Tương phản: chữ ≥ 4.5:1; viền control ≥ 3:1.
- Bàn phím: toàn bộ app; `DataTable` điều hướng bằng mũi tên; phím tắt `⌘K`, `⌘J`, `/`, `Esc`, `⌘Z`.
- Màu không là kênh duy nhất (aria-label, ký hiệu trần/sàn).
- **Cưỡng chế:**
  - `tailwind.config` thay hẳn palette mặc định bằng token.
  - ESLint: cấm hex/rgb literal trong `.tsx`, cấm `style={{ color }}`, cấm icon ngoài lucide.
  - Test tương phản đọc `tokens.css`, fail CI nếu cặp màu nào không đạt.
  - Test subset font chứa đủ ký tự tiếng Việt.

## 8. Kiểm thử

- **Vitest + Testing Library:** `PriceCell` (màu, nháy, định dạng), `format.ts`, registry hành động (payload sai bị bỏ qua, hoàn tác đúng), `SchemaForm` (dựng đúng field, ẩn secret).
- **Playwright (staging):** mở chat → stream → `ui_action` giả lập mở chart → hoàn tác; admin mở trang Integrations.
- **a11y:** `@axe-core/playwright` trên các trang chính.

## 9. Tiêu chí hoàn thành

1. Token + tailwind config; font tự host.
2. App shell: topbar, nav, statusbar, Panel, `⌘K`.
3. Bộ component shadcn đã chỉnh; `DataTable` + `PriceCell` chạy với dữ liệu seed của #1.
4. Chat dock dùng stream demo của #1: chip ngữ cảnh, thẻ hành động, hoàn tác, 7 hành động (event giả lập tới khi #5 xong).
5. Trang Integrations với `SchemaForm` chạy trên schema mẫu (backend thật ở #3).
6. ESLint + test tương phản chặn được vi phạm.
