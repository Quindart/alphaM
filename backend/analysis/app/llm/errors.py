"""Map Anthropic SDK exceptions to key-pool failures (spec §4.4). Branch on status/type/code, not on messages.

One exception: an organization with no prepaid credit gets a 400 invalid_request_error that carries no error_code,
so it can only be told apart from a bad request by its message. It is matched narrowly and turned into quota_exhausted
so the pool moves on to the next key and the admin page shows "Hết hạn mức" instead of a generic failure.
"""

from __future__ import annotations

import anthropic

from app.llm.keypool import Failure


def _error_body(exc: anthropic.APIStatusError) -> dict:
    body = getattr(exc, "body", None)
    if isinstance(body, dict):
        inner = body.get("error", body)
        if isinstance(inner, dict):
            return inner
    return {}


def _retry_after(exc: anthropic.APIStatusError) -> float:
    resp = getattr(exc, "response", None)
    raw = resp.headers.get("retry-after") if resp is not None else None
    try:
        return min(max(float(raw), 1.0), 3600.0) if raw else 60.0
    except ValueError:
        return 60.0


def _out_of_credit(inner: dict) -> bool:
    msg = inner.get("message")
    return isinstance(msg, str) and "credit balance is too low" in msg.lower()


def classify(exc: BaseException) -> Failure:
    if not isinstance(exc, anthropic.APIStatusError):
        return Failure("transient", error=type(exc).__name__)
    inner = _error_body(exc)
    etype = getattr(exc, "type", None) or inner.get("type") or ""
    raw_details = inner.get("details")
    details: dict = raw_details if isinstance(raw_details, dict) else {}
    code = getattr(exc, "error_code", None) or details.get("error_code") or ""
    status = exc.status_code
    if etype == "authentication_error" or status == 401:
        return Failure("invalid", error="authentication_error")
    if etype == "permission_error" or status == 403:
        return Failure("invalid", error="permission_error")
    if etype == "billing_error" or status == 402:
        return Failure("quota_exhausted", error="billing_error")
    if etype == "rate_limit_error" or status == 429:
        if code == "enforced_spend_limit_reached":
            return Failure("quota_exhausted", error=code)
        return Failure("cooldown", cooldown_s=_retry_after(exc), error="rate_limit_error")
    if status == 400 and _out_of_credit(inner):
        return Failure("quota_exhausted", error="credit_balance_too_low")
    label = etype or str(status)
    return Failure("transient", error=f"{label}:{code}" if code else label)
