import logging

from flask import Blueprint, Response, current_app, jsonify
from prometheus_client import CONTENT_TYPE_LATEST, generate_latest
from sqlalchemy import text

log = logging.getLogger(__name__)
bp = Blueprint("health", __name__)


@bp.get("/healthz")
def healthz():
    return "ok", 200


@bp.get("/readyz")
def readyz():
    try:
        with current_app.config["ENGINE"].connect() as conn:
            conn.execute(text("select 1"))
    except Exception:
        log.warning("readyz: database check failed", exc_info=True)
        return jsonify(status="db_unavailable"), 503
    return jsonify(status="ready"), 200


@bp.get("/metrics")
def metrics():
    return Response(generate_latest(), mimetype=CONTENT_TYPE_LATEST)
