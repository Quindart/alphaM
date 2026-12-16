import pytest

from app.providers.base import NotConfigured, ProviderError
from app.providers.rss_provider import RssProvider
from app.providers.stubs import DnseProvider, SsiFastConnectProvider

FEED = b"""<?xml version="1.0" encoding="utf-8"?>
<rss version="2.0"><channel><title>T</title>
<item><title>HPG lai ky luc</title><link>https://x/1</link>
<pubDate>Tue, 15 Dec 2026 08:00:00 +0700</pubDate><description><![CDATA[<p>Co phieu HPG tang</p>]]></description></item>
<item><title>Thi truong chung</title><link>https://x/2</link><pubDate>Wed, 16 Dec 2026 09:00:00 +0700</pubDate>
<description>VN-Index tang diem</description></item>
<item><title>HPG lai ky luc (trung)</title><link>https://x/1</link><pubDate>Tue, 15 Dec 2026 08:00:00 +0700</pubDate></item>
</channel></rss>"""


def make(feeds=("https://feed/a",), body=FEED):
    seen = []

    def get(url, timeout):
        seen.append(url)
        if body is None:
            raise OSError("down")
        return body

    p = RssProvider(http_get=get)
    p.configure({"feeds": list(feeds)})
    return p, seen


def test_news_sorted_deduped_and_tagged():
    p, seen = make()
    t = p.news([], 10)
    assert seen == ["https://feed/a"] and t.kind == "news" and t.source == "RSS"
    assert [r["url"] for r in t.rows] == ["https://x/2", "https://x/1"]
    assert t.rows[1]["summary"] == "Co phieu HPG tang" and t.rows[1]["published_at"] == "2026-12-15T01:00:00+00:00"


def test_news_filtered_by_symbol_and_limit():
    p, _ = make()
    t = p.news(["HPG"], 10)
    assert [r["url"] for r in t.rows] == ["https://x/1"] and t.rows[0]["symbols"] == ["HPG"]
    assert len(p.news([], 1).rows) == 1


def test_bad_feed_and_health():
    p, _ = make(body=b"<not-xml")
    with pytest.raises(ProviderError, match="không đọc được feed"):
        p.news([], 5)
    p, _ = make(body=None)
    with pytest.raises(ProviderError, match="không tải được feed"):
        p.health()


def test_xml_bomb_rejected():
    bomb = b'<?xml version="1.0"?><!DOCTYPE l [<!ENTITY a "aaaa">]><rss><channel><item><title>&a;</title></item></channel></rss>'
    p, _ = make(body=bomb)
    with pytest.raises(ProviderError):
        p.news([], 5)


def test_stubs_need_keys_and_are_not_supported_yet():
    s = SsiFastConnectProvider()
    with pytest.raises(NotConfigured):
        s.configure({})
    s.configure({"consumer_id": "a", "consumer_secret": "b", "private_key": "c"})
    with pytest.raises(ProviderError, match="có ở P4"):
        s.health()
    assert {f.key for f in DnseProvider.schema.fields} == {"api_key", "api_secret", "account"}
    assert SsiFastConnectProvider.schema.to_json()["fields"][2]["type"] == "secret_multiline"


def test_markup_stripped_and_only_http_links_kept():
    body = b"""<?xml version="1.0"?><rss><channel>
<item><title>&lt;b&gt;HPG&lt;/b&gt;  tang   manh</title><link>https://x/ok</link></item>
<item><title>Bad js</title><link>javascript:alert(1)</link></item>
<item><title>Bad data</title><link>data:text/html,x</link></item>
<item><title>Bad file</title><link>file:///etc/passwd</link></item>
</channel></rss>"""
    p, _ = make(body=body)
    rows = p.news([], 10).rows
    assert [r["url"] for r in rows] == ["https://x/ok"]
    assert rows[0]["title"] == "HPG tang manh"


def test_stub_data_methods_raise_provider_error():
    for stub in (SsiFastConnectProvider(), DnseProvider()):
        with pytest.raises(ProviderError):
            stub.quotes(["HPG"])
        with pytest.raises(ProviderError):
            stub.candles(["HPG"], 30)
        with pytest.raises(ProviderError):
            stub.news(["HPG"], 5)
