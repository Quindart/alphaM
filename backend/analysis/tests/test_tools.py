import json

from app.agent.tools import TOOL_DEFS, TurnCache, run_tool


def calc(cache, tid="tu1"):
    return run_tool("calculator", tid, {"items": [{"label": "Q1", "expr": "1200*1.1"}, {"label": "Q2", "expr": "sqrt(16)+round(2.345, 2)"}]}, cache)


def test_tool_defs_are_strict():
    for t in TOOL_DEFS:
        assert t["strict"] is True and t["input_schema"]["additionalProperties"] is False
        assert t["eager_input_streaming"] is True


def test_calculator_computes_and_caches():
    cache = TurnCache()
    out = calc(cache)
    assert not out.is_error and out.block is None
    data = json.loads(out.content)
    assert data["source_ref"] == "tu1"
    assert data["rows"] == [{"label": "Q1", "value": 1320.0}, {"label": "Q2", "value": 6.35}]
    assert cache["tu1"] == data["rows"]


def test_calculator_rejects_unsafe_expressions():
    for expr in ["__import__('os')", "a+1", "2**1000000", "().__class__", "open('x')", "1/0"]:
        out = run_tool("calculator", "t", {"items": [{"label": "x", "expr": expr}]}, TurnCache())
        assert out.is_error, expr


def test_show_chart_builds_block_from_cached_rows():
    cache = TurnCache()
    calc(cache)
    out = run_tool("show_chart", "tu2", {"kind": "bar", "title": "Doanh thu", "source_ref": "tu1", "x": "label", "y": ["value"], "unit": "tỷ"}, cache)
    assert not out.is_error and out.block["type"] == "chart" and out.block["v"] == 1
    p = out.block["payload"]
    assert p["kind"] == "bar" and p["series"] == [{"name": "value", "points": [{"x": "Q1", "y": 1320.0}, {"x": "Q2", "y": 6.35}]}]
    assert p["y"]["unit"] == "tỷ" and "asof" in p and p["source"]
    assert "Đã hiển thị" in out.content and "1320" not in out.content


def test_show_chart_rejects_unknown_ref_and_fields():
    cache = TurnCache()
    calc(cache)
    bad = [
        {"kind": "bar", "title": "x", "source_ref": "nope", "x": "label", "y": ["value"]},
        {"kind": "bar", "title": "x", "source_ref": "tu1", "x": "missing", "y": ["value"]},
        {"kind": "line", "title": "x", "source_ref": "tu1", "x": "value", "y": ["label"]},
        {"kind": "radar", "title": "x", "source_ref": "tu1", "x": "label", "y": ["value"]},
        {"kind": "bar", "title": "x", "source_ref": "tu1", "x": "label", "y": ["value"], "extra": 1},
    ]
    for inp in bad:
        out = run_tool("show_chart", "t", inp, cache)
        assert out.is_error and out.block is None, inp


def test_show_table_projects_columns():
    cache = TurnCache()
    calc(cache)
    out = run_tool("show_table", "tu3", {"title": "Bảng", "source_ref": "tu1",
                                          "columns": [{"key": "label", "label": "Quý", "type": "text"},
                                                      {"key": "value", "label": "Giá trị", "type": "number"}]}, cache)
    assert not out.is_error and out.block["type"] == "table"
    assert out.block["payload"]["rows"] == [{"label": "Q1", "value": 1320.0}, {"label": "Q2", "value": 6.35}]
    out = run_tool("show_table", "t", {"title": "B", "source_ref": "tu1", "columns": [{"key": "zzz", "label": "Z", "type": "text"}]}, cache)
    assert out.is_error


def test_unknown_tool():
    assert run_tool("rm_rf", "t", {}, TurnCache()).is_error


def test_strict_tool_schemas_avoid_unsupported_keywords():
    from app.agent.tools import TOOL_DEFS

    def walk(node):
        if isinstance(node, dict):
            assert "maxItems" not in node
            assert node.get("minItems", 0) in (0, 1)
            for v in node.values():
                walk(v)
        elif isinstance(node, list):
            for v in node:
                walk(v)

    for d in TOOL_DEFS:
        walk(d["input_schema"])
