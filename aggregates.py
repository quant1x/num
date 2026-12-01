"""求和（spec）。

口径（与 Go 的 `Sum` / `__go_sum` 一致）：

- 顺序累加，不做分块或并行 —— 归约顺序敏感（CONTRIBUTING §5.6.3）；
- 空输入返回 `0.0`；
- `NaN` 参与累加后结果仍为 `NaN`（IEEE 754 传播）。"""

from __future__ import annotations

import math

from collections.abc import Sequence


def sum(x: Sequence[float]) -> float:  # noqa: A001 - 与合同名 SUM 保持一致
    """返回 x 的累加和。"""
    total = 0.0
    for value in x:
        total += value
    return total

# 前缀和（spec）。
#
# 口径：逐位置累加，返回与输入等长的新序列；空输入返回空序列。


def cumsum(x: Sequence[float]) -> list[float]:
    """返回 x 的前缀和。"""
    out: list[float] = []
    total = 0.0
    for value in x:
        total += value
        out.append(total)
    return out

# 均值（spec）。
#
# 口径：`sum(x) / len(x)`，顺序累加；空输入为 `NaN`（与 Go 的 `Mean` 在空切片上 0/0 的结果一致）。


def mean(x: Sequence[float]) -> float:
    """返回 x 的算术平均。"""
    if len(x) == 0:
        return math.nan
    return sum(x) / len(x)

# 中位数（spec）。
#
# 口径与 `np.median` 一致：
#
# - 空输入 → `NaN`；
# - 任一元素为 `NaN` → `NaN`（NaN 传播）；
# - 其余先排序：偶数长度取中间两值均值，奇数长度取中点，单元素返回其本身。


def median(x: Sequence[float]) -> float:
    """返回排序后的中位数；偶数长度取中间两值均值，任一 NaN 传播。"""
    if len(x) == 0:
        return math.nan
    for value in x:
        if value != value:  # noqa: PLR0124 - NaN 自比较即 NaN 判定
            return math.nan
    ordered = sorted(x)
    if len(ordered) % 2 == 0:
        middle = len(ordered) // 2
        return (ordered[middle - 1] + ordered[middle]) / 2
    return float(ordered[len(ordered) // 2])

# 总体标准差（spec）。
#
# 口径（与 Go 的 `Std` 一致）：两遍算法 —— 先求均值，再求「离差平方」的均值，最后开方；
# 分母是 `n`（总体口径，不是样本的 `n-1`）；空输入返回 `0.0`。


def std(x: Sequence[float]) -> float:
    """返回 x 的总体标准差。"""
    if len(x) == 0:
        return 0.0
    average = mean(x)
    total = 0.0
    for value in x:
        delta = value - average
        total += delta * delta
    return math.sqrt(total / len(x))

# 非零个数（spec）。
#
# 口径：统计非零元素（布尔序列即 `True` 的个数）；空输入为 0。


def count(x: Sequence[float] | Sequence[bool]) -> int:
    """返回 x 中非零元素的个数。"""
    total = 0
    for value in x:
        if value:
            total += 1
    return total

# 方差与协方差（spec）。
#
# 口径（与 Go 的 `Variance` / `Covariance` 一致）：总体口径，分母为 `n`；
# 长度不等或空输入返回 `0.0`（不抛异常）。


def variance(x: Sequence[float]) -> float:
    """返回 x 的总体方差。"""
    if len(x) == 0:
        return 0.0
    average = mean(x)
    total = 0.0
    for value in x:
        delta = value - average
        total += delta * delta
    return total / len(x)


def covariance(x: Sequence[float], y: Sequence[float]) -> float:
    """返回 x 与 y 的总体协方差。"""
    if len(x) != len(y) or len(x) == 0:
        return 0.0
    mean_x = mean(x)
    mean_y = mean(y)
    total = 0.0
    for left, right in zip(x, y):
        total += (left - mean_x) * (right - mean_y)
    return total / len(x)
