import grpc

from app.grpc.gen.alpham.v1 import analysis_pb2, analysis_pb2_grpc, common_pb2
from app.grpc_server import build_server


def _start(settings):
    server = build_server(settings, port="127.0.0.1:0")
    port = server.add_insecure_port("127.0.0.1:0")
    server.start()
    return server, grpc.insecure_channel(f"127.0.0.1:{port}")


def test_ping_echoes(settings):
    server, ch = _start(settings)
    try:
        stub = analysis_pb2_grpc.AnalysisServiceStub(ch)
        resp = stub.Ping(common_pb2.PingRequest(message="hi"), timeout=5)
        assert resp.message == "hi" and resp.service == "analysis" and resp.server_time.seconds > 0
    finally:
        server.stop(None)


def test_stream_demo_yields_tokens_then_done(settings):
    server, ch = _start(settings)
    try:
        stub = analysis_pb2_grpc.AnalysisServiceStub(ch)
        chunks = list(stub.StreamDemo(analysis_pb2.StreamDemoRequest(prompt="xin chao"), timeout=5))
        assert len(chunks) >= 3
        assert chunks[-1].done is True and all(not c.done for c in chunks[:-1])
        assert "xin chao" in "".join(c.text for c in chunks)
    finally:
        server.stop(None)
