"""逐元素加法（spec）。

口径：`y` 可以是标量或等长序列；两条序列长度不等抛 `ValueError`。"""

from __future__ import annotations

import math

from collections.abc import Sequence

Number = int | float


def _pairwise(x: Sequence[float], y: Number | Sequence[float]) -> list[tuple[float, float]]:
    # bool 是 int 的子类，但不是合法的数值操作数：先挡掉，避免落到下面的序列分支。
    if isinstance(y, bool):
        raise TypeError("不支持 bool 操作数")
    if isinstance(y, (int, float)):
        return [(value, float(y)) for value in x]
    if len(x) != len(y):
        raise ValueError("两条序列长度不一致")
    return list(zip(x, y))


def add(x: Sequence[float], y: Number | Sequence[float]) -> list[float]:
    """返回逐元素和。"""
    return [left + right for left, right in _pairwise(x, y)]

# 逐元素减法（spec）。
#
# 口径：`y` 可以是标量或等长序列；长度不等抛 `ValueError`。


def sub(x: Sequence[float], y: float | Sequence[float]) -> list[float]:
    """返回逐元素差。"""
    return [left - right for left, right in _pairwise(x, y)]

# 逐元素乘法（spec）。
#
# 口径：`y` 可以是标量或等长序列；长度不等抛 `ValueError`。


def mul(x: Sequence[float], y: float | Sequence[float]) -> list[float]:
    """返回逐元素积。"""
    return [left * right for left, right in _pairwise(x, y)]

# 逐元素除法（spec）。
#
# 口径：`y` 可以是标量或等长序列；长度不等抛 `ValueError`。
# 按 IEEE 754 处理除零（Python 的 `/` 会抛 `ZeroDivisionError`，这里显式实现）：
#
# - 被除数为 `NaN` → `NaN`；
# - `0/0` → `NaN`；
# - 非零 / `±0` → `±Inf`，符号由两侧符号相乘决定。


def _divide(numerator: float, denominator: float) -> float:
    if math.isnan(numerator):
        return math.nan
    if denominator == 0:
        if numerator == 0:
            return math.nan
        return math.copysign(math.inf, numerator) * math.copysign(1.0, denominator)
    return numerator / denominator


def div(x: Sequence[float], y: float | Sequence[float]) -> list[float]:
    """返回逐元素商。"""
    return [_divide(left, right) for left, right in _pairwise(x, y)]
