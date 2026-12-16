"""Runs a validated graph layer by layer; nodes in one layer run in parallel."""

from __future__ import annotations

import dataclasses
import logging
import time
from collections.abc import Callable, Mapping
from concurrent.futures import Future, ThreadPoolExecutor
from concurrent.futures import TimeoutError as FutTimeout
from dataclasses import dataclass, field
from typing import Any

from app.pipeline import graph as G
from app.pipeline.spec import BLOCK, Cancelled, NodeDef, NodeError, RunContext
from app.pipeline.values import Table, make_table, preview, rows_of

log = logging.getLogger(__name__)


@dataclass(frozen=True)
class NodeStarted:
    node_id: str


@dataclass(frozen=True)
class NodeFinished:
    node_id: str
    status: str  # ok | error | skipped
    ms: int
    rows: int
    preview: Any
    error: str


@dataclass(frozen=True)
class Output:
    node_id: str
    block: dict[str, Any]


@dataclass(frozen=True)
class Done:
    status: str  # ok | partial | error | cancelled
    nodes: dict[str, dict[str, Any]]


Event = NodeStarted | NodeFinished | Output | Done


class InvalidGraph(Exception):
    def __init__(self, errors: list[G.GraphError]) -> None:
        super().__init__("invalid graph")
        self.errors = errors


@dataclass
class RunResult:
    status: str
    nodes: dict[str, dict[str, Any]] = field(default_factory=dict)
    blocks: list[tuple[str, dict[str, Any]]] = field(default_factory=list)
    values: dict[str, dict[str, Any]] = field(default_factory=dict)


def _cap(v: Any) -> Any:
    if isinstance(v, Table) and len(v.rows) > 5000:
        return make_table(v.kind, v.rows, v.source, v.as_of, v.stale)
    return v


class Runner:
    def __init__(self, nodes: Mapping[str, NodeDef], max_workers: int = 4, node_timeout: float = 20.0,
                 total_timeout: float = 60.0, clock: Callable[[], float] = time.monotonic) -> None:
        self._nodes = nodes
        self._workers = max_workers
        self._node_timeout = node_timeout
        self._total = total_timeout
        self._clock = clock

    def run(self, g: G.Graph, ctx: RunContext, emit: Callable[[Event], None] = lambda e: None) -> RunResult:
        errs = G.validate(g, self._nodes)
        if errs:
            raise InvalidGraph(errs)
        types = {n.id: n.type for n in g.nodes}
        cfgs = G.configs(g, self._nodes)
        inc = G.incoming(g)
        wanted: dict[str, set[str]] = {n.id: set() for n in g.nodes}
        for e in g.edges:
            wanted[e.from_.node].add(e.from_.port)
        res = RunResult(status="ok")
        deadline = self._clock() + self._total
        pool = ThreadPoolExecutor(max_workers=self._workers, thread_name_prefix="pipeline")
        try:
            for layer in G.layers(g):
                if ctx.cancel.is_set():
                    break
                futs: dict[str, tuple[Future, float]] = {}
                for nid in layer:
                    d = self._nodes[types[nid]]
                    inputs, blocked = self._gather(d, inc.get(nid, {}), res)
                    if blocked:
                        self._finish(res, emit, nid, "skipped", 0, 0, None, "")
                        continue
                    emit(NodeStarted(nid))
                    nctx = dataclasses.replace(ctx, node_id=nid, wanted=frozenset(wanted[nid]))
                    futs[nid] = (pool.submit(d.run, inputs, cfgs[nid], nctx), self._clock())
                for nid, (fut, start) in futs.items():
                    budget = min(self._node_timeout - (self._clock() - start), deadline - self._clock())
                    err, out = "", None
                    try:
                        out = fut.result(timeout=max(budget, 0.0))
                    except FutTimeout:
                        err = "quá thời gian"
                    except Cancelled:
                        err = "đã dừng"
                    except NodeError as e:
                        err = str(e)[:300]
                    except Exception:
                        log.exception("pipeline node %s failed", nid)
                        err = "lỗi nội bộ"
                    ms = int((self._clock() - start) * 1000)
                    if err:
                        self._finish(res, emit, nid, "error", ms, 0, None, err)
                        continue
                    outputs = {k: _cap(v) for k, v in (out or {}).items()}
                    block = outputs.pop(BLOCK, None)
                    res.values[nid] = outputs
                    first = next(iter(outputs.values()), None)
                    self._finish(res, emit, nid, "ok", ms, sum(rows_of(v) for v in outputs.values()), preview(first), "")
                    if block is not None:
                        res.blocks.append((nid, block))
                        emit(Output(nid, block))
        finally:
            pool.shutdown(wait=False, cancel_futures=True)
        res.status = self._status(res, ctx, len(g.nodes))
        emit(Done(res.status, res.nodes))
        return res

    def _gather(self, d: NodeDef, wires: dict[str, list[tuple[str, str]]], res: RunResult) -> tuple[dict[str, Any], bool]:
        inputs: dict[str, Any] = {}
        for p in d.inputs:
            vals = []
            for src, port in wires.get(p.name, []):
                if res.nodes.get(src, {}).get("status") != "ok":
                    return {}, True
                vals.append(res.values[src].get(port))
            inputs[p.name] = vals if p.multi else (vals[0] if vals else None)
        return inputs, False

    @staticmethod
    def _finish(res: RunResult, emit: Callable[[Event], None], nid: str, status: str, ms: int, rows: int,
                pv: Any, err: str) -> None:
        res.nodes[nid] = {"status": status, "ms": ms, "rows": rows, "error": err}
        emit(NodeFinished(nid, status, ms, rows, pv, err))

    @staticmethod
    def _status(res: RunResult, ctx: RunContext, total: int) -> str:
        if ctx.cancel.is_set():
            return "cancelled"
        if all(n["status"] == "ok" for n in res.nodes.values()) and len(res.nodes) == total:
            return "ok"
        return "partial" if res.blocks else "error"
