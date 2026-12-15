# AlphaM — Dự án con #3: Dữ liệu thị trường — Design Spec

- **Ngày:** 2026-12-15
- **Trạng thái:** Đã duyệt thiết kế, chờ review spec
- **Phụ thuộc:** #1 Nền tảng, #2 Design system
- **Phạm vi:** registry provider + backend Integrations, mô hình dữ liệu, job nạp dữ liệu, lấy giá khi cần, API thị trường, chart
- **Không thuộc phạm vi:** bảng điện realtime (đã bỏ), thuật toán/tín hiệu (#4), phân tích tin bằng LLM (#5), UI quản lý watchlist/workspace (#6)

## 1. Quyết định đã chốt

| Chủ đề | Quyết định |
|---|---|
| Mục đích sử dụng | Nội bộ, vài user |
| Nguồn hiện tại | `vnstock` (giá, nến, danh mục mã, sự kiện doanh nghiệp), `rss` (tin tức) |
| Nguồn chờ | `ssi_fastconnect`, `ssi_mcp`: khai báo schema, chưa có adapter; bật qua UI khi có key |
| Phân vai | Python (worker) lấy dữ liệu → gRPC → Go lưu `core` và phục vụ API |
| Bảng điện | Không có; không polling liên tục |
| Giá | Lấy khi cần, cache Redis 15s, singleflight |
| Nến | 1D toàn thị trường (job EOD); 1m chỉ cho watchlist trong phiên |
| Lưu trữ | Postgres thường, partition; không TimescaleDB |
| Chart | TradingView Lightweight Charts (Apache 2.0, có ghi nguồn) |
| Backfill | 5 năm nến ngày; 30 ngày nến 1m nếu nguồn có |

## 2. Bối cảnh nguồn dữ liệu (kết quả nghiên cứu)

- **SSI FastConnect Data** — API chính thức (REST `https://fc-data.ssi.com.vn/v2.0/Market`, stream `fc-datahub.ssi.com.vn`). Đăng ký tại quầy/môi giới SSI → tạo key trên iBoard (`ConsumerID`, `ConsumerSecret`, `PrivateKey` RS256, hiển thị một lần) → **đăng ký IP cố định** (IP VPS). Tài liệu: https://guide.ssi.com.vn/ssi-products/tieng-viet/dang-ky-dich-vu
- **SSI MCP** (`https://mcp.ssi.com.vn/mcp`) — MCP server chính thức, 56 tool chỉ đọc (giá, BCTC, tin, sự kiện…), miễn phí với tài khoản SSI, OAuth2 + PKCE + Dynamic Client Registration + refresh token, giới hạn 730 ngày, không có stream. Thiết kế cho trợ lý AI cá nhân; dùng từ backend là vùng xám điều khoản; request không token nhận 403 HTML từ Cloudflare (chưa rõ chặn client lạ hay theo vùng). → **Tùy chọn thử nghiệm ở #5**, không phải nguồn cốt lõi.
- **VNDIRECT** — không tìm thấy API dữ liệu công khai có tài liệu cho nhà đầu tư cá nhân.
- **vnstock** — thư viện Python; giấy phép (theo tài liệu 3.2.x) giới hạn cá nhân/nghiên cứu/phi thương mại — phải kiểm tra file LICENSE hiện tại trước khi triển khai; nguồn VCI có thể trả 403 với IP cloud, KBS được khuyến nghị.
- Cần theo dõi: thông tin (chưa kiểm chứng) HOSE tạm ngừng cung cấp dữ liệu theo loại nhà đầu tư từ 01/09/2026 — kiểm tra ở #4.

## 3. Registry provider và Integrations backend

### 3.1 Python (`backend/analysis/app/providers/`)
```python
class MarketDataProvider(Protocol):
    id: str
    capabilities: set[Capability]   # QUOTE, CANDLE_1D, CANDLE_1M, SYMBOLS, DAILY_REFS,
                                    # CORPORATE_ACTIONS, FUNDAMENTALS, NEWS
    def config_schema() -> ProviderSchema
    async def configure(cfg: dict) -> None
    async def health() -> HealthResult
    async def get_quotes(symbols) -> list[Quote]
    async def get_candles(symbol, tf, start, end) -> list[Candle]
    async def list_symbols() -> list[Symbol]
    # ... theo capability
```
- Adapter có trong #3: `vnstock`, `rss`.
- Chỉ schema: `ssi_fastconnect` (`consumer_id`: secret, `consumer_secret`: secret, `private_key`: secret_multiline, `api_url`: url, `stream_url`: url); `ssi_mcp` (`oauth`, scope `market-data:read`).
- **Router:** chọn provider theo capability từ bảng định tuyến (chính → dự phòng); circuit breaker (5 lỗi/timeout trong 30s → mở; thử lại sau 60s).
- **Rate limit:** token bucket theo provider (vnstock mặc định 2 req/s); 403/429 → exponential backoff.

### 3.2 Go (sở hữu cấu hình và secret)
| Bảng | Cột |
|---|---|
| `core.integration_providers` | `id` PK, `category`, `enabled`, `schema jsonb`, `config jsonb` (không bí mật), `status`, `last_checked_at`, `last_latency_ms`, `last_error`, `updated_by`, `updated_at` |
| `core.integration_secrets` | (`provider_id`, `field`) PK, `ciphertext`, `nonce`, `last4`, `updated_at` |
| `core.integration_routes` | `capability` PK, `primary_provider`, `fallback_provider` |

- Mã hóa AES-256-GCM với `INTEGRATIONS_MASTER_KEY` (32 byte, `.env`). Sai khóa → lỗi rõ ràng, không trả dữ liệu rác. Secret không bao giờ trả về FE, chỉ `last4`.
- **Đăng ký schema:** Python gọi `RegisterProviders` khi khởi động; Go upsert `schema` → provider tự xuất hiện trên UI.
- **Cấp cấu hình:** `GetProviderConfig(provider_id)` trả cấu hình đã giải mã, chỉ mạng nội bộ; Python giữ trong bộ nhớ, không ghi đĩa/log.
- **Hot-reload:** lưu cấu hình → Redis Pub/Sub `integrations:changed {provider}` → Python lấy lại config → `configure()` → đóng client cũ êm.
- **Kiểm tra kết nối:** `POST /admin/integrations/{id}/test` → gRPC `TestProvider(id, draft_config)` → `health()`.
- **OAuth (cho `ssi_mcp` sau này):** Go chạy Authorization Code + PKCE, lưu refresh token như secret.
- Mọi thay đổi ghi `audit_logs`.

### 3.3 API admin
`GET /api/v1/admin/integrations` · `PUT /api/v1/admin/integrations/{id}` · `PATCH /api/v1/admin/integrations/{id}` (bật/tắt) · `POST /api/v1/admin/integrations/{id}/test` · `GET|PUT /api/v1/admin/integrations/routes` · `GET /api/v1/admin/ingestion-runs` · `POST /api/v1/admin/jobs/{job}/run`

## 4. Mô hình dữ liệu

Quy ước: giá là `bigint` VND (21150 = 21.150đ; hiển thị chia 1000); `timestamptz`, logic theo `Asia/Ho_Chi_Minh`; mỗi dòng dữ liệu có `source`.

| Bảng (`core`) | Cột chính | Ghi chú |
|---|---|---|
| `symbols` | `symbol` PK, `exchange`, `type`, `name`, `icb_code`, `listed_shares`, `status`, `updated_at` | |
| `trading_days` | `date` PK, `is_open`, `note` | lịch nghỉ lễ |
| `daily_refs` | (`date`, `symbol`) PK, `ref`, `ceiling`, `floor` | |
| `candles_1d` | (`symbol`, `date`) PK, `open`, `high`, `low`, `close`, `volume`, `value`, `source` | giá gốc; partition theo năm |
| `candles_1m` | (`symbol`, `ts`) PK, OHLCV, `source` | partition theo tháng; giữ 12 tháng |
| `corporate_actions` | `id`, `symbol`, `ex_date`, `type`, `ratio`, `value`, `source` | |
| `price_adjustments` | (`symbol`, `ex_date`) PK, `factor` | suy ra từ corporate_actions |
| `news` | `id`, `source`, `url` UNIQUE, `title`, `summary`, `published_at`, `content_hash` | |
| `news_symbols` | (`news_id`, `symbol`) PK, `match_type` | explicit / inferred |
| `watchlists` | (`user_id`, `symbol`) PK, `added_at` | UI ở #6 |
| `ingestion_runs` | `id`, `job`, `run_id`, `started_at`, `finished_at`, `status`, `rows`, `error` | |

- **Giá điều chỉnh** tính khi đọc (giá gốc × hệ số); mặc định chart và #4 dùng giá điều chỉnh. Nếu vnstock chỉ trả giá đã điều chỉnh: lưu dạng đó, đánh dấu, ghi chú — xác minh khi triển khai.
- **Redis:** `quote:<symbol>` (TTL 15s trong phiên, tới phiên sau ngoài giờ); `lock:quote:<symbol>` (5s).
- **Kiểu chuẩn hóa** trong `marketdata.proto`: `Symbol`, `Quote`, `Candle`, `DailyRef`, `CorporateAction`, `NewsItem`.

## 5. Job và luồng dữ liệu

### 5.1 Tiến trình
Container `analysis-worker` (cùng image `analysis`), APScheduler; mỗi job lấy Postgres advisory lock. Job chỉ chạy ngày `trading_days.is_open` (trừ `news_rss`, `sync_trading_days`).

| Job | Lịch (giờ VN) | Việc |
|---|---|---|
| `sync_symbols` | 07:30 | danh mục mã |
| `sync_corporate_actions` | 08:00 | sự kiện → tính lại `price_adjustments` |
| `sync_daily_refs` | 08:30 | TC/trần/sàn |
| `intraday_1m` | mỗi phút 09:00–11:30, 13:00–14:45 | nến 1m cho watchlist (`ListWatchlistSymbols`) |
| `eod_candles` | 15:30 | nến ngày toàn thị trường |
| `eod_reconcile` | 18:00 | lấy lại mã lỗi |
| `news_rss` | mỗi 5 phút 06:00–22:00 | RSS → chống trùng → gắn mã |
| `sync_trading_days` | ngày 1 hằng tháng | lịch nghỉ (seed + admin sửa tay) |

- `make backfill --from --symbols`: idempotent, tiếp tục được khi bị ngắt.
- Gắn mã tin: mã viết hoa có ngữ cảnh ("cổ phiếu HPG", "(HOSE: HPG)") + tên công ty; tin mơ hồ bỏ qua; #5 tinh chỉnh bằng LLM.

### 5.2 Ghi (Python → Go)
gRPC client-stream `IngestCandles` / `IngestQuotes` / `IngestNews` / `IngestSymbols`, lô 500 dòng, kèm `run_id`; Go `COPY` vào bảng tạm → upsert; lỗi lô → retry tối đa 3 lần.

### 5.3 Đọc giá khi cần
`GET /api/v1/quotes?symbols=` → Redis → thiếu → singleflight + `lock:quote` → gRPC `FetchQuotes` → router → provider → ghi Redis → trả về. Provider lỗi hết → trả cache cũ nhất kèm `stale: true` + `as_of`; statusbar (#2) hiện "dữ liệu trễ".

### 5.4 Giám sát
Trang admin hiển thị `ingestion_runs`; job lỗi 2 lần liên tiếp → `audit_logs` (+ thông báo khi kênh được chốt ở #1).

## 6. API thị trường (user đã đăng nhập)

| Method | Path | Mô tả |
|---|---|---|
| GET | `/api/v1/symbols?q=&exchange=&type=&cursor=` | tìm mã |
| GET | `/api/v1/symbols/{symbol}` | hồ sơ ngắn + TC/trần/sàn hôm nay |
| GET | `/api/v1/quotes?symbols=` | tối đa 50 mã, có `stale` |
| GET | `/api/v1/symbols/{symbol}/candles?tf=1m\|1d&from=&to=&adjusted=` | nến |
| GET | `/api/v1/symbols/{symbol}/corporate-actions` | sự kiện |
| GET | `/api/v1/news?symbol=&from=&cursor=` | tin |
| GET | `/api/v1/market/overview` | chỉ số + top tăng/giảm theo nến ngày gần nhất |
| GET/PUT/DELETE | `/api/v1/me/watchlist` | watchlist |

gRPC bổ sung — Go: `IngestCandles`, `IngestQuotes`, `IngestNews`, `IngestSymbols`, `RegisterProviders`, `GetProviderConfig`, `ListWatchlistSymbols`. Python: `FetchQuotes`, `TestProvider`, `RunJob`.

## 7. Chart (`frontend/app/src/features/chart/`)

- Lightweight Charts, theme từ token #2 (nền `surface`, lưới `border`, nến `mkt-up`/`mkt-down`, trục Roboto Mono 12px); ghi nguồn TradingView.
- Khung: 1m, 5m, 15m, 1h (gộp từ 1m); 1D, 1W, 1M (gộp từ 1D). Có volume.
- Chỉ báo hiển thị (MA, RSI, MACD, BB) tính ở FE bằng module TS thuần; chỉ báo cho tín hiệu tính ở #4.
- Nút làm mới; tự làm mới 60s khi mở trong phiên.
- Nhận hành động chatbot `open_chart`, `set_timeframe`, `toggle_indicator` (#2).

## 8. Kiểm thử

- **Python:** adapter với fixture response vnstock (không gọi mạng trong CI); router (failover, breaker, rate limit); gắn mã tin; lịch job với đồng hồ giả.
- **Go:** upsert nến idempotent; singleflight + cache quote; mã hóa/giải mã (sai khóa → lỗi); hot-reload qua Redis.
- **Contract:** gRPC `IngestCandles`, `FetchQuotes` Go ↔ Python.
- **Thủ công:** `make smoke-vnstock` chạy từ VPS staging để phát hiện chặn IP.
- **FE:** hàm chỉ báo so với giá trị chuẩn tính sẵn.

## 9. Tiêu chí hoàn thành

1. Backfill 5 năm nến ngày toàn thị trường; job EOD chạy đúng lịch, ghi `ingestion_runs`.
2. Nến 1m cho watchlist trong phiên.
3. `/quotes` có cache, singleflight, `stale`.
4. Chart: nến điều chỉnh, đủ khung, chỉ báo cơ bản, điều khiển được bằng hành động chatbot.
5. Tin RSS thu thập, chống trùng, gắn mã.
6. Integrations: vnstock + rss cấu hình, kiểm tra kết nối, hot-reload; SSI FastConnect + SSI MCP hiển thị "Chưa khả dụng" với form đúng schema.
7. Secret mã hóa bằng khóa master, không bao giờ về FE.

## 10. Câu hỏi còn mở

- Giấy phép vnstock hiện tại (kiểm tra trước khi triển khai).
- vnstock trả giá gốc hay đã điều chỉnh.
- Danh sách RSS cụ thể và điều khoản của từng nguồn.
