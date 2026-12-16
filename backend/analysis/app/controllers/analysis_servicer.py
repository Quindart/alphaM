import time
from collections.abc import Iterator

import grpc
from google.protobuf.timestamp_pb2 import Timestamp

from app.config import Settings
from app.grpc.gen.alpham.v1 import analysis_pb2, analysis_pb2_grpc, common_pb2


class AnalysisServicer(analysis_pb2_grpc.AnalysisServiceServicer):
    def __init__(self, settings: Settings) -> None:
        self._settings = settings

    def Ping(self, request: common_pb2.PingRequest, context: grpc.ServicerContext) -> common_pb2.PingResponse:
        ts = Timestamp()
        ts.GetCurrentTime()
        return common_pb2.PingResponse(message=request.message, service="analysis", server_time=ts)

    def StreamDemo(
        self, request: analysis_pb2.StreamDemoRequest, context: grpc.ServicerContext
    ) -> Iterator[analysis_pb2.StreamDemoChunk]:
        text = f"AlphaM demo stream: {request.prompt or 'xin chào'} — kết nối gRPC hoạt động."
        for word in text.split(" "):
            if not context.is_active():
                return
            yield analysis_pb2.StreamDemoChunk(text=word + " ", done=False)
            time.sleep(self._settings.demo_token_delay)
        yield analysis_pb2.StreamDemoChunk(text="", done=True)
