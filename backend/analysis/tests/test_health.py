from sqlalchemy import create_engine

from app import create_app


def test_healthz_and_readyz_ok(settings):
    app = create_app(settings, engine=create_engine(settings.database_url))
    c = app.test_client()
    assert c.get("/healthz").status_code == 200
    r = c.get("/readyz")
    assert r.status_code == 200 and r.json == {"status": "ready"}


def test_readyz_fails_when_db_down(settings):
    app = create_app(settings, engine=create_engine("postgresql+psycopg://x:y@127.0.0.1:1/none"))
    r = app.test_client().get("/readyz")
    assert r.status_code == 503 and r.json["status"] == "db_unavailable"


def test_metrics_exposed(settings):
    app = create_app(settings, engine=create_engine(settings.database_url))
    r = app.test_client().get("/metrics")
    assert r.status_code == 200 and b"python_info" in r.data
