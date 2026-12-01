"""长度对齐（spec）。

口径与 Go 的 `Align` 一致：长度不足用 `value` 补齐，超出则截断，结果长度恰为 `n`。"""

from __future__ import annotations

import math

from collections.abc import Sequence


def align(x: Sequence[float], value: float, n: int) -> list[float]:
    """把 x 对齐到长度 n。"""
    out = list(x[:n])
    if len(out) < n:
        out.extend([value] * (n - len(out)))
    return out

# 形状查询（spec）。
#
# 口径与 Go 的 `Shape` 一致：一维返回 `(len, 0)`，二维返回 `(行, 列)`。


def shape(x) -> tuple[int, int]:
    """返回 (行, 列)；一维的第二维为 0。"""
    if len(x) == 0:
        return (0, 0)
    first = x[0]
    if isinstance(first, (list, tuple)):
        return (len(x), len(first))
    return (len(x), 0)

# 索引平移（spec）。
#
# 口径与 Go 一致：`n > 0` 向右（取 `x[i-n]`），`n < 0` 向左（取 `x[i-n]`），越界位填 `NaN`；
# `n == 0` 返回原序列的副本。


def shift(x: Sequence[float], n: int) -> list[float]:
    """返回平移 n 位后的序列。"""
    out = [math.nan] * len(x)
    for index in range(len(x)):
        source = index - n
        if 0 <= source < len(x):
            out[index] = x[source]
    return out

# 条件选择（spec）。
#
# 口径与 NumPy 的 `where` 一致：`condition` 为真取 `x`，否则取 `y`；三个序列等长。
# Go 的 `Where` 要求条件与取值同类型，Python 侧按真值判断。


def where(condition: Sequence[bool], x: Sequence[float], y: Sequence[float]) -> list[float]:
    """按条件从 x / y 中逐位置取值。"""
    if len(condition) != len(x) or len(x) != len(y):
        raise ValueError("where: 条件与取值长度不一致")
    return [left if flag else right for flag, left, right in zip(condition, x, y)]

# 一阶（或 n 阶）离散差分（spec）。
#
# 口径与 Go 一致：`diff[i] = x[i-n] - x[i]` —— 方向与 pandas / NumPy **相反**；
# 越界位为 `NaN`。


def diff(x: Sequence[float], n: int = 1) -> list[float]:
    """返回方向为 `x[i-n] - x[i]` 的差分序列。"""
    shifted = shift(x, n)
    return [previous - value for previous, value in zip(shifted, x)]
