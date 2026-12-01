"""quant1x num 的 Python spec 包。

包目录就是仓库根：`.py` 与同名 `.go` / `.h` / `.rs` 平铺在同一目录（CONTRIBUTING §3.2）。
Go 侧按功能族一个源文件（`arithmetics.go` / `aggregates.go` / …），Python spec 同样按功能族归集，
族名与 Go 一致；从源码运行时把仓库的**父目录**加入 `sys.path`，再 `import num`；安装后直接 `import num`。

语义以本目录的 `.py` 为准，未落地 spec 的语义仍以 Go 实现为临时基准。
"""

from .aggregates import count, covariance, cumsum, mean, median, std, sum, variance
from .arithmetics import add, div, mul, sub
from .construct import ones, range_float, repeat, zeros
from .convert import bool_to_float64, bool_to_int64
from .decimals import change_rate, decimal, is_nan, net_change_rate
from .elementwise import abs, expm1, log1p, sqrt
from .fillna import fill, fill_na
from .freq import date_range, parse_freq
from .logic import all, any, equal, gt, gte, logic_and, logic_not, logic_or, lt, lte, not_equal
from .manipulate import align, diff, shape, shift, where
from .matrix import dot1d
from .maximum import argmax, max, maximum
from .minimum import argmin, min, minimum
from .polynomial import poly_fit, poly_val
from .rolling import rolling, rolling_apply
from .slope import (
    Line,
    calculate_line_equation,
    cross,
    degrees_to_slope,
    fit_line,
    slope,
    slope_to_degrees,
    triangle_bevel,
)
from .type import dtype2int, type_default

__all__ = [
    "abs", "add", "align", "all", "any", "argmax", "argmin", "bool_to_float64", "bool_to_int64",
    "change_rate", "count", "covariance", "cross", "cumsum", "decimal", "degrees_to_slope", "diff", "div",
    "dot1d", "dtype2int", "equal",
    "expm1", "date_range", "fill", "fill_na", "parse_freq", "gt", "gte", "is_nan", "log1p", "logic_and", "logic_not", "logic_or", "lt", "lte", "Line", "calculate_line_equation", "fit_line",
    "max", "maximum", "mean", "median", "min", "minimum", "mul", "net_change_rate", "not_equal", "ones", "range_float", "poly_fit", "poly_val", "repeat", "rolling",
    "rolling_apply", "shape", "shift", "slope", "slope_to_degrees",
    "sqrt", "std", "sub", "sum", "triangle_bevel", "type_default", "variance", "where", "zeros",
]
