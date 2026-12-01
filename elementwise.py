"""逐元素绝对值（spec）。

口径：逐元素 `abs`，保持输入长度；`NaN` 仍为 `NaN`，`-0.0` 归一为 `0.0`。"""

from __future__ import annotations

import builtins
import math

from collections.abc import Sequence


def abs(x: Sequence[float]) -> list[float]:  # noqa: A001 - 与合同名 ABS 保持一致
    """返回 x 的逐元素绝对值。"""
    return [builtins.abs(value) for value in x]

# 逐元素平方根（spec）。
#
# 口径：负数返回 `NaN`（不是抛异常），`NaN` 仍为 `NaN`。


def sqrt(x: Sequence[float]) -> list[float]:
    """返回 x 的逐元素平方根。"""
    out: list[float] = []
    for value in x:
        if math.isnan(value) or value < 0:
            out.append(math.nan)
        else:
            out.append(math.sqrt(value))
    return out

# 指数与对数的「1±x」形态（spec）。
#
# `expm1(x) = e^x - 1`、`log1p(x) = ln(1 + x)`；小值附近用专用实现保精度（Python 的 `math` 已提供）。
# `log1p(-1)` 返回 `-Inf`，小于 -1 返回 `NaN`（IEEE 754）。


def expm1(x: Sequence[float]) -> list[float]:
    """返回逐元素 `e^x - 1`。"""
    return [math.expm1(value) for value in x]


def log1p(x: Sequence[float]) -> list[float]:
    """返回逐元素 `ln(1 + x)`。"""
    out: list[float] = []
    for value in x:
        if value == -1:
            out.append(-math.inf)
        elif value < -1:
            out.append(math.nan)
        else:
            out.append(math.log1p(value))
    return out
