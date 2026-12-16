"""Safe arithmetic evaluator: numbers, + - * / ** %, a few math functions and named variables."""

from __future__ import annotations

import ast
import math
import operator
from collections.abc import Callable, Mapping
from typing import Any

_BIN = {ast.Add: operator.add, ast.Sub: operator.sub, ast.Mult: operator.mul, ast.Div: operator.truediv,
        ast.Mod: operator.mod, ast.Pow: operator.pow}
_FUNCS: dict[str, Callable[..., Any]] = {"sqrt": math.sqrt, "log": math.log, "exp": math.exp, "abs": abs,
                                         "round": round, "min": min, "max": max}


def _eval(node: ast.AST, names: Mapping[str, float]) -> float:
    if isinstance(node, ast.Expression):
        return _eval(node.body, names)
    if isinstance(node, ast.Constant) and isinstance(node.value, int | float) and not isinstance(node.value, bool):
        return float(node.value)
    if isinstance(node, ast.Name) and node.id in names and node.id not in _FUNCS:
        v = names[node.id]
        if not isinstance(v, int | float) or isinstance(v, bool):
            raise ValueError(f"{node.id} is not a number")
        return float(v)
    if isinstance(node, ast.UnaryOp) and isinstance(node.op, ast.USub | ast.UAdd):
        v = _eval(node.operand, names)
        return -v if isinstance(node.op, ast.USub) else v
    if isinstance(node, ast.BinOp) and type(node.op) in _BIN:
        left, right = _eval(node.left, names), _eval(node.right, names)
        if isinstance(node.op, ast.Pow) and (abs(right) > 100 or abs(left) > 1e6):
            raise ValueError("exponent too large")
        return float(_BIN[type(node.op)](left, right))
    if (isinstance(node, ast.Call) and isinstance(node.func, ast.Name) and node.func.id in _FUNCS
            and not node.keywords and len(node.args) <= 8):
        args = [_eval(a, names) for a in node.args]
        if node.func.id == "round" and len(args) == 2:
            return float(round(args[0], int(args[1])))
        return float(_FUNCS[node.func.id](*args))
    raise ValueError("unsupported expression")


def evaluate(expr: str, names: Mapping[str, float] | None = None) -> float:
    try:
        tree = ast.parse(expr, mode="eval")
    except SyntaxError as e:
        raise ValueError("syntax error") from e
    try:
        v = _eval(tree, names or {})
    except (ZeroDivisionError, OverflowError, TypeError) as e:
        raise ValueError(type(e).__name__) from e
    if not math.isfinite(v):
        raise ValueError("result is not finite")
    return v
