import pytest

from app.config import Settings


@pytest.fixture
def settings() -> Settings:
    return Settings(database_url="sqlite+pysqlite:///:memory:", demo_token_delay=0.0)
