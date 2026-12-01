"""逐元素取小（spec）。

口径与 Go 一致：**只在 `y < x` 时覆盖**，`NaN` 不传播；两条序列必须等长。"""

from __future__ import annotations

import builtins

from collections.abc import Sequence


def minimum(x: Sequence[float], y: Sequence[float]) -> list[float]:
    """返回逐元素较小者。"""
    if len(x) != len(y):
        raise ValueError("minimum: 两条序列长度不一致")
    return [builtins.min(left, right) for left, right in zip(x, y)]

# 最小值（spec）。
#
# 口径：顺序扫描，返回首个最小值的**值**（不是下标）；空输入返回 `0.0`（与 Go 的 `Min` 一致）。


def min(x: Sequence[float]) -> float:  # noqa: A001 - 与合同名 MIN 保持一致
    """返回 x 的最小值。"""
    if len(x) == 0:
        return 0.0
    best = x[0]
    for value in x[1:]:
        if value < best:  # noqa: PLR1730 - 调用内建 min 会递归到本函数
            best = value
    return best

# 最小值下标（spec）。
#
# 口径：返回**首个**最小值的下标；空输入返回 `-1`。


def argmin(x: Sequence[float]) -> int:
    """返回 x 中首个最小值的下标。"""
    if len(x) == 0:
        return -1
    best = 0
    for index in range(1, len(x)):
        if x[index] < x[best]:
            best = index
    return best
