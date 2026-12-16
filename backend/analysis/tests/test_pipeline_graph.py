import pytest
from pydantic import BaseModel, ConfigDict

from app.pipeline import graph as G
from app.pipeline.spec import ANY, CANDLES, QUOTES, TABLE, TEXT, NodeDef, Port, compatible
from app.pipeline.values import MAX_ROWS, Table, make_table, preview


class Empty(BaseModel):
    model_config = ConfigDict(extra="forbid")


class N(BaseModel):
    model_config = ConfigDict(extra="forbid")
    n: int = 1


def _run(inputs, cfg, ctx):
    return {}


NODES = {
    "src": NodeDef("src", "source", "Nguồn", (), (Port("quotes", QUOTES), Port("candles", CANDLES)), N, _run),
    "proc": NodeDef("proc", "process", "Xử lý", (Port("in", TABLE),), (Port("out", TABLE),), Empty, _run),
    "only_candles": NodeDef("only_candles", "process", "Nến", (Port("in", CANDLES),), (Port("out", TABLE),), Empty, _run),
    "ai": NodeDef("ai", "ai", "AI", (Port("data", ANY, multi=True),), (Port("text", TEXT),), Empty, _run),
    "out": NodeDef("out", "output", "Ra", (Port("in", TABLE),), (), Empty, _run),
}


def g(nodes, edges):
    return G.parse({"nodes": [{"id": i, "type": t} for i, t in nodes],
                    "edges": [{"id": f"e{k}", "from": {"node": a, "port": ap}, "to": {"node": b, "port": bp}}
                              for k, (a, ap, b, bp) in enumerate(edges)]})


def test_compatible():
    assert compatible(QUOTES, TABLE) and compatible(CANDLES, ANY) and compatible(TABLE, TABLE)
    assert not compatible(QUOTES, CANDLES) and not compatible(TEXT, TABLE) and not compatible("params", ANY)


def test_valid_graph_and_layers():
    gr = g([("s", "src"), ("p", "proc"), ("o", "out")], [("s", "quotes", "p", "in"), ("p", "out", "o", "in")])
    assert G.validate(gr, NODES) == []
    assert G.layers(gr) == [["s"], ["p"], ["o"]]
    assert G.incoming(gr)["p"] == {"in": [("s", "quotes")]}


def test_type_mismatch_and_unknowns():
    gr = g([("s", "src"), ("c", "only_candles"), ("o", "out"), ("x", "nope")],
           [("s", "quotes", "c", "in"), ("c", "out", "o", "in"), ("s", "bad", "o", "in")])
    msgs = {(e.node_id, e.message) for e in G.validate(gr, NODES)}
    assert ("x", "loại node không tồn tại: nope") in msgs
    assert any(n == "c" and "không cắm được" in m for n, m in msgs)
    assert any(n == "s" and "cổng ra không tồn tại" in m for n, m in msgs)


def test_cycle_missing_input_double_wire_and_no_output():
    gr = g([("a", "proc"), ("b", "proc")], [("a", "out", "b", "in"), ("b", "out", "a", "in")])
    msgs = [e.message for e in G.validate(gr, NODES)]
    assert "pipeline có vòng" in msgs and "cần ít nhất một node đầu ra" in msgs
    gr = g([("o", "out")], [])
    assert [e.message for e in G.validate(gr, NODES)] == ["thiếu đầu vào bắt buộc"]
    gr = g([("s", "src"), ("t", "src"), ("o", "out")], [("s", "quotes", "o", "in"), ("t", "quotes", "o", "in")])
    assert "cổng chỉ nhận một dây" in [e.message for e in G.validate(gr, NODES)]


def test_multi_port_limit_and_bad_config_and_size():
    srcs = [(f"s{i}", "src") for i in range(9)]
    gr = g(srcs + [("a", "ai")], [(f"s{i}", "quotes", "a", "data") for i in range(9)])
    assert "tối đa 8 dây vào cổng này" in [e.message for e in G.validate(gr, NODES)]
    gr = G.parse({"nodes": [{"id": "s", "type": "src", "config": {"n": "x"}}], "edges": []})
    assert any(e.node_id == "s" and e.message.startswith("cấu hình không hợp lệ") for e in G.validate(gr, NODES))
    gr = g([(f"o{i}", "out") for i in range(31)], [])
    assert "tối đa 30 node" in [e.message for e in G.validate(gr, NODES)]


def test_parse_rejects_garbage_and_duplicate_ids():
    with pytest.raises(G.GraphParseError):
        G.parse("{not json")
    gr = g([("s", "src"), ("s", "out")], [])
    assert "id node bị trùng" in [e.message for e in G.validate(gr, NODES)]


def test_make_table_caps_rows_and_preview():
    t = make_table("table", [{"i": i} for i in range(MAX_ROWS + 5)], source="x")
    assert isinstance(t, Table) and len(t.rows) == MAX_ROWS and t.truncated
    assert preview(t, 2) == {"kind": "table", "columns": ["i"], "rows": [{"i": 0}, {"i": 1}], "source": "x",
                             "as_of": "", "stale": False, "truncated": True}
