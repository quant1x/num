//! 跨模块共用的浮点判断与缺位取值。

const std = @import("std");

/// 浮点类型约束：N1 ~ N3 的向量算子只接受 f16 / f32 / f64 / f80 / f128。
pub fn assert_float(comptime T: type) void {
    if (@typeInfo(T) != .float) @compileError("需要浮点类型");
}

pub fn nan(comptime T: type) T {
    assert_float(T);
    return std.math.nan(T);
}

pub fn is_nan(comptime T: type, value: T) bool {
    assert_float(T);
    return std.math.isNan(value);
}

/// 与 Go 的无效值口径一致：NaN 与 ±Inf 都算无效值。
pub fn is_invalid(comptime T: type, value: T) bool {
    assert_float(T);
    return std.math.isNan(value) or std.math.isInf(value);
}

/// 取下标；越界返回 NaN（与 Go 的补位口径一致）。
pub fn at_or_nan(comptime T: type, values: []const T, index: usize) T {
    if (index < values.len) return values[index];
    return nan(T);
}

/// 向量宽度（元素个数）：按 32 字节向量推导，与 Go 的块大小一致（f64 × 4 / f32 × 8）。
pub fn vec_len(comptime T: type) comptime_int {
    return @max(1, 32 / @sizeOf(T));
}

pub const ReduceOp = enum {
    /// 求和：只取 x 侧
    sum,
    /// 乘积和：x[i] * y[i]
    dot,
    /// 差的平方和：(x[i] - y[i])^2
    sq_diff,
    /// 绝对值之和：|x[i]|
    abs,
    /// 差的绝对值之和：|x[i] - y[i]|
    abs_diff,
};

/// 归约内核：整块走 `@Vector` 累加，尾部标量补齐，最后做一次水平求和。
/// 累加是**分块**的（与 Go 的 AVX2 内核同口径），不是逐元素顺序累加。
pub fn reduce2(comptime T: type, comptime op: ReduceOp, x: []const T, y: []const T) T {
    assert_float(T);
    const lanes = vec_len(T);
    const V = @Vector(lanes, T);
    const n = @min(x.len, y.len);

    var acc: V = @splat(0);
    var index: usize = 0;
    while (index + lanes <= n) : (index += lanes) {
        const left: V = x[index..][0..lanes].*;
        const right: V = y[index..][0..lanes].*;
        acc += switch (op) {
            .sum => left,
            .dot => left * right,
            .sq_diff => (left - right) * (left - right),
            .abs => @abs(left),
            .abs_diff => @abs(left - right),
        };
    }

    var total: T = 0;
    inline for (0..lanes) |lane| total += acc[lane];
    while (index < n) : (index += 1) {
        total += switch (op) {
            .sum => x[index],
            .dot => x[index] * y[index],
            .sq_diff => (x[index] - y[index]) * (x[index] - y[index]),
            .abs => @abs(x[index]),
            .abs_diff => @abs(x[index] - y[index]),
        };
    }
    return total;
}
