from concurrent import futures

import grpc
from google.protobuf.timestamp_pb2 import Timestamp

from app.grpc.client import ping_api
from app.grpc.gen.alpham.v1 import common_pb2, marketdata_pb2_grpc


class _FakeMarketData(marketdata_pb2_grpc.MarketDataServiceServicer):
    def Ping(self, request, context):
        md = dict(context.invocation_metadata())
        ts = Timestamp()
        ts.GetCurrentTime()
        return common_pb2.PingResponse(message=request.message + "|" + md.get("x-caller", ""), service="api", server_time=ts)


def test_ping_api_roundtrip():
    server = grpc.server(futures.ThreadPoolExecutor(max_workers=2))
    marketdata_pb2_grpc.add_MarketDataServiceServicer_to_server(_FakeMarketData(), server)
    port = server.add_insecure_port("127.0.0.1:0")
    server.start()
    try:
        resp = ping_api(f"127.0.0.1:{port}", "hello")
        assert resp.service == "api" and resp.message == "hello|analysis"
    finally:
        server.stop(None)
