"""逐元素取大（spec）。

口径与 Go 一致：**只在 `y > x` 时覆盖**，因此 `NaN` 不传播（`x` 为 `NaN` 且 `y` 不是时结果仍是 `NaN`）。
两条序列必须等长，否则抛 `ValueError`。"""

from __future__ import annotations

import builtins

from collections.abc import Sequence


def maximum(x: Sequence[float], y: Sequence[float]) -> list[float]:
    """返回逐元素较大者。"""
    if len(x) != len(y):
        raise ValueError("maximum: 两条序列长度不一致")
    return [builtins.max(left, right) for left, right in zip(x, y)]

# 最大值（spec）。
#
# 口径：顺序扫描，返回首个最大值的**值**（不是下标）；空输入返回 `0.0`（与 Go 的 `Max` 一致）。


def max(x: Sequence[float]) -> float:  # noqa: A001 - 与合同名 MAX 保持一致
    """返回 x 的最大值。"""
    if len(x) == 0:
        return 0.0
    best = x[0]
    for value in x[1:]:
        if value > best:  # noqa: PLR1730 - 调用内建 max 会递归到本函数
            best = value
    return best

# 最大值下标（spec）。
#
# 口径：返回**首个**最大值的下标；空输入返回 `-1`（与 Go 的 `ArgMax` 一致）。


def argmax(x: Sequence[float]) -> int:
    """返回 x 中首个最大值的下标。"""
    if len(x) == 0:
        return -1
    best = 0
    for index in range(1, len(x)):
        if x[index] > x[best]:
            best = index
    return best
