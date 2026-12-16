from concurrent import futures
from typing import Any

import anthropic
import grpc

from app.config import Settings
from app.controllers.analysis_servicer import AnalysisServicer
from app.controllers.chat_servicer import ChatServicer
from app.controllers.pipeline_servicer import PipelineServicer
from app.grpc.gen.alpham.v1 import analysis_pb2_grpc, chat_pb2_grpc, pipeline_pb2_grpc
from app.llm.keypool import KeyPool
from app.pipeline.registry import NODES
from app.pipeline.spec import Services
from app.providers import DEFAULT_PROVIDERS
from app.providers.registry import ProviderRegistry

MAX_MSG = 40 * 1024 * 1024


def build_server(settings: Settings, port: str | None = None, pool: KeyPool | None = None,
                 client_factory: Any = None, agent: Any = None, pipeline: Any = None) -> grpc.Server:
    """Tạo server; nếu port=None thì bind settings.grpc_addr. Test tự add port."""
    server = grpc.server(futures.ThreadPoolExecutor(max_workers=32),
                         options=[("grpc.max_receive_message_length", MAX_MSG), ("grpc.max_send_message_length", MAX_MSG)])
    analysis_pb2_grpc.add_AnalysisServiceServicer_to_server(AnalysisServicer(settings), server)
    chat_pb2_grpc.add_ChatServiceServicer_to_server(
        ChatServicer(settings, pool or KeyPool(), agent=agent, client_factory=client_factory or anthropic.Anthropic), server)
    pipeline_pb2_grpc.add_PipelineServiceServicer_to_server(
        pipeline or PipelineServicer(NODES, Services(providers=ProviderRegistry(DEFAULT_PROVIDERS))), server)
    if port is None:
        server.add_insecure_port(settings.grpc_addr)
    return server
