from sqlalchemy import Engine, create_engine


def make_engine(url: str) -> Engine:
    if url.startswith("postgresql"):
        return create_engine(
            url, pool_pre_ping=True, pool_size=5, max_overflow=5, connect_args={"connect_timeout": 3}
        )
    return create_engine(url, pool_pre_ping=True)
