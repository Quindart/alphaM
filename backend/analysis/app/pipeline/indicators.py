"""Technical indicators on a list of closes; None where the window is not full yet."""

from __future__ import annotations

import math

Series = list[float | None]


def sma(xs: list[float], n: int) -> Series:
    out: Series = []
    for i in range(len(xs)):
        out.append(None if i + 1 < n else sum(xs[i + 1 - n:i + 1]) / n)
    return out


def ema(xs: list[float], n: int) -> Series:
    out: Series = []
    k = 2 / (n + 1)
    prev: float | None = None
    for i, x in enumerate(xs):
        if i + 1 < n:
            out.append(None)
            continue
        prev = sum(xs[:n]) / n if prev is None else x * k + prev * (1 - k)
        out.append(prev)
    return out


def rsi(xs: list[float], n: int = 14) -> Series:
    out: Series = [None] * len(xs)
    if len(xs) <= n:
        return out
    gains = [max(xs[i] - xs[i - 1], 0.0) for i in range(1, len(xs))]
    losses = [max(xs[i - 1] - xs[i], 0.0) for i in range(1, len(xs))]
    ag, al = sum(gains[:n]) / n, sum(losses[:n]) / n
    for i in range(n, len(xs)):
        if i > n:
            ag = (ag * (n - 1) + gains[i - 1]) / n
            al = (al * (n - 1) + losses[i - 1]) / n
        out[i] = 100.0 if al == 0 else 100 - 100 / (1 + ag / al)
    return out


def macd(xs: list[float], fast: int = 12, slow: int = 26, signal: int = 9) -> tuple[Series, Series, Series]:
    f, s = ema(xs, fast), ema(xs, slow)
    line: Series = [a - b if a is not None and b is not None else None for a, b in zip(f, s, strict=True)]
    start = next((i for i, v in enumerate(line) if v is not None), len(line))
    sig_part = ema([v for v in line[start:] if v is not None], signal)
    sig: Series = [None] * start
    sig.extend(sig_part)
    hist: Series = [a - b if a is not None and b is not None else None for a, b in zip(line, sig, strict=True)]
    return line, sig, hist


def bollinger(xs: list[float], n: int = 20, k: float = 2.0) -> tuple[Series, Series, Series]:
    mid = sma(xs, n)
    up: Series = []
    lo: Series = []
    for i, m in enumerate(mid):
        if m is None:
            up.append(None)
            lo.append(None)
            continue
        w = xs[i + 1 - n:i + 1]
        sd = math.sqrt(sum((x - m) ** 2 for x in w) / n)
        up.append(m + k * sd)
        lo.append(m - k * sd)
    return mid, up, lo
