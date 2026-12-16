"""gRPC PipelineService: catalog, validation, streamed runs, provider connection tests."""

from __future__ import annotations

import json
import logging
import queue
import threading
from collections.abc import Iterator, Mapping
from typing import Any

import grpc

from app.grpc.gen.alpham.v1 import pipeline_pb2, pipeline_pb2_grpc
from app.pipeline import graph as G
from app.pipeline.registry import catalog
from app.pipeline.runner import Done, InvalidGraph, NodeFinished, NodeStarted, Output, Runner
from app.pipeline.spec import NodeDef, RunContext, Services
from app.providers.base import ProviderError

log = logging.getLogger(__name__)
_END = object()


def _errs(errors: list[G.GraphError]) -> list[pipeline_pb2.GraphError]:
    return [pipeline_pb2.GraphError(node_id=e.node_id, port=e.port, message=e.message) for e in errors]


def _to_pb(ev: Any) -> pipeline_pb2.PipelineEvent:
    if isinstance(ev, NodeStarted):
        return pipeline_pb2.PipelineEvent(node_started=pipeline_pb2.NodeStartedEvent(node_id=ev.node_id))
    if isinstance(ev, NodeFinished):
        return pipeline_pb2.PipelineEvent(node_finished=pipeline_pb2.NodeFinishedEvent(
            node_id=ev.node_id, status=ev.status, ms=ev.ms, rows=ev.rows, error=ev.error,
            preview_json=json.dumps(ev.preview, ensure_ascii=False, default=str) if ev.preview is not None else ""))
    if isinstance(ev, Output):
        return pipeline_pb2.PipelineEvent(output=pipeline_pb2.PipelineOutputEvent(
            node_id=ev.node_id, block_json=json.dumps(ev.block, ensure_ascii=False, default=str)))
    assert isinstance(ev, Done)
    return pipeline_pb2.PipelineEvent(done=pipeline_pb2.PipelineDoneEvent(
        status=ev.status, nodes_json=json.dumps(ev.nodes, ensure_ascii=False)))


class PipelineServicer(pipeline_pb2_grpc.PipelineServiceServicer):
    def __init__(self, nodes: Mapping[str, NodeDef], services: Services, runner: Runner | None = None) -> None:
        self._nodes = nodes
        self._services = services
        self._runner = runner or Runner(nodes)

    def ListNodeTypes(self, request, context):
        return pipeline_pb2.ListNodeTypesResponse(
            catalog_json=json.dumps(catalog(self._services.providers), ensure_ascii=False))

    def ValidatePipeline(self, request, context):
        try:
            g = G.parse(request.graph_json)
        except G.GraphParseError as e:
            return pipeline_pb2.ValidatePipelineResponse(ok=False, errors=_errs([G.GraphError("", "", str(e))]))
        errors = G.validate(g, self._nodes)
        return pipeline_pb2.ValidatePipelineResponse(ok=not errors, errors=_errs(errors))

    def RunPipeline(self, request, context: grpc.ServicerContext) -> Iterator[pipeline_pb2.PipelineEvent]:
        try:
            params = json.loads(request.params_json or "{}")
            if not isinstance(params, dict):
                raise TypeError("params must be an object")
            g = G.parse(request.graph_json)
        except (ValueError, TypeError, G.GraphParseError):
            context.abort(grpc.StatusCode.INVALID_ARGUMENT, "graph_json/params_json invalid")
        ctx = RunContext(params=params, services=self._services, trigger=request.trigger or "manual")
        context.add_callback(ctx.cancel.set)
        q: queue.Queue = queue.Queue()
        outcome: dict[str, Any] = {}

        def work() -> None:
            try:
                self._runner.run(g, ctx, q.put)
            except InvalidGraph as e:
                outcome["invalid"] = e.errors
            except Exception as e:  # noqa: BLE001
                outcome["error"] = e
            finally:
                q.put(_END)

        threading.Thread(target=work, daemon=True, name="pipeline-run").start()
        while (item := q.get()) is not _END:
            yield _to_pb(item)
        if "invalid" in outcome:
            yield pipeline_pb2.PipelineEvent(invalid=pipeline_pb2.PipelineInvalidEvent(errors=_errs(outcome["invalid"])))
        elif "error" in outcome:
            log.error("pipeline run failed", exc_info=outcome["error"])
            context.abort(grpc.StatusCode.INTERNAL, "pipeline failed")

    def TestProvider(self, request, context):
        try:
            cfg = json.loads(request.config_json or "{}")
            if not isinstance(cfg, dict):
                raise TypeError("config must be an object")
        except (ValueError, TypeError):
            context.abort(grpc.StatusCode.INVALID_ARGUMENT, "config_json invalid")
        try:
            ms = self._services.providers.test(request.provider_id, cfg)
        except ProviderError as e:
            return pipeline_pb2.TestProviderResponse(ok=False, error=str(e)[:300])
        except Exception:
            log.exception("provider test failed")
            return pipeline_pb2.TestProviderResponse(ok=False, error="lỗi nội bộ khi kiểm tra")
        return pipeline_pb2.TestProviderResponse(ok=True, latency_ms=ms)
