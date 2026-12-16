import pytest

from app.expr import evaluate
from app.pipeline import indicators as ind
from app.pipeline.nodes import inputs, process
from app.pipeline.spec import RunContext, Services
from app.pipeline.values import Param, Symbols, make_table


def run(node, inputs_, cfg=None, ctx=None):
    return node.run(inputs_, node.config.model_validate(cfg or {}), ctx or RunContext())


def test_expr_with_names_and_rejects_attributes():
    assert evaluate("close * 2 + sqrt(16)", {"close": 3.0}) == 10.0
    with pytest.raises(ValueError):
        evaluate("__import__('os')")
    with pytest.raises(ValueError):
        evaluate("x + 1", {})


CLOSES = [44.34, 44.09, 44.15, 43.61, 44.33, 44.83, 45.10, 45.42, 45.84, 46.08,
          45.89, 46.03, 45.61, 46.28, 46.28, 46.00, 46.03, 46.41, 46.22, 45.64,
          46.21, 46.25, 45.71, 46.45, 45.78, 45.35, 44.03, 44.18, 44.22, 44.57,
          43.42, 42.66, 43.13, 43.50, 44.20, 44.75, 44.40, 43.90, 44.60, 45.30]


def naive_ema(xs, n):
    # independent: seed = SMA of first n, then alpha = 2/(n+1) recursion
    alpha = 2.0 / (n + 1)
    out = [None] * (n - 1)
    v = sum(xs[:n]) / n
    out.append(v)
    for x in xs[n:]:
        v = alpha * x + (1 - alpha) * v
        out.append(v)
    return out


def test_sma_and_ema_exact():
    assert ind.sma([1.0, 2, 3, 4, 5, 6], 3) == [None, None, 2.0, 3.0, 4.0, 5.0]
    assert ind.ema([2.0, 4, 6], 2)[1:] == [3.0, 5.0]
    got = ind.ema(CLOSES, 10)
    want = naive_ema(CLOSES, 10)
    for i in (9, 10, 25, len(CLOSES) - 1):
        assert got[i] == pytest.approx(want[i], abs=1e-6)


def test_rsi_wilder_exact():
    xs = CLOSES[:20]
    n = 14
    d = [xs[i] - xs[i - 1] for i in range(1, len(xs))]
    ag = sum(x for x in d[:n] if x > 0) / n
    al = sum(-x for x in d[:n] if x < 0) / n
    want = {n: 100 - 100 / (1 + ag / al)}
    for i in range(n, len(d)):
        ag = (ag * (n - 1) + max(d[i], 0)) / n
        al = (al * (n - 1) + max(-d[i], 0)) / n
        want[i + 1] = 100 - 100 / (1 + ag / al)
    got = ind.rsi(xs, n)
    assert got[:n] == [None] * n
    assert 0 < want[n] < 100 and want[n] != want[19]
    for i in (n, n + 2, 19):
        assert got[i] == pytest.approx(want[i], abs=1e-6)
    assert ind.rsi([float(i) for i in range(1, 20)], 14)[-1] == 100.0


def test_macd_exact():
    f, s = naive_ema(CLOSES, 12), naive_ema(CLOSES, 26)
    line = [None if a is None or b is None else a - b for a, b in zip(f, s)]
    vals = [v for v in line if v is not None]
    sig_vals = naive_ema(vals, 9)
    sig = [None] * 25 + sig_vals
    m, sg, h = ind.macd(CLOSES)
    assert m[24] is None and m[25] == pytest.approx(line[25], abs=1e-6)
    for i in (25, 30, 33, 34, len(CLOSES) - 1):
        assert m[i] == pytest.approx(line[i], abs=1e-6)
    assert sg[32] is None
    for i in (33, 36, len(CLOSES) - 1):
        assert sg[i] == pytest.approx(sig[i], abs=1e-6)
        assert h[i] == pytest.approx(line[i] - sig[i], abs=1e-6)
    assert line[-1] != sig[-1]


def test_bollinger_exact():
    import math
    mid, up, lo = ind.bollinger([1.0, 2, 3, 4, 5], 5)  # mean 3, population sd sqrt(2)
    assert mid[-1] == pytest.approx(3.0, abs=1e-6)
    assert up[-1] == pytest.approx(3 + 2 * math.sqrt(2), abs=1e-6)
    assert lo[-1] == pytest.approx(3 - 2 * math.sqrt(2), abs=1e-6)
    xs = CLOSES[:25]
    mid, up, lo = ind.bollinger(xs, 20, 2.0)
    assert mid[18] is None
    for i in (19, 22, 24):
        w = xs[i - 19:i + 1]
        mean = sum(w) / 20
        sd = (sum((x - mean) ** 2 for x in w) / 20) ** 0.5
        assert mid[i] == pytest.approx(mean, abs=1e-6)
        assert up[i] == pytest.approx(mean + 2 * sd, abs=1e-6)
        assert lo[i] == pytest.approx(mean - 2 * sd, abs=1e-6)


