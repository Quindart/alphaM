# AlphaM — Dự án con #6: Workspace — Design Spec

- **Ngày:** 2026-12-15
- **Trạng thái:** Đã duyệt thiết kế, chờ review spec
- **Phụ thuộc:** #1–#5
- **Vai trò dẫn:** Senior Frontend + Senior UI/UX (+ Go Backend)
- **Phạm vi:** workspace của user, registry widget, lưới kéo thả, mã đang chọn, lưu trữ, mẫu, tích hợp chatbot
- **Không thuộc phạm vi:** chia sẻ workspace giữa user, bố cục mobile, bot sửa layout

## 1. Quyết định đã chốt

| Chủ đề | Quyết định |
|---|---|
| Vai trò | Workspace là màn hình chính; các trang đầy đủ giữ nguyên |
| Bố cục | Lưới tự do `react-grid-layout`, 12 cột, hàng 24px, gap 8px |
| Liên kết | Một `activeSymbol` chung cho workspace; widget có thể ghim mã riêng |
| Chia sẻ | Workspace riêng tư; admin xuất bản mẫu |
| Mẫu | 3 mẫu builtin + mẫu admin |

## 2. Dữ liệu (`core`)

| Bảng | Cột |
|---|---|
| `workspaces` | `id`, `user_id`, `name`, `position`, `is_default`, `active_symbol`, `layout jsonb`, `version`, `created_at`, `updated_at` |
| `workspace_templates` | `id`, `name`, `description`, `layout jsonb`, `published_by`, `is_builtin`, `created_at` |

```jsonc
{ "schema": 1, "cols": 12, "rowHeight": 24,
  "widgets": [
    { "id": "w1", "type": "chart", "x": 0, "y": 0, "w": 8, "h": 16,
      "pinnedSymbol": null, "config": { "timeframe": "1D", "indicators": ["ma20","ma50"] } }
  ] }
```
- Giới hạn: 10 workspace/user, 20 widget/workspace (tham số).
- `schema` + hàm migrate ở FE để nâng cấp định dạng.
- Lần đăng nhập đầu: tự tạo workspace mặc định từ mẫu "Săn cơ hội".

## 3. Registry widget (`frontend/app/src/features/workspace/widgets/`)

```ts
{ type, title, icon, minSize, defaultSize, symbolAware,
  configSchema: ZodSchema, component: React.lazy(...), fullPage?: (cfg) => route }
```

| Widget | Theo mã | Nguồn |
|---|---|---|
| `chart` | ✓ | #3 |
| `symbol_overview` | ✓ | #3, #4 |
| `risk_breakdown` | ✓ | #4 |
| `news` | ✓ / toàn thị trường | #3, #5 |
| `ai_note` | ✓ | #5 |
| `ideas` | — | #4 |
| `watchlist` | — | #3 |
| `plans` | — | #4 |
| `alerts` | — | #4 |
| `market_overview` | — | #3, #4 |
| `market_daily` | — | #5 |
| `journal_stats` | — | #4 |
| `chat` | — | #5 |

Mẫu builtin:
- **Săn cơ hội:** market_overview, ideas, chart, symbol_overview, news.
- **Quản lý vị thế:** plans, alerts, chart, risk_breakdown, journal_stats.
- **Nghiên cứu mã:** chart (lớn), symbol_overview, news, ai_note, chat.

## 4. Tương tác

- Khung widget = Panel (#2), có nút ghim (widget `symbolAware`), menu `⋯` (cấu hình, mở trang đầy đủ, xóa).
- **Chế độ sửa** (`⌘E`): kéo thả, giãn, thêm từ palette có tìm kiếm, xóa; ngoài chế độ sửa layout bị khóa. Thêm/xóa có chuyển động framer-motion 150–200ms.
- **State:** zustand `workspaceStore` (`workspace`, layout nháp, `activeSymbol`, `editMode`); dữ liệu server qua TanStack Query.
- **URL:** `/app/w/:workspaceId?symbol=HPG`; `/app` → workspace mặc định.
- **Tab workspace** dưới topbar: chuyển, đổi tên, nhân bản, xóa, đặt mặc định; `⌘1…9` chuyển nhanh.
- **Mã đang chọn:** bấm mã ở bất kỳ đâu (ideas, watchlist, plans, chat, `⌘K`) → cập nhật mọi widget theo mã không ghim.

## 5. Lưu trữ

- Tự lưu sau 1s: `PATCH` kèm `version` (khóa lạc quan).
- `409` → hộp thoại "Tải bản mới nhất" / "Ghi đè bằng bản này"; không tự gộp.
- Validate hai phía: zod (FE), JSON Schema (Go: type hợp lệ, kích thước, số lượng).
- Widget `type` lạ → khung "Widget không còn hỗ trợ" + nút xóa.

## 6. Hiệu năng và độ bền

- Error Boundary cho từng widget.
- Lazy load component; widget ngoài màn hình tạm dừng tự làm mới.
- Widget dùng chung cache TanStack Query khi gọi cùng API.

## 7. Chatbot (mức A — điều hướng/hiển thị)

| Hành động | Trong workspace |
|---|---|
| `open_symbol` | đặt `activeSymbol` |
| `open_chart` | chart không ghim → đặt mã/khung; không có → mở trang chart |
| `set_timeframe`, `toggle_indicator` | chart được nhắc tới hoặc chart không ghim đầu tiên; tạm thời, có hoàn tác, không ghi vào layout |
| `highlight` | viền sáng widget 1.5s |
| `filter_ideas` | widget `ideas` nếu có, không thì trang `/app/ideas` |

Bot không thêm/xóa/sắp xếp widget. Context chip lấy từ `activeSymbol` và widget đang focus.

## 8. API

| Method | Path | Quyền |
|---|---|---|
| GET/POST | `/api/v1/workspaces` (POST: `template_id?`) | user |
| GET/PATCH/DELETE | `/api/v1/workspaces/{id}` | user (của mình) |
| POST | `/api/v1/workspaces/{id}/duplicate` | user |
| PUT | `/api/v1/workspaces/order` | user |
| GET | `/api/v1/workspace-templates` | user |
| POST/DELETE | `/api/v1/admin/workspace-templates` (+ `/{id}`) | admin |

## 9. Kiểm thử

- **FE unit:** zod layout; migrate schema; logic mã đang chọn/ghim; widget lạ; widget lỗi không làm sập workspace.
- **Go:** JSON Schema; giới hạn số lượng; `409` khi version lệch; cô lập user; chỉ admin xuất bản mẫu.
- **Playwright:** tạo từ mẫu → kéo/giãn/thêm → reload giữ nguyên; bấm mã trong ideas → chart/tin đổi, chart ghim giữ; `open_symbol` từ chat; xung đột 2 tab.

## 10. Tiêu chí hoàn thành

1. CRUD workspace, tab, mặc định, nhân bản, sắp xếp.
2. Lưới kéo thả/giãn với 13 widget; chế độ sửa; 3 mẫu builtin; admin xuất bản mẫu.
3. `activeSymbol` chung, ghim từng widget, đồng bộ URL.
4. Tự lưu + khóa lạc quan + xử lý xung đột.
5. Hành động chatbot hoạt động trong workspace; widget lỗi được cô lập.
