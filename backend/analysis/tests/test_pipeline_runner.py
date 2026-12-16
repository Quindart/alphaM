import threading
import time

import pytest
from pydantic import BaseModel, ConfigDict

from app.pipeline import graph as G
from app.pipeline.runner import Done, InvalidGraph, NodeFinished, NodeStarted, Output, Runner
from app.pipeline.spec import BLOCK, TABLE, NodeDef, NodeError, Port, RunContext
from app.pipeline.values import Table, make_table


class Cfg(BaseModel):
    model_config = ConfigDict(extra="forbid")
    mode: str = "ok"


def src(inputs, cfg, ctx):
    if cfg.mode == "fail":
        raise NodeError("nguồn lỗi")
    if cfg.mode == "slow":
        time.sleep(0.5)
    if cfg.mode == "boom":
        raise RuntimeError("secret detail")
    return {"out": make_table("table", [{"v": 1}, {"v": 2}], source="t")}


def double(inputs, cfg, ctx):
    t: Table = inputs["in"]
    return {"out": make_table("table", [{"v": r["v"] * 2} for r in t.rows], source=t.source)}


def out(inputs, cfg, ctx):
    return {BLOCK: {"type": "table", "rows": inputs["in"].rows}}


NODES = {
    "src": NodeDef("src", "source", "S", (), (Port("out", TABLE),), Cfg, src),
    "dbl": NodeDef("dbl", "process", "D", (Port("in", TABLE),), (Port("out", TABLE),), Cfg, double),
    "out": NodeDef("out", "output", "O", (Port("in", TABLE),), (), Cfg, out),
}


def graph(*chains):
    nodes, edges = [], []
    for i, (mode, steps) in enumerate(chains):
        nodes.append({"id": f"s{i}", "type": "src", "config": {"mode": mode}})
        prev = f"s{i}"
        for j, t in enumerate(steps):
            nid = f"{t}{i}{j}"
            nodes.append({"id": nid, "type": t})
            edges.append({"id": f"e{i}{j}", "from": {"node": prev, "port": "out"}, "to": {"node": nid, "port": "in"}})
            prev = nid
    return G.parse({"nodes": nodes, "edges": edges})


def test_runs_in_order_and_emits_blocks():
    events = []
    res = Runner(NODES).run(graph(("ok", ["dbl", "out"])), RunContext(), events.append)
    assert res.status == "ok"
    assert res.blocks == [("out01", {"type": "table", "rows": [{"v": 2}, {"v": 4}]})]
    kinds = [type(e).__name__ for e in events]
    assert kinds[0] == "NodeStarted" and kinds[-1] == "Done"
    assert any(isinstance(e, Output) for e in events)
    fin = next(e for e in events if isinstance(e, NodeFinished) and e.node_id == "dbl00")
    assert fin.status == "ok" and fin.rows == 2 and fin.preview["rows"][0] == {"v": 2}


def test_failed_branch_skips_dependents_but_other_branch_runs():
    events = []
    res = Runner(NODES).run(graph(("fail", ["dbl", "out"]), ("ok", ["out"])), RunContext(), events.append)
    assert res.status == "partial"
    assert res.nodes["s0"] == {"status": "error", "ms": res.nodes["s0"]["ms"], "rows": 0, "error": "nguồn lỗi"}
    assert res.nodes["dbl00"]["status"] == "skipped" and res.nodes["out01"]["status"] == "skipped"
    assert res.nodes["out10"]["status"] == "ok"


def test_unexpected_exception_is_hidden_and_all_failed_is_error():
    res = Runner(NODES).run(graph(("boom", ["out"])), RunContext())
    assert res.status == "error" and res.nodes["s0"]["error"] == "lỗi nội bộ"


def test_node_timeout():
    res = Runner(NODES, node_timeout=0.1).run(graph(("slow", ["out"])), RunContext())
    assert res.nodes["s0"]["error"] == "quá thời gian" and res.status == "error"


def test_cancel_before_start():
    ctx = RunContext()
    ctx.cancel.set()
    events = []
    res = Runner(NODES).run(graph(("ok", ["out"])), ctx, events.append)
    assert res.status == "cancelled" and isinstance(events[-1], Done) and events[-1].status == "cancelled"
    assert not any(isinstance(e, NodeStarted) for e in events)


def test_invalid_graph_raises():
    with pytest.raises(InvalidGraph) as err:
        Runner(NODES).run(G.parse({"nodes": [{"id": "o", "type": "out"}]}), RunContext())
    assert err.value.errors[0].message == "thiếu đầu vào bắt buộc"


def test_parallel_within_layer():
    started = threading.Barrier(2, timeout=2)

    def wait(inputs, cfg, ctx):
        started.wait()
        return {"out": make_table("table", [{"v": 1}])}

    nodes = dict(NODES, src=NodeDef("src", "source", "S", (), (Port("out", TABLE),), Cfg, wait))
    assert Runner(nodes).run(graph(("ok", ["out"]), ("ok", ["out"])), RunContext()).status == "ok"
