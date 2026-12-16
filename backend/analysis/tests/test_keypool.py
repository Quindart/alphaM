import pytest

from app.llm.keypool import Failure, KeyPool, NoKeyAvailable, PoolKey


class Clock:
    def __init__(self) -> None:
        self.t = 1000.0

    def __call__(self) -> float:
        return self.t


def make(reports=None, clock=None):
    pool = KeyPool(reporter=(lambda *a: reports.append(a)) if reports is not None else None, clock=clock or Clock())
    pool.replace([PoolKey("b", "sk-ant-b", 2), PoolKey("a", "sk-ant-a", 1), PoolKey("c", "sk-ant-c", 3)])
    return pool


def test_acquire_by_priority_and_sticky():
    pool = make()
    assert pool.acquire("conv1").id == "a"
    pool.mark_failed("a", Failure("cooldown", cooldown_s=30))
    assert pool.acquire("conv1").id == "b"
    assert pool.acquire("conv1").id == "b"  # sticky to b now


def test_cooldown_expires_and_quota_is_retried_next_request():
    clock = Clock()
    pool = make(clock=clock)
    pool.mark_failed("a", Failure("cooldown", cooldown_s=30))
    pool.mark_failed("b", Failure("quota_exhausted"))
    assert pool.acquire().id == "b"  # out of credit is not time-locked
    pool.mark_failed("b", Failure("invalid"))
    assert pool.acquire().id == "c"
    pool.mark_failed("c", Failure("cooldown", cooldown_s=120))
    with pytest.raises(NoKeyAvailable) as err:
        pool.acquire()
    assert err.value.retry_at == pytest.approx(1000 + 30)
    clock.t += 31
    assert pool.acquire().id == "a"


def test_invalid_never_returns_and_transient_is_ignored():
    pool = make()
    pool.mark_failed("a", Failure("transient"))
    assert pool.acquire().id == "a"
    pool.mark_failed("a", Failure("invalid"))
    assert pool.acquire().id == "b"


def test_reporter_and_replace_drops_stale_sticky():
    reports: list = []
    pool = make(reports=reports)
    pool.acquire("conv1")
    pool.mark_ok("a")
    pool.mark_failed("b", Failure("cooldown", cooldown_s=5, error="rate_limit_error"))
    assert reports[0] == ("a", "ok", None, "", True)
    assert reports[1][0:2] == ("b", "cooldown") and reports[1][2] == pytest.approx(1005)
    pool.replace([PoolKey("c", "sk-ant-c", 1)])
    assert pool.acquire("conv1").id == "c"


def test_empty_pool():
    with pytest.raises(NoKeyAvailable) as err:
        KeyPool().acquire()
    assert err.value.retry_at is None
