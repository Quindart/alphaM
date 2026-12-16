from app.providers.rss_provider import RssProvider
from app.providers.stubs import DnseProvider, SsiFastConnectProvider
from app.providers.vnstock_provider import VnstockProvider

DEFAULT_PROVIDERS = [VnstockProvider, RssProvider, SsiFastConnectProvider, DnseProvider]
