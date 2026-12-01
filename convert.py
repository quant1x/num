"""布尔数值转换（spec）。

口径：`True → 1`、`False → 0`；分别提供 int64 与 float64 两种落点。"""

from __future__ import annotations

import math
import struct

from collections.abc import Sequence


def bool_to_int64(x: Sequence[bool]) -> list[int]:
    """返回 1 / 0 序列。"""
    return [1 if value else 0 for value in x]


def bool_to_float64(x: Sequence[bool]) -> list[float]:
    """返回 1.0 / 0.0 序列。"""
    return [1.0 if value else 0.0 for value in x]


def slice_to_bool(x: Sequence[float | int | bool]) -> list[bool]:
    """把数值切片转成布尔切片：非零为真。"""
    return [bool(value) for value in x]

# float32 切片转换（spec，对应 Go 的 `SliceToFloat32`）。
#
# 口径：数值收窄到 f32 精度后回落 f64 表示，布尔按 1.0 / 0.0。


def _narrow_f32(value: float) -> float:
    return struct.unpack("f", struct.pack("f", value))[0]


def slice_to_float32(x: Sequence[float | bool]) -> list[float]:
    """把数值切片转成 f32 精度（以 Python float 承载）。"""
    return [_narrow_f32(float(value)) for value in x]

# 整型切片转换（spec，对应 Go 的 `SliceToInts`）。
#
# 口径：数值向零截断（1.9 → 1、-2.9 → -2），布尔按 1 / 0 处理。


def slice_to_int(x: Sequence[float | bool]) -> list[int]:
    """把数值切片转成整型切片（向零截断）。"""
    return [math.trunc(float(value)) for value in x]

# 字符串判据（spec，对应 Go 的 `type_strings.go` / `type_bool.go`）。
#
# - `is_empty(text)`：去掉空白后为空串；
# - `string_is_nan(text)`：去空白、转小写后等于 `nan`；
# - `string_is_true` / `string_is_false`：**精确匹配**（Go 不做 trim），覆盖英文、数字与中文写法。
#
# 注意：`parse_*` 系列在调这两个判据前会先判空，但不会 trim，所以 `" true"` 不算真值。

_TRUE_TEXTS = frozenset({"true", "TRUE", "True", "y", "Y", "yes", "Yes", "YES", "on", "On", "ON",
                         "1", "真", "对", "好"})
_FALSE_TEXTS = frozenset({"false", "FALSE", "False", "n", "N", "no", "No", "NO", "off", "Off", "OFF",
                          "0", "假", "错", "坏"})


def is_empty(text: str) -> bool:
    """去掉首尾空白后是否为空。"""
    return text.strip() == ""


def string_is_nan(text: str) -> bool:
    """去空白、转小写后是否为 `nan`。"""
    return text.strip().lower() == "nan"


def string_is_true(text: str) -> bool:
    """是否属于真值文本（精确匹配）。"""
    return text in _TRUE_TEXTS


def string_is_false(text: str) -> bool:
    """是否属于假值文本（精确匹配）。"""
    return text in _FALSE_TEXTS
