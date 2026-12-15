import os

from alembic import context
from sqlalchemy import create_engine
from sqlalchemy.pool import NullPool

url = os.environ.get("DATABASE_URL_ANALYSIS")
if not url:
    raise RuntimeError("DATABASE_URL_ANALYSIS is not set")


def run_migrations_online() -> None:
    engine = create_engine(
        url,
        poolclass=NullPool,
        connect_args={"options": "-csearch_path=analysis,public"},  # public: pgvector type
    )
    try:
        with engine.connect() as conn:
            context.configure(
                connection=conn,
                target_metadata=None,
                version_table="alembic_version",
                version_table_schema="analysis",
                include_schemas=True,
                include_name=lambda name, type_, parent: type_ != "schema" or name == "analysis",
            )
            with context.begin_transaction():
                context.run_migrations()
    finally:
        engine.dispose()


run_migrations_online()
