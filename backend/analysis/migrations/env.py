import os

from alembic import context
from sqlalchemy import create_engine

url = os.environ["DATABASE_URL_ANALYSIS"]


def run_migrations_online() -> None:
    engine = create_engine(url)
    with engine.connect() as conn:
        context.configure(connection=conn, version_table_schema="analysis", include_schemas=True)
        with context.begin_transaction():
            context.run_migrations()


run_migrations_online()
