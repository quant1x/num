"""比较与逻辑族（spec）。

口径：`x` 为标量或等长序列；比较对 `NaN` 一律为 `False`；逻辑按「非零为真」判定。
`and` / `or` / `not` 是 Python 关键字，故落成 `logic_and` / `logic_or` / `logic_not`。"""

from __future__ import annotations

import builtins

from collections.abc import Sequence

from .arithmetics import _pairwise


def gt(x: Sequence[float], y: float | Sequence[float]) -> list[bool]:
    """逐元素 `x > y`。"""
    return [left > right for left, right in _pairwise(x, y)]


def gte(x: Sequence[float], y: float | Sequence[float]) -> list[bool]:
    """逐元素 `x >= y`。"""
    return [left >= right for left, right in _pairwise(x, y)]


def lt(x: Sequence[float], y: float | Sequence[float]) -> list[bool]:
    """逐元素 `x < y`。"""
    return [left < right for left, right in _pairwise(x, y)]


def lte(x: Sequence[float], y: float | Sequence[float]) -> list[bool]:
    """逐元素 `x <= y`。"""
    return [left <= right for left, right in _pairwise(x, y)]


def logic_and(x: Sequence[float], y: float | Sequence[float]) -> list[bool]:
    """逐元素逻辑与（两侧都非零为真）。"""
    return [bool(left) and bool(right) for left, right in _pairwise(x, y)]


def logic_or(x: Sequence[float], y: float | Sequence[float]) -> list[bool]:
    """逐元素逻辑或（任一侧非零为真）。"""
    return [bool(left) or bool(right) for left, right in _pairwise(x, y)]


def logic_not(x: Sequence[float]) -> list[bool]:
    """逐元素逻辑非。"""
    return [not bool(value) for value in x]

# 全真判定（spec）。
#
# 口径：所有元素非零为 `True`；空输入为 `True`（空真，与 Go 的 `All` 一致）。


def all(x: Sequence[float]) -> bool:  # noqa: A001 - 与合同名 ALL 保持一致
    """返回是否所有元素都为真。"""
    return builtins.all(bool(value) for value in x)

# 任一为真（spec）。
#
# 口径：任一元素非零为 `True`；空输入为 `False`。


def any(x: Sequence[float]) -> bool:  # noqa: A001 - 与合同名 ANY 保持一致
    """返回是否存在为真的元素。"""
    return builtins.any(bool(value) for value in x)

# 逐元素相等 / 不等（spec）。
#
# 口径与 Go 的 `Equal` / `NotEqual` 一致：按 `==` 比较，**NaN 与自身不相等**；
# 两条序列必须等长。


def equal(x: Sequence[float], y: Sequence[float]) -> list[bool]:
    """返回逐元素是否相等。"""
    if len(x) != len(y):
        raise ValueError("equal: 两条序列长度不一致")
    return [left == right for left, right in zip(x, y)]


def not_equal(x: Sequence[float], y: Sequence[float]) -> list[bool]:
    """返回逐元素是否不等。"""
    if len(x) != len(y):
        raise ValueError("not_equal: 两条序列长度不一致")
    return [left != right for left, right in zip(x, y)]
