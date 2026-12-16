import grpc

from app.grpc.gen.alpham.v1 import common_pb2, marketdata_pb2_grpc


def ping_api(addr: str, message: str, timeout: float = 5.0) -> common_pb2.PingResponse:
    with grpc.insecure_channel(addr) as ch:
        stub = marketdata_pb2_grpc.MarketDataServiceStub(ch)
        return stub.Ping(common_pb2.PingRequest(message=message), timeout=timeout, metadata=(("x-caller", "analysis"),))
