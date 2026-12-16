# AlphaM — Dự án con #4: Quant Engine — Design Spec

- **Ngày:** 2026-12-15
- **Trạng thái:** Đã duyệt thiết kế, chờ review spec
- **Phụ thuộc:** #1, #2, #3
- **Vai trò dẫn:** Senior Quant Trader (+ Python Finance, Go Backend, Frontend)
- **Phạm vi:** luật thị trường VN, chỉ báo, chiến lược, chấm điểm, phân vùng, điểm rủi ro, backtest, kế hoạch giao dịch, nhật ký, cảnh báo
- **Không thuộc phạm vi:** mô hình ML (để sau, cắm vào như một chiến lược), đặt lệnh thật, phân tích tin/LLM (#5), thông báo ngoài app

## 1. Quyết định đã chốt

| Chủ đề | Quyết định |
|---|---|
| Khung nắm giữ | Swing 2–6 tuần, nến ngày/tuần |
| Mô hình | Thư viện chiến lược theo luật + backtest; điểm tổng hợp có trọng số theo backtest |
| Phân vùng | 2 chiều: nhóm đặc tính + vùng trạng thái giá |
| Kế hoạch | Đầy đủ (vốn, % rủi ro, khối lượng, T+2.5, phí/thuế) + nhật ký + cảnh báo |
| Engine | Tự viết, vector hóa pandas/numpy; cùng code cho quét hằng ngày và backtest |
| Chatbot | Chỉ đề xuất kế hoạch; user bấm mới lưu (giữ quyết định mức A ở #2) |

## 2. Kiến trúc

`backend/analysis/app/quant/`: `rules/`, `data/`, `indicators/`, `strategies/`, `zoning/`, `risk/`, `scoring/`, `backtest/`, `planning/`.
- Python tính; Go lưu kết quả vào `core` và phục vụ API (gRPC `IngestQuantResults`, `RunBacktest`, `PreviewPlan`).
- Chạy trong `analysis-worker` (job) và `analysis` (theo yêu cầu).

## 3. Luật thị trường (cấu hình có phiên bản)

Bảng `core.market_rules(version, effective_from, rules jsonb, source_note, created_by)`; admin sửa qua UI; backtest dùng phiên bản hiệu lực tại từng ngày.

Giá trị ban đầu (**phải đối chiếu quy chế HOSE/HNX hiện hành, đặc biệt sau khi vận hành KRX, và ghi nguồn trước khi triển khai**):
```jsonc
{
  "settlement_days": 2.5,
  "lot_size": 100,
  "price_band": {"HOSE": 0.07, "HNX": 0.10, "UPCOM": 0.15},
  "tick_size": {"HOSE": [[0,10000,10],[10000,50000,50],[50000,null,100]],
                "HNX": [[0,null,100]], "UPCOM": [[0,null,100]]},
  "sell_tax": 0.001,
  "sessions": {"HOSE": [["09:00","09:15","ATO"],["09:15","11:30","CONT"],
                        ["13:00","14:30","CONT"],["14:30","14:45","ATC"]]}
}
```

Cài đặt user `core.user_trading_settings`: `capital`, `risk_per_trade` (1%), `max_position_pct` (20%), `max_positions` (6), `buy_fee_pct`, `sell_fee_pct` (user nhập theo CTCK).

## 4. Chiến lược

```python
class Strategy(Protocol):
    id: str; version: str; params: dict; min_history: int
    def signals(df: Frame, ctx: MarketContext) -> SignalFrame
    # setup, trigger, strength 0–100, entry_zone, stop, invalidation, reasons[]
```

| id | Setup | Trigger | Stop gợi ý |
|---|---|---|---|
| `minervini_vcp` | Trend Template (giá > MA50 > MA150 > MA200, MA200 dốc lên, ≤ 25% dưới đỉnh 52 tuần, RS ≥ 70); ≥ 2 nhịp co hẹp | đóng cửa vượt pivot, vol ≥ 1.5× TB50 | dưới đáy nhịp co cuối |
| `canslim_rs_breakout` | RS ≥ 80, nền 5–15 tuần, sâu ≤ 33% | breakout nền + volume | 7–8% hoặc dưới nền |
| `darvas_box` | hộp giá (đỉnh giữ 3 phiên) | đóng cửa vượt đỉnh hộp | đáy hộp |
| `donchian_breakout` | — | vượt kênh 20 phiên, xu hướng 50 phiên tăng | 2×ATR(20) |
| `ma_pullback` | MA20 > MA50, giá về MA20/MA50 | nến đảo chiều tăng tại MA | dưới MA50 / 1.5×ATR |
| `rsi2_reversion` | giá > MA200, RSI(2) < 10 | đóng cửa trên MA5 | 2×ATR; thoát RSI(2) > 70 |

- **RS rating:** phân vị hiệu suất có trọng số 3/6/9/12 tháng trên toàn thị trường, tính theo từng ngày.
- **Regime:** `Tăng` (VN-Index > MA50 > MA200 và ≥ 50% mã trên MA50) / `Trung tính` / `Giảm`. `Giảm` → breakout × 0.5 và không tạo kế hoạch mới (cấu hình được).

## 5. Chấm điểm tổng hợp

```
score = Σ_s  w_s × strength_s × trigger/setup_factor × regime_factor
w_s   = expectancy (R) backtest rolling 24 tháng, chuẩn hóa;
        < 30 giao dịch hoặc expectancy ≤ 0 → w_s = 0
```
Chỉ chấm mã đã qua lọc nhóm (loại thanh khoản kém). Đầu ra: top N + `reasons` để chatbot (#5) diễn giải.

## 6. Phân vùng

**Nhóm đặc tính (hằng tuần):** Bluechip (VN30 hoặc top 30 vốn hóa) · Midcap (top 31–150, GTGD TB20 ≥ ngưỡng) · Penny (giá < 10.000đ hoặc biến động 20 phiên top 10%) · Thanh khoản kém (GTGD TB20 < 3 tỷ, tham số) → loại khỏi gợi ý.

**Vùng trạng thái (hằng ngày, Weinstein):** Dẫn dắt (giá > MA150 dốc lên, RS ≥ 70) · Tích lũy (MA150 đi ngang, biên độ 20 phiên co hẹp) · Suy yếu (giá < MA50 hoặc MA150 đi ngang sau tăng) · Downtrend (giá < MA150 dốc xuống). Độ trễ 3 phiên khi đổi vùng. Gợi ý chỉ từ Dẫn dắt và Tích lũy.

## 7. Điểm rủi ro ngắn hạn (0–100)

| Thành phần | Đo | Trọng số |
|---|---|---|
| Biến động | ATR(14)/giá, phân vị | 25% |
| Thanh khoản | GTGD TB20 vs khối lượng kế hoạch | 20% |
| Gap/biên độ | số phiên chạm trần/sàn 60 phiên, gap > 3% | 15% |
| Khoảng cách stop | % tới stop gợi ý | 15% |
| Xu hướng | vùng trạng thái | 15% |
| Sự kiện | GDKHQ/ĐHCĐ/KQKD trong 10 phiên | 10% |

Mức: Thấp < 35 · Trung bình 35–65 · Cao > 65. Hiển thị đơn sắc + chữ.

## 8. Backtest

Gọi đúng `signals()` của chiến lược; dùng luật hiệu lực theo ngày.

| Tình huống | Mô phỏng |
|---|---|
| Tín hiệu | tại đóng cửa `t` → lệnh cho `t+1` |
| Mua | giới hạn tại cận trên vùng mua; khớp nếu `low ≤ giá`, giá = `min(open, giá)`, làm tròn bước giá |
| Mở cửa vượt vùng | bỏ lệnh |
| Mở và đóng ở giá trần | không mua được |
| T+2.5 | bán sớm nhất phiên T+2 tại đóng cửa nếu điều kiện thoát xảy ra trong T+2; từ T+3 thoát trong phiên |
| Cắt lỗ | `low ≤ stop` → `min(open, stop)` |
| Trắng bên mua ở sàn (`high == low == floor`) | không bán được, dời sang phiên sau |
| Khối lượng | lô 100, ≤ 10% khối lượng phiên, khớp một phần |
| Chi phí | phí mua/bán, thuế bán; cổ tức tiền mặt cộng vào tiền mặt ngày GDKHQ |

- Danh mục: 1% rủi ro/lệnh, ≤ 20%/mã, ≤ 6 vị thế; nhiều tín hiệu → ưu tiên theo `score`.
- Chống sai lệch: không look-ahead; RS/nhóm tính theo ngày lịch sử; dùng mã đã hủy niêm yết nếu nguồn có (nếu không, báo cáo ghi rõ survivorship bias); walk-forward 3 năm tối ưu / 2 năm kiểm tra, lưới tham số nhỏ, luôn hiển thị in-sample và out-of-sample.
- Chỉ số: CAGR, max DD, Sharpe, Sortino, win rate, R trung bình, expectancy (R), profit factor, số giao dịch, thời gian nắm giữ TB, % exposure, so với VN-Index buy & hold.
- Bảng: `core.backtest_runs(id, strategy_ids, params, period, rules_version, status, progress, metrics jsonb, created_by)`, `core.backtest_trades(run_id, symbol, entry_date, entry_price, exit_date, exit_price, qty, pnl, r_multiple, exit_reason)`, `core.backtest_equity(run_id, date, equity, drawdown)`.

## 9. Kế hoạch giao dịch

**Tạo:** từ gợi ý ([Lập kế hoạch]), từ panel chi tiết mã, hoặc thẻ `/plan` của chatbot ([Lưu kế hoạch] do user bấm).

**Tính (`quant/planning/`):**
```
entry_zone  = theo chiến lược, làm tròn bước giá, trong biên độ
stop        = stop chiến lược, kẹp [3%, 10%] dưới entry
risk/share  = entry_hi − stop + phí ước tính
qty         = floor(capital × risk_per_trade / risk/share; lô 100)
              ≤ capital × max_position_pct / entry_hi
              ≤ 10% GTGD TB20
tp1, tp2    = 2R, 3R (cảnh báo nếu kháng cự gần hơn làm R:R < 2)
earliest_sell = ngày giao dịch thứ 2 sau ngày khớp (trading_days + luật)
expected    = P/L sau phí mua, phí bán, thuế
```
Chặn khi: qty < 100, R:R < 1.5, đã đủ số vị thế, mã thanh khoản kém — luôn nêu lý do.

**Dữ liệu:**
| Bảng | Cột |
|---|---|
| `trade_plans` | `id`, `user_id`, `symbol`, `strategy_id`, `signal_id?`, `status`, `entry_lo`, `entry_hi`, `stop`, `tp1`, `tp2`, `qty`, `risk_amount`, `expected jsonb`, `rules_version`, `expires_at`, `note`, timestamps |
| `trade_fills` | `id`, `plan_id`, `side`, `date`, `price`, `qty`, `fee`, `tax` |
| `plan_events` | `id`, `plan_id`, `type`, `payload`, `created_at` |
| `alerts` | `id`, `user_id`, `plan_id?`, `symbol`, `type`, `message`, `read_at`, `created_at` |

**Vòng đời:** Nháp → Đang theo dõi → Đã vào lệnh → Đã đóng; hoặc Đã hủy (user hủy / 10 phiên không khớp / setup bị phá). Nhiều lần khớp, bán từng phần; đổi stop ghi `plan_events`.

**Cảnh báo** (sau EOD + khi user mở mã): `entry_touched`, `stop_hit`, `tp1_hit`, `tp2_hit`, `sellable`, `setup_invalidated`, `event_upcoming` (5 phiên), `zone_changed` (mã đang nắm giữ sang Suy yếu/Downtrend). Hiển thị chuông trên topbar.

**Thống kê nhật ký:** theo chiến lược và tổng: win rate, R TB, expectancy, thời gian nắm giữ, mức tuân thủ kế hoạch, so với backtest.

## 10. Job

| Job | Lịch | Việc |
|---|---|---|
| `quant_daily` | 16:15 ngày giao dịch | chỉ báo → RS → regime → vùng → tín hiệu → điểm → rủi ro → cảnh báo |
| `quant_reconcile` | 18:30 | chạy lại cho mã bổ sung |
| `zoning_weekly` | Thứ Bảy 08:00 | nhóm đặc tính |
| `backtest_weekly` | Chủ nhật 02:00 | backtest 24 tháng → cập nhật `w_s` |

Bảng kết quả: `core.signals(date, symbol, strategy_id, setup, trigger, strength, entry_lo, entry_hi, stop, reasons jsonb)`, `core.scores(date, symbol, score, rank, breakdown jsonb)`, `core.zones(date, symbol, group, zone)`, `core.risk_scores(date, symbol, score, level, components jsonb)`, `core.market_regime(date, regime, breadth)`.

## 11. API

| Method | Path | Quyền |
|---|---|---|
| GET | `/api/v1/quant/ideas?date=&group=&zone=&strategy=&limit=` | user |
| GET | `/api/v1/quant/symbols/{symbol}` | user |
| GET | `/api/v1/quant/regime` | user |
| GET | `/api/v1/quant/strategies` | user |
| GET/PUT | `/api/v1/me/trading-settings` | user |
| POST | `/api/v1/plans/preview` | user |
| GET/POST | `/api/v1/plans` | user (của mình) |
| GET/PATCH/DELETE | `/api/v1/plans/{id}` | user (của mình) |
| POST | `/api/v1/plans/{id}/fills` | user |
| GET | `/api/v1/journal/stats?strategy=&from=&to=` | user |
| GET | `/api/v1/alerts` · POST `/api/v1/alerts/read` | user |
| POST | `/api/v1/backtests` | admin |
| GET | `/api/v1/backtests`, `/api/v1/backtests/{id}` (+ `/trades`, `/equity`) | user |
| GET/PUT | `/api/v1/admin/market-rules` | admin |
| GET/PUT | `/api/v1/admin/strategies/{id}/params` | admin |

## 12. UI

| Trang | Nội dung |
|---|---|
| `/app/ideas` | badge regime; DataTable gợi ý (mã, nhóm, vùng, điểm, rủi ro, chiến lược, lý do); lọc; [Lập kế hoạch] |
| Panel chi tiết mã | khối Quant (vùng, điểm, rủi ro phân rã, tín hiệu); entry/stop/TP trên chart |
| `/app/plans` | tab trạng thái; form (preview); nhập khớp; timeline `plan_events` |
| `/app/journal` | thống kê, phân phối R, tuân thủ, so với backtest |
| `/app/backtests` | danh sách; chi tiết đường vốn vs VN-Index, drawdown, chỉ số, giao dịch |
| `/app/admin/quant` | luật thị trường (phiên bản), tham số chiến lược |
| `/app/settings/trading` | vốn, % rủi ro, giới hạn, phí |

- Registry chatbot thêm `filter_ideas {group?, zone?, strategy?}` (đã cập nhật spec #2).
- Mọi trang có gợi ý: "Thông tin tham khảo, không phải khuyến nghị đầu tư."

## 13. Kiểm thử

- Chỉ báo so với fixture tham chiếu (tạo bằng TA-Lib, không phụ thuộc runtime).
- Property test không look-ahead cho mọi chiến lược.
- Engine backtest: một test cho mỗi luật khớp (trần, sàn, gap qua stop, T+2.5 qua cuối tuần/lễ, bước giá, khớp một phần, phí/thuế).
- Kế hoạch: công thức khối lượng, trường hợp bị chặn, `earliest_sell` qua Tết.
- Go: vòng đời kế hoạch, cô lập dữ liệu giữa user, P/L từ fills.
- Hồi quy: backtest cố định 2 năm × 30 mã; lệch chỉ số → fail.

## 14. Tiêu chí hoàn thành

1. 6 chiến lược + regime + RS rating chạy trong `quant_daily`.
2. Phân vùng 2 chiều và điểm rủi ro có phân rã.
3. Backtest theo luật VN, walk-forward, đủ chỉ số; job tuần cập nhật trọng số.
4. Trang ideas, plans, journal, backtests hoạt động; cảnh báo trong app.
5. Luật thị trường có phiên bản, đã đối chiếu quy chế hiện hành, có ghi nguồn.

## 15. Câu hỏi còn mở

- Xác minh luật hiện hành (chu kỳ thanh toán sau KRX, bước giá, biên độ, thuế, phiên).
- Thông tin (chưa kiểm chứng) HOSE ngừng cung cấp dữ liệu theo loại nhà đầu tư từ 01/09/2026 — không chiến lược nào trong #4 phụ thuộc dữ liệu này.
- vnstock có trả mã đã hủy niêm yết hay không (survivorship bias).
