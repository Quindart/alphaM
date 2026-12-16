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


def test_indicators_match_hand_values():
    xs = [1.0, 2, 3, 4, 5, 6]
    assert ind.sma(xs, 3) == [None, None, 2.0, 3.0, 4.0, 5.0]
    assert ind.ema([2.0, 4, 6], 2)[1:] == [3.0, 5.0]
    up = [float(i) for i in range(1, 20)]
    assert ind.rsi(up, 14)[-1] == 100.0
    mid, upper, lower = ind.bollinger([2.0, 2, 2], 3)
    assert (mid[-1], upper[-1], lower[-1]) == (2.0, 2.0, 2.0)
    m, s, h = ind.macd([float(i) for i in range(40)])
    assert m[-1] is not None and s[-1] is not None and abs(h[-1] - (m[-1] - s[-1])) < 1e-9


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
