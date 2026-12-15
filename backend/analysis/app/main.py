import logging

from waitress import serve

from app import create_app
from app.config import Settings
from app.grpc_server import build_server

log = logging.getLogger(__name__)


def main() -> None:
    logging.basicConfig(level=logging.INFO)
    settings = Settings()  # type: ignore[call-arg]  # đọc từ biến môi trường
    grpc_server = build_server(settings)
    grpc_server.start()
    log.info("grpc listening on %s", settings.grpc_addr)
    try:
        serve(create_app(settings), host="0.0.0.0", port=settings.http_port)
    finally:
        grpc_server.stop(grace=5)


if __name__ == "__main__":
    main()
