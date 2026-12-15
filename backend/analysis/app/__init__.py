from flask import Flask
from sqlalchemy import Engine

from app.config import Settings
from app.db import make_engine


def create_app(settings: Settings, engine: Engine | None = None) -> Flask:
    app = Flask(__name__)
    app.config["SETTINGS"] = settings
    app.config["ENGINE"] = engine or make_engine(settings.database_url)
    from app.controllers.health import bp as health_bp

    app.register_blueprint(health_bp)
    return app
