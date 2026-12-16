from datetime import date

import pytest

from app.providers.base import BaseProvider, Field, NotConfigured, ProviderError, ProviderSchema
from app.providers.cache import SourceCache
from app.providers.ratelimit import TokenBucket
from app.providers.registry import ProviderConfig, ProviderRegistry
from app.providers.vnstock_provider import VnstockProvider

DAYS = [f"2026-12-{d:02d}" for d in range(1, 16)]


class FakeClient:
    def __init__(self, source):
        self.source = source
        self.calls = []

    def history(self, symbol, start, end):
        self.calls.append(("history", symbol, start, end))
        if symbol == "BAD":
            raise KeyError("boom")
        return [{"time": d, "open": 10.0, "high": 11.0, "low": 9.0, "close": 10.0 + i, "volume": 100 * i}
                for i, d in enumerate(DAYS)]

    def ratios(self, symbol, period):
        return [{"period": "2026-Q3", "metric": "pe", "value": 8.5}]

    def group(self, name):
        return ["ACB", "BID"]


def provider():
    clients = []

    def factory(src):
        c = FakeClient(src)
        clients.append(c)
        return c

    p = VnstockProvider(client_factory=factory, today=lambda: date(2026, 12, 16))
    p.configure({"source": "VCI", "rate_limit_per_s": 100})
    return p, clients


def test_quotes_from_last_two_candles():
    p, clients = provider()
    t = p.quotes(["HPG"])
    assert clients[0].source == "VCI"
    assert t.kind == "quotes" and t.source == "vnstock (VCI)" and t.as_of == "2026-12-15"
    assert t.rows == [{"symbol": "HPG", "date": "2026-12-15", "price": 24.0, "change_pct": round(1 / 23 * 100, 2),
                       "volume": 1400}]


def test_candles_keep_last_n_days_and_wrap_errors():
    p, _ = provider()
    t = p.candles(["HPG"], 5)
    assert [r["date"] for r in t.rows] == DAYS[-5:] and t.rows[0]["symbol"] == "HPG"
    with pytest.raises(ProviderError, match="vnstock lỗi khi lấy BAD"):
        p.candles(["BAD"], 5)


def test_fundamentals_group_and_health():
    p, _ = provider()
    assert p.fundamentals(["FPT"], "quarter").rows == [{"symbol": "FPT", "period": "2026-Q3", "metric": "pe", "value": 8.5}]
    assert p.group_symbols("VN30") == ["ACB", "BID"]
    p.health()


def test_registry_states_and_test():
    reg = ProviderRegistry([VnstockProvider])
    assert reg.state("vnstock") == ("needs_key", "chưa nạp cấu hình")
    reg.apply([ProviderConfig("vnstock", True, {})])
    assert reg.state("vnstock")[0] == "ready"
    reg.apply([ProviderConfig("vnstock", False, {})])
    assert reg.state("vnstock")[0] == "disabled"
    with pytest.raises(NotConfigured, match="nguồn vnstock đang tắt"):
        reg.get("vnstock")
    with pytest.raises(NotConfigured, match="nguồn không tồn tại"):
        reg.get("nope")
    assert [s.id for s in reg.schemas()] == ["vnstock"]
    assert reg.schemas()[0].to_json()["fields"][0]["key"] == "source"


def test_default_factory_is_lazy_and_raises_when_no_client():
    p = VnstockProvider()
    p.configure({"source": "VCI"})  # must not create a client
    with pytest.raises(ProviderError, match="vnstock client chưa được cài"):
        p.quotes(["HPG"])


def test_client_created_lazily():
    p, clients = provider()
    assert clients == []
    p.group_symbols("VN30")
    assert len(clients) == 1


class KeyedProvider(BaseProvider):
    schema = ProviderSchema(id="keyed", label="Keyed", category="market", capabilities=("quotes",),
                            fields=(Field("api_key", "API key", "secret", required=True),))


class FreeProvider(BaseProvider):
    schema = ProviderSchema(id="free", label="Free", category="market", capabilities=("quotes",), fields=())


def routed():
    reg = ProviderRegistry([KeyedProvider, FreeProvider])
    reg.set_routes({"quotes": {"primary": "keyed", "fallback": "free"}})
    return reg


def test_route_uses_primary_when_ready():
    reg = routed()
    reg.apply([ProviderConfig("keyed", True, {"api_key": "k"}), ProviderConfig("free", True, {})])
    assert isinstance(reg.route("quotes"), KeyedProvider)


def test_route_falls_back_when_primary_needs_key():
    reg = routed()
    reg.apply([ProviderConfig("keyed", True, {}), ProviderConfig("free", True, {})])
    assert reg.state("keyed")[0] == "needs_key"
    assert isinstance(reg.route("quotes"), FreeProvider)


def test_route_not_configured_when_none_ready():
    reg = routed()
    reg.apply([ProviderConfig("keyed", True, {"api_key": ""}), ProviderConfig("free", False, {})])
    with pytest.raises(NotConfigured, match="chưa có nguồn khả dụng"):
        reg.route("quotes")
    with pytest.raises(NotConfigured, match="chưa có nguồn nào cho news"):
        reg.route("news")


def test_clearing_key_drops_to_needs_key():
    reg = routed()
    reg.apply([ProviderConfig("keyed", True, {"api_key": "k"}), ProviderConfig("free", True, {})])
    assert reg.state("keyed")[0] == "ready"
    reg.apply([ProviderConfig("keyed", True, {"api_key": ""}), ProviderConfig("free", True, {})])
    assert reg.state("keyed")[0] == "needs_key"
    assert isinstance(reg.route("quotes"), FreeProvider)
    with pytest.raises(NotConfigured):
        reg.get("keyed")


def test_token_bucket_waits():
    t = {"now": 0.0}
    slept = []

    def sleep(s):
        slept.append(s)
        t["now"] += s

    b = TokenBucket(rate=2, burst=1, clock=lambda: t["now"], sleep=sleep)
    b.acquire()
    b.acquire()
    assert slept == [0.5]


class FakeRedis:
    def __init__(self):
        self.data = {}

    def get(self, k):
        return self.data.get(k)

    def setex(self, k, ttl, v):
        self.data[k] = v


def test_cache_hits_and_marks_stale_on_failure():
    from app.pipeline.values import make_table
    r = FakeRedis()
    now = {"t": 1_800_000_000.0}
    c = SourceCache(r, clock=lambda: now["t"])
    calls = []

    def load():
        calls.append(1)
        return make_table("quotes", [{"symbol": "A"}], source="vnstock", as_of="2026-12-15")

    assert c.get_or_load(("vnstock", "quotes", ["A"]), load).rows == [{"symbol": "A"}]
    assert c.get_or_load(("vnstock", "quotes", ["A"]), load).rows == [{"symbol": "A"}]
    assert len(calls) == 1
    now["t"] += 10_000

    def fail():
        raise ProviderError("down")

    t = c.get_or_load(("vnstock", "quotes", ["A"]), fail)
    assert t.stale is True and t.rows == [{"symbol": "A"}]
