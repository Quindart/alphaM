"""Parse and check a pipeline graph; split it into layers that can run in parallel."""

from __future__ import annotations

import json
from collections.abc import Mapping
from dataclasses import dataclass
from typing import Any

from pydantic import BaseModel, ConfigDict, Field, ValidationError

from app.pipeline.spec import MAX_MULTI, NodeDef, compatible

MAX_NODES = 30


class GraphParseError(ValueError):
    pass


class PortRef(BaseModel):
    model_config = ConfigDict(extra="forbid")
    node: str
    port: str


class EdgeIn(BaseModel):
    model_config = ConfigDict(extra="forbid", populate_by_name=True)
    id: str
    from_: PortRef = Field(alias="from")
    to: PortRef


class NodeIn(BaseModel):
    model_config = ConfigDict(extra="forbid")
    id: str = Field(min_length=1, max_length=64)
    type: str
    config: dict[str, Any] = Field(default_factory=dict)
    position: dict[str, float] = Field(default_factory=dict)


class Graph(BaseModel):
    model_config = ConfigDict(extra="forbid")
    nodes: list[NodeIn]
    edges: list[EdgeIn] = Field(default_factory=list)


@dataclass(frozen=True)
class GraphError:
    node_id: str
    port: str
    message: str


def parse(raw: str | dict) -> Graph:
    try:
        data = json.loads(raw) if isinstance(raw, str) else raw
        return Graph.model_validate(data)
    except (ValueError, ValidationError) as e:
        raise GraphParseError(f"graph không hợp lệ: {type(e).__name__}") from e


def incoming(g: Graph) -> dict[str, dict[str, list[tuple[str, str]]]]:
    out: dict[str, dict[str, list[tuple[str, str]]]] = {n.id: {} for n in g.nodes}
    for e in g.edges:
        out.setdefault(e.to.node, {}).setdefault(e.to.port, []).append((e.from_.node, e.from_.port))
    return out


def _kahn(g: Graph) -> tuple[list[list[str]], set[str]]:
    ids = [n.id for n in g.nodes]
    deps: dict[str, set[str]] = {i: set() for i in ids}
    for e in g.edges:
        if e.to.node in deps and e.from_.node in deps:
            deps[e.to.node].add(e.from_.node)
    done: set[str] = set()
    layers: list[list[str]] = []
    while True:
        layer = [i for i in ids if i not in done and deps[i] <= done]
        if not layer:
            break
        layers.append(layer)
        done.update(layer)
    return layers, set(ids) - done


def layers(g: Graph) -> list[list[str]]:
    return _kahn(g)[0]


def configs(g: Graph, nodes: Mapping[str, NodeDef]) -> dict[str, BaseModel]:
    return {n.id: nodes[n.type].config.model_validate(n.config) for n in g.nodes}


def validate(g: Graph, nodes: Mapping[str, NodeDef]) -> list[GraphError]:
    errs: list[GraphError] = []
    if len(g.nodes) > MAX_NODES:
        errs.append(GraphError("", "", f"tối đa {MAX_NODES} node"))
    by_id: dict[str, NodeDef] = {}
    seen: set[str] = set()
    for n in g.nodes:
        if n.id in seen:
            errs.append(GraphError(n.id, "", "id node bị trùng"))
            continue
        seen.add(n.id)
        d = nodes.get(n.type)
        if d is None:
            errs.append(GraphError(n.id, "", f"loại node không tồn tại: {n.type}"))
            continue
        by_id[n.id] = d
        try:
            d.config.model_validate(n.config)
        except ValidationError as ve:
            first = ve.errors()[0]
            errs.append(GraphError(n.id, "", f"cấu hình không hợp lệ: {'.'.join(map(str, first['loc']))}: {first['msg']}"))
    for e in g.edges:
        src, dst = by_id.get(e.from_.node), by_id.get(e.to.node)
        if src is None or dst is None:
            if e.from_.node not in seen or e.to.node not in seen:
                errs.append(GraphError(e.to.node, e.to.port, "dây nối tới node không tồn tại"))
            continue
        op, ip = src.output(e.from_.port), dst.input(e.to.port)
        if op is None:
            errs.append(GraphError(e.from_.node, e.from_.port, "cổng ra không tồn tại"))
            continue
        if ip is None:
            errs.append(GraphError(e.to.node, e.to.port, "cổng vào không tồn tại"))
            continue
        if not compatible(op.type, ip.type):
            errs.append(GraphError(e.to.node, e.to.port, f"không cắm được {op.type} vào {ip.type}"))
    inc = incoming(g)
    for nid, d in by_id.items():
        for p in d.inputs:
            wires = inc.get(nid, {}).get(p.name, [])
            if p.multi and len(wires) > MAX_MULTI:
                errs.append(GraphError(nid, p.name, f"tối đa {MAX_MULTI} dây vào cổng này"))
            if not p.multi and len(wires) > 1:
                errs.append(GraphError(nid, p.name, "cổng chỉ nhận một dây"))
            if p.required and not wires:
                errs.append(GraphError(nid, p.name, "thiếu đầu vào bắt buộc"))
    _, cyclic = _kahn(g)
    if cyclic:
        errs.append(GraphError(min(cyclic), "", "pipeline có vòng"))
    if not any(d.group == "output" for d in by_id.values()):
        errs.append(GraphError("", "", "cần ít nhất một node đầu ra"))
    return errs
