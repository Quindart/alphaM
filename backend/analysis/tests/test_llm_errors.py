import anthropic
import httpx

from app.llm.errors import classify

REQ = httpx.Request("POST", "https://api.anthropic.com/v1/messages")


def err(cls, status, etype, headers=None, code=None):
    body = {"type": "error", "error": {"type": etype, "message": "x"}}
    if code:
        body["error"]["details"] = {"error_code": code}
    return cls("x", response=httpx.Response(status, headers=headers or {}, request=REQ), body=body)


def test_rate_limit_uses_retry_after():
    f = classify(err(anthropic.RateLimitError, 429, "rate_limit_error", {"retry-after": "7"}))
    assert (f.status, f.cooldown_s) == ("cooldown", 7.0)
    f = classify(err(anthropic.RateLimitError, 429, "rate_limit_error"))
    assert f.cooldown_s == 60.0


def test_spend_cap_and_billing_are_quota():
    assert classify(err(anthropic.RateLimitError, 429, "rate_limit_error", code="enforced_spend_limit_reached")).status == "quota_exhausted"
    assert classify(err(anthropic.APIStatusError, 402, "billing_error")).status == "quota_exhausted"


def test_auth_and_permission_are_invalid():
    assert classify(err(anthropic.AuthenticationError, 401, "authentication_error")).status == "invalid"
    assert classify(err(anthropic.PermissionDeniedError, 403, "permission_error")).status == "invalid"


def test_stream_error_event_with_status_200_is_classified_by_type():
    assert classify(err(anthropic.APIStatusError, 200, "rate_limit_error")).status == "cooldown"


def test_server_and_network_errors_are_transient():
    assert classify(err(anthropic.InternalServerError, 529, "overloaded_error")).status == "transient"
    assert classify(anthropic.APIConnectionError(request=REQ)).status == "transient"
    assert classify(ValueError("x")).status == "transient"


def test_out_of_credit_400_is_quota():
    e = anthropic.BadRequestError("x", response=httpx.Response(400, request=REQ), body={"type": "error", "error": {
        "type": "invalid_request_error",
        "message": "Your credit balance is too low to access the Anthropic API. Please go to Plans & Billing to upgrade or purchase credits."}})
    f = classify(e)
    assert (f.status, f.error) == ("quota_exhausted", "credit_balance_too_low")


def test_other_400s_stay_transient_with_their_code():
    f = classify(err(anthropic.BadRequestError, 400, "invalid_request_error", code="some_new_code"))
    assert (f.status, f.error) == ("transient", "invalid_request_error:some_new_code")
