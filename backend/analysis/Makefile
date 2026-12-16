.PHONY: install test lint run migrate
install: ; uv sync
test: ; uv run pytest -q
lint: ; uv run ruff check . && uv run mypy app
run: ; uv run python -m app.main
migrate: ; set -a; . ../../.env; set +a; uv run alembic upgrade head
