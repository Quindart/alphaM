from concurrent import futures

import grpc

from app.config import Settings
from app.controllers.analysis_servicer import AnalysisServicer
from app.grpc.gen.alpham.v1 import analysis_pb2_grpc


def build_server(settings: Settings, port: str | None = None) -> grpc.Server:
    """Tạo server; nếu port=None thì bind settings.grpc_addr. Test tự add port."""
    server = grpc.server(futures.ThreadPoolExecutor(max_workers=16))
    analysis_pb2_grpc.add_AnalysisServiceServicer_to_server(AnalysisServicer(settings), server)
    if port is None:
        server.add_insecure_port(settings.grpc_addr)
    return server
