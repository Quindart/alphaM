from pydantic import Field
from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    model_config = SettingsConfigDict(env_file=None, extra="ignore", populate_by_name=True)

    database_url: str = Field(alias="DATABASE_URL_ANALYSIS")
    grpc_addr: str = Field(default="0.0.0.0:50051", alias="GRPC_ADDR")
    http_port: int = Field(default=8000, alias="HTTP_PORT")
    api_grpc_addr: str = Field(default="api:50052", alias="API_GRPC_ADDR")
    demo_token_delay: float = Field(default=0.05, alias="DEMO_TOKEN_DELAY")
