"""Official sources whose adapters come in P4: schema only, so the admin can already store keys."""

from __future__ import annotations

from app.providers.base import BaseProvider, Field, ProviderError, ProviderSchema


class _Pending(BaseProvider):
    def health(self) -> None:
        raise ProviderError(f"{self.schema.label}: adapter có ở P4")

    def _unsupported(self) -> ProviderError:
        return ProviderError(f"{self.schema.label}: adapter có ở P4")


class SsiFastConnectProvider(_Pending):
    schema = ProviderSchema(
        id="ssi_fastconnect", label="SSI FastConnect", category="market", capabilities=("quotes", "candles"),
        fields=(
            Field("consumer_id", "ConsumerID", "secret", required=True),
            Field("consumer_secret", "ConsumerSecret", "secret", required=True),
            Field("private_key", "PrivateKey (RS256)", "secret_multiline", required=True),
            Field("api_url", "API URL", "url", default="https://fc-data.ssi.com.vn/v2.0/Market"),
        ),
    )


class DnseProvider(_Pending):
    schema = ProviderSchema(
        id="dnse", label="DNSE LightSpeed", category="market", capabilities=("quotes",),
        fields=(
            Field("api_key", "API key", "secret", required=True),
            Field("api_secret", "API secret", "secret", required=True),
            Field("account", "Số tài khoản", "string", required=True,
                  help="Xác minh lại theo tài liệu DNSE hiện hành khi làm P4"),
        ),
    )
