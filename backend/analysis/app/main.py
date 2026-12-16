import logging
import signal

import redis
from waitress import serve

from app import create_app
from app.config import Settings
from app.controllers.pipeline_servicer import PipelineServicer
from app.grpc.client import StatusReporter
from app.grpc_server import build_server
from app.llm.keypool import KeyPool
from app.llm.keysync import KeySync
from app.pipeline.nodes.claude import ClaudeCaller
from app.pipeline.registry import NODES
from app.pipeline.spec import Services
from app.providers import DEFAULT_PROVIDERS
from app.providers.cache import SourceCache
from app.providers.registry import ProviderRegistry
from app.providers.sync import ProviderSync

log = logging.getLogger(__name__)


def _raise_interrupt(signum, frame) -> None:
    raise KeyboardInterrupt


def main() -> None:
    logging.basicConfig(level=logging.INFO)
    settings = Settings()  # type: ignore[call-arg]  # đọc từ biến môi trường
    reporter = StatusReporter(settings)
    pool = KeyPool(reporter=reporter)
    keysync = KeySync(settings, pool)
    keysync.start()
    providers = ProviderRegistry(DEFAULT_PROVIDERS, cache=SourceCache(redis.Redis.from_url(settings.redis_url)))
    psync = ProviderSync(settings, providers)
    psync.start()
    services = Services(providers=providers, claude=ClaudeCaller(settings, pool))
    grpc_server = build_server(settings, pool=pool, pipeline=PipelineServicer(NODES, services))
    grpc_server.start()
    log.info("grpc listening on %s", settings.grpc_addr)
    signal.signal(signal.SIGTERM, _raise_interrupt)
    app = create_app(settings)
    try:
        serve(app, host="0.0.0.0", port=settings.http_port)
    except KeyboardInterrupt:
        log.info("shutting down")
    finally:
        grpc_server.stop(grace=5).wait()
        psync.stop()
        keysync.stop()
        reporter.close()
        app.config["ENGINE"].dispose()


if __name__ == "__main__":
    main()
