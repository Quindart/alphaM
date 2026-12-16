"""vnstock adapter (KBS/VCI), framework only: the client is injected, none is bundled.

Prices are in thousand VND, as vnstock returns them. The optional api_key is a secret.
"""

from __future__ import annotations

import functools
from collections.abc import Callable
from datetime import date, timedelta
from typing import Any, Protocol

from app.pipeline.values import Table, make_table
from app.providers.base import BaseProvider, Field, ProviderError, ProviderSchema
from app.providers.ratelimit import TokenBucket


class VnstockClient(Protocol):
    def history(self, symbol: str, start: date, end: date) -> list[dict[str, Any]]: ...
    def ratios(self, symbol: str, period: str) -> list[dict[str, Any]]: ...
    def group(self, name: str) -> list[str]: ...


def _no_client(source: str) -> VnstockClient:
    raise ProviderError("vnstock client chưa được cài")


def _safe_rows(fn: Callable[..., Any]) -> Callable[..., Any]:
    """Turn malformed library output (missing key, bad type) into a typed ProviderError."""
    @functools.wraps(fn)
    def wrapper(*args: Any, **kwargs: Any) -> Any:
        try:
            return fn(*args, **kwargs)
        except ProviderError:
            raise
        except (KeyError, ValueError, TypeError, IndexError, ArithmeticError) as e:
            raise ProviderError(f"vnstock trả dữ liệu không đúng định dạng: {type(e).__name__}") from e
    return wrapper


class VnstockProvider(BaseProvider):
    schema = ProviderSchema(
        id="vnstock", label="vnstock", category="market",
        capabilities=("quotes", "candles", "fundamentals", "group_symbols"),
        fields=(
            Field("source", "Nguồn dữ liệu", "enum", default="KBS", options=("KBS", "VCI"),
                  help="KBS ổn định hơn từ server; VCI có thể chặn IP cloud"),
            Field("rate_limit_per_s", "Giới hạn yêu cầu mỗi giây", "int", default=2),
            Field("api_key", "API key vnstock", "secret", help="Để trống để dùng nguồn miễn phí"),
        ),
    )

    def __init__(self, client_factory: Callable[[str], VnstockClient] | None = None,
                 today: Callable[[], date] = date.today) -> None:
        super().__init__()
        self._factory = client_factory or _no_client
        self._today = today
        self._client: VnstockClient | None = None
        self._bucket = TokenBucket(2)

    def _on_configure(self) -> None:
        self._client = None  # created lazily by _c()
        self._bucket = TokenBucket(float(self.cfg.get("rate_limit_per_s", 2)))

    @property
    def _label(self) -> str:
        return f"vnstock ({self.cfg.get('source', 'KBS')})"

    def _c(self) -> VnstockClient:
        if self._client is None:
            self._client = self._factory(str(self.cfg.get("source", "KBS")))
        return self._client

    def _call(self, what: str, fn: Callable[..., Any], *args: Any) -> Any:
        self._bucket.acquire()
        try:
            return fn(*args)
        except ProviderError:
            raise
        except Exception as e:  # library raises anything; never leak details
            raise ProviderError(f"vnstock lỗi khi lấy {what}: {type(e).__name__}") from e

    @_safe_rows
    def _history(self, sym: str, days: int) -> list[dict[str, Any]]:
        end = self._today()
        start = end - timedelta(days=int(days * 1.6) + 7)
        rows = self._call(sym, self._c().history, sym, start, end)
        return sorted(rows, key=lambda r: str(r["time"]))[-days:]

    @_safe_rows
    def health(self) -> None:
        self._history("VNINDEX", 2)

    @_safe_rows
    def quotes(self, symbols: list[str]) -> Table:
        rows: list[dict[str, Any]] = []
        for sym in symbols:
            h = self._history(sym, 2)
            if not h:
                continue
            last = h[-1]
            prev = h[-2]["close"] if len(h) > 1 else None
            chg = round((last["close"] - prev) / prev * 100, 2) if prev else None
            rows.append({"symbol": sym, "date": str(last["time"])[:10], "price": last["close"], "change_pct": chg,
                         "volume": last["volume"]})
        as_of = max((r["date"] for r in rows), default="")
        return make_table("quotes", rows, self._label, as_of)

    @_safe_rows
    def candles(self, symbols: list[str], days: int) -> Table:
        rows: list[dict[str, Any]] = []
        for sym in symbols:
            for r in self._history(sym, days):
                rows.append({"symbol": sym, "date": str(r["time"])[:10], "open": r["open"], "high": r["high"],
                             "low": r["low"], "close": r["close"], "volume": r["volume"]})
        as_of = max((r["date"] for r in rows), default="")
        return make_table("candles", rows, self._label, as_of)

    @_safe_rows
    def fundamentals(self, symbols: list[str], period: str) -> Table:
        rows: list[dict[str, Any]] = []
        for sym in symbols:
            for r in self._call(sym, self._c().ratios, sym, period):
                rows.append({"symbol": sym, "period": r["period"], "metric": r["metric"], "value": r["value"]})
        return make_table("fundamentals", rows, self._label)

    @_safe_rows
    def group_symbols(self, group: str) -> list[str]:
        return list(self._call(group, self._c().group, group))
