from pydantic import Field
from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    model_config = SettingsConfigDict(env_file=None, extra="ignore", populate_by_name=True)

    database_url: str = Field(alias="DATABASE_URL_ANALYSIS")
    grpc_addr: str = Field(default="0.0.0.0:50051", alias="GRPC_ADDR")
    http_port: int = Field(default=8000, alias="HTTP_PORT")
    api_grpc_addr: str = Field(default="api:50052", alias="API_GRPC_ADDR")
    demo_token_delay: float = Field(default=0.05, alias="DEMO_TOKEN_DELAY")
    redis_url: str = Field(default="redis://localhost:6379/0", alias="REDIS_URL")
    internal_grpc_token: str = Field(default="", alias="INTERNAL_GRPC_TOKEN")
    chat_model: str = Field(default="claude-opus-5-5", alias="CHAT_MODEL")
    title_model: str = Field(default="claude-haiku-5-5", alias="TITLE_MODEL")
    chat_max_rounds: int = Field(default=8, alias="CHAT_MAX_ROUNDS")
    key_refresh_seconds: float = Field(default=60.0, alias="KEY_REFRESH_SECONDS")
