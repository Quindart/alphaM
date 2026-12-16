import json
from concurrent import futures

import grpc
import pytest

from app.controllers.pipeline_servicer import PipelineServicer
from app.grpc.gen.alpham.v1 import pipeline_pb2, pipeline_pb2_grpc
from app.pipeline.registry import NODES
from app.pipeline.spec import Services
from app.pipeline.values import make_table
from app.providers.base import BaseProvider, Field, ProviderError, ProviderSchema
from app.providers.registry import ProviderConfig, ProviderRegistry


class Vn(BaseProvider):
    schema = ProviderSchema("vnstock", "vnstock", "market", ("quotes",), (Field("x", "x", "string"),))

    def quotes(self, symbols):
        return make_table("quotes", [{"symbol": s, "price": 1.0} for s in symbols], "vnstock", "2026-12-15")

    def health(self):
        if self.cfg.get("x") == "bad":
            raise ProviderError("sai cấu hình")


GRAPH = {"nodes": [{"id": "l", "type": "symbol_list", "config": {"symbols": ["A"]}}, {"id": "v", "type": "vnstock"},
                   {"id": "o", "type": "out_table", "config": {"title": "Giá"}}],
         "edges": [{"id": "1", "from": {"node": "l", "port": "symbols"}, "to": {"node": "v", "port": "symbols"}},
                   {"id": "2", "from": {"node": "v", "port": "quotes"}, "to": {"node": "o", "port": "table"}}]}


@pytest.fixture
def stub():
    reg = ProviderRegistry([Vn])
    reg.apply([ProviderConfig("vnstock", True, {})])
    srv = grpc.server(futures.ThreadPoolExecutor(max_workers=4))
    pipeline_pb2_grpc.add_PipelineServiceServicer_to_server(PipelineServicer(NODES, Services(providers=reg)), srv)
    port = srv.add_insecure_port("127.0.0.1:0")
    srv.start()
    ch = grpc.insecure_channel(f"127.0.0.1:{port}")
    yield pipeline_pb2_grpc.PipelineServiceStub(ch)
    ch.close()
    srv.stop(None)


def test_list_and_validate(stub):
    cat = json.loads(stub.ListNodeTypes(pipeline_pb2.ListNodeTypesRequest()).catalog_json)
    assert any(c["type"] == "vnstock" and c["provider_state"]["state"] == "ready" for c in cat)
    ok = stub.ValidatePipeline(pipeline_pb2.ValidatePipelineRequest(graph_json=json.dumps(GRAPH)))
    assert ok.ok and not ok.errors
    bad = stub.ValidatePipeline(pipeline_pb2.ValidatePipelineRequest(graph_json='{"nodes":[{"id":"o","type":"out_table","config":{"title":"x"}}]}'))
    assert not bad.ok and bad.errors[0].message == "thiếu đầu vào bắt buộc"
    junk = stub.ValidatePipeline(pipeline_pb2.ValidatePipelineRequest(graph_json="nope"))
    assert not junk.ok and junk.errors[0].message.startswith("graph không hợp lệ")


def test_run_streams_events(stub):
    evs = list(stub.RunPipeline(pipeline_pb2.RunPipelineRequest(graph_json=json.dumps(GRAPH), params_json="{}")))
    kinds = [e.WhichOneof("event") for e in evs]
    assert kinds[0] == "node_started" and kinds[-1] == "done" and "output" in kinds
    out = next(e.output for e in evs if e.WhichOneof("event") == "output")
    assert json.loads(out.block_json)["payload"]["rows"] == [{"symbol": "A", "price": 1.0}]
    assert evs[-1].done.status == "ok" and json.loads(evs[-1].done.nodes_json)["v"]["status"] == "ok"


def test_run_invalid_and_bad_params(stub):
    evs = list(stub.RunPipeline(pipeline_pb2.RunPipelineRequest(graph_json='{"nodes":[]}', params_json="{}")))
    assert [e.WhichOneof("event") for e in evs] == ["invalid"]
    with pytest.raises(grpc.RpcError) as err:
        list(stub.RunPipeline(pipeline_pb2.RunPipelineRequest(graph_json=json.dumps(GRAPH), params_json="[1]")))
    assert err.value.code() == grpc.StatusCode.INVALID_ARGUMENT


def test_test_provider(stub):
    ok = stub.TestProvider(pipeline_pb2.TestProviderRequest(provider_id="vnstock", config_json="{}"))
    assert ok.ok and ok.latency_ms >= 0
    bad = stub.TestProvider(pipeline_pb2.TestProviderRequest(provider_id="vnstock", config_json='{"x":"bad"}'))
    assert not bad.ok and bad.error == "sai cấu hình"