def test_param_node_coerces_and_requires():
    ctx = RunContext(params={"symbol": " hpg "})
    out = run(inputs.PARAM, {}, {"name": "symbol", "kind": "symbol"}, ctx)
    assert out == {"value": Param("HPG")}
    with pytest.raises(Exception, match="thiếu tham số days"):
        run(inputs.PARAM, {}, {"name": "days", "kind": "int"})
    assert run(inputs.PARAM, {}, {"name": "days", "kind": "int", "default": 30, "required": False}) == {"value": Param(30)}


def test_symbol_list_manual_param_and_preset():
    assert run(inputs.SYMBOL_LIST, {"params": None}, {"symbols": ["fpt", "HPG"]}) == {"symbols": Symbols(("FPT", "HPG"))}
    assert run(inputs.SYMBOL_LIST, {"params": Param("VNM,MWG")}, {}) == {"symbols": Symbols(("VNM", "MWG"))}

    class Prov:
        def group_symbols(self, group):
            return ["ACB", "BID"]

    class Reg:
        def get(self, pid):
            assert pid == "vnstock"
            return Prov()

    ctx = RunContext(services=Services(providers=Reg()))
    assert run(inputs.SYMBOL_LIST, {"params": None}, {"preset": "VN30"}, ctx) == {"symbols": Symbols(("ACB", "BID"))}


def candles():
    rows = [{"symbol": "A", "date": f"2026-01-{d:02d}", "close": float(d)} for d in range(1, 31)]
    return make_table("candles", rows, source="vnstock")


def test_indicator_node_latest_only():
    out = run(process.INDICATOR, {"candles": candles()},
              {"indicators": [{"kind": "sma", "period": 3}, {"kind": "rsi", "period": 14}], "latest_only": True})["table"]
    assert out.kind == "table" and out.source == "vnstock" and len(out.rows) == 1
    assert out.rows[0]["sma_3"] == 29.0 and out.rows[0]["rsi_14"] == 100.0


def test_filter_sort_join_compute():
    t = make_table("quotes", [{"symbol": "A", "chg": 2.0}, {"symbol": "B", "chg": -1.0}, {"symbol": "C", "chg": 5.0}])
    f = run(process.FILTER, {"table": t}, {"conditions": [{"column": "chg", "op": ">", "value": 0}]})["table"]
    assert [r["symbol"] for r in f.rows] == ["A", "C"]
    with pytest.raises(Exception, match="không có cột x"):
        run(process.FILTER, {"table": t}, {"conditions": [{"column": "x", "op": ">", "value": 0}]})
    s = run(process.SORT_TOP, {"table": t}, {"column": "chg", "desc": True, "limit": 2})["table"]
    assert [r["symbol"] for r in s.rows] == ["C", "A"]
    r = make_table("table", [{"symbol": "A", "chg": 9.0, "pe": 10.0}])
    j = run(process.JOIN, {"left": t, "right": r}, {})["table"]
    assert j.rows == [{"symbol": "A", "chg": 2.0, "r_chg": 9.0, "pe": 10.0}]
    c = run(process.COMPUTE, {"table": t}, {"column": "chg2", "expr": "chg * 2"})["table"]
    assert [row["chg2"] for row in c.rows] == [4.0, -2.0, 10.0]


def test_filter_null_cells_never_match_ordering_ops():
    t = make_table("indicators", [{"symbol": "A", "rsi": None}, {"symbol": "B", "rsi": 55.0}, {"symbol": "C", "rsi": 20.0}])
    gt = run(process.FILTER, {"table": t}, {"conditions": [{"column": "rsi", "op": ">", "value": 0}]})["table"]
    assert [r["symbol"] for r in gt.rows] == ["B", "C"]
    lt = run(process.FILTER, {"table": t}, {"conditions": [{"column": "rsi", "op": "<", "value": 100}]})["table"]
    assert [r["symbol"] for r in lt.rows] == ["B", "C"]
    ne = run(process.FILTER, {"table": t}, {"conditions": [{"column": "rsi", "op": "!=", "value": 55}]})["table"]
    assert [r["symbol"] for r in ne.rows] == ["A", "C"]


def test_filter_numeric_string_value_compares_numerically():
    t = make_table("q", [{"symbol": "A", "v": 5}, {"symbol": "B", "v": 50}])
    f = run(process.FILTER, {"table": t}, {"conditions": [{"column": "v", "op": ">", "value": "30"}]})["table"]
    assert [r["symbol"] for r in f.rows] == ["B"]
