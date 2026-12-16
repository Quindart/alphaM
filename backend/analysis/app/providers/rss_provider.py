"""RSS news adapter. External text is data only; it is never treated as instructions."""

from __future__ import annotations

import re
from collections.abc import Callable
from datetime import UTC
from email.utils import parsedate_to_datetime
from typing import Any
from urllib.parse import urlsplit

import httpx
from defusedxml import ElementTree
from defusedxml.common import DefusedXmlException

from app.pipeline.values import Table, make_table
from app.providers.base import BaseProvider, Field, ProviderError, ProviderSchema

DEFAULT_FEEDS = ("https://cafef.vn/thi-truong-chung-khoan.rss", "https://vietstock.vn/830/chung-khoan/co-phieu.rss")
MAX_FEED_BYTES = 2 * 1024 * 1024
_TAG = re.compile(r"<[^>]+>")
_SPACE = re.compile(r"\s+")
_WORD = re.compile(r"\b[A-Z0-9]{3}\b")


def _clean(text: str, cap: int) -> str:
    return _SPACE.sub(" ", _TAG.sub("", text)).strip()[:cap]


def _safe_link(link: str) -> str:
    try:
        parts = urlsplit(link)
    except ValueError:
        return ""
    return link if parts.scheme in ("http", "https") and parts.netloc else ""


def _http_get(url: str, timeout: float) -> bytes:
    with httpx.Client(timeout=timeout, follow_redirects=True, headers={"User-Agent": "AlphaM/0.1"}) as c:
        r = c.get(url)
        r.raise_for_status()
        if len(r.content) > MAX_FEED_BYTES:
            raise ValueError("feed too large")
        return r.content


class RssProvider(BaseProvider):
    schema = ProviderSchema(
        id="rss", label="RSS tin tức", category="news", capabilities=("news",),
        fields=(
            Field("feeds", "Danh sách feed", "list", default=DEFAULT_FEEDS, help="Mỗi dòng một URL RSS"),
            Field("timeout_s", "Timeout (giây)", "int", default=10),
        ),
    )

    def __init__(self, http_get: Callable[[str, float], bytes] | None = None) -> None:
        super().__init__()
        self._get = http_get or _http_get

    def _fetch(self, url: str) -> list[dict[str, Any]]:
        try:
            body = self._get(url, float(self.cfg.get("timeout_s", 10)))
        except Exception as e:
            raise ProviderError(f"không tải được feed {url[:80]}: {type(e).__name__}") from e
        try:
            root = ElementTree.fromstring(body)
        except (ElementTree.ParseError, DefusedXmlException) as e:
            raise ProviderError(f"không đọc được feed {url[:80]}") from e
        items: list[dict[str, Any]] = []
        for it in root.iter("item"):
            link = _safe_link((it.findtext("link") or "").strip())
            title = _clean(it.findtext("title") or "", 300)
            if not link or not title:
                continue
            published = ""
            raw_date = it.findtext("pubDate")
            if raw_date:
                try:
                    published = parsedate_to_datetime(raw_date).astimezone(UTC).isoformat()
                except (TypeError, ValueError):
                    published = ""
            summary = _clean(it.findtext("description") or "", 500)
            items.append({"title": title, "url": link, "source": url, "published_at": published,
                          "summary": summary})
        return items

    def health(self) -> None:
        feeds = list(self.cfg.get("feeds") or [])
        if not feeds:
            raise ProviderError("chưa có feed nào")
        self._fetch(feeds[0])

    def news(self, symbols: list[str], limit: int) -> Table:
        wanted = {s.upper() for s in symbols}
        seen: set[str] = set()
        rows: list[dict[str, Any]] = []
        errors: list[str] = []
        for url in self.cfg.get("feeds") or []:
            try:
                items = self._fetch(url)
            except ProviderError as e:
                errors.append(str(e))
                continue
            for it in items:
                if it["url"] in seen:
                    continue
                seen.add(it["url"])
                tags = sorted(set(_WORD.findall(f"{it['title']} {it['summary']}")) & wanted) if wanted else []
                if wanted and not tags:
                    continue
                rows.append({**it, "symbols": tags})
        if errors and not rows:
            raise ProviderError(errors[0])
        rows.sort(key=lambda r: r["published_at"], reverse=True)
        return make_table("news", rows[:limit], "RSS")
