//! 与 aggregates.go 同语义：归约与统计族。

const stdlib = @import("std");
const support = @import("support.zig");

pub fn sum(comptime T: type, x: []const T) T {
    return support.reduce2(T, .sum, x, x);
}

pub fn cumsum(comptime T: type, allocator: stdlib.mem.Allocator, x: []const T) ![]T {
    support.assert_float(T);
    const out = try allocator.alloc(T, x.len);
    var total: T = 0;
    for (x, 0..) |value, index| {
        total += value;
        out[index] = total;
    }
    return out;
}

pub fn mean(comptime T: type, x: []const T) T {
    support.assert_float(T);
    if (x.len == 0) return support.nan(T);
    return sum(T, x) / @as(T, @floatFromInt(x.len));
}

/// 空输入 NaN、单元素返回其本身、偶数位取中间两值平均；任一 NaN 传播。
pub fn median(comptime T: type, allocator: stdlib.mem.Allocator, x: []const T) !T {
    support.assert_float(T);
    if (x.len == 0) return support.nan(T);
    for (x) |value| {
        if (stdlib.math.isNan(value)) return support.nan(T);
    }
    const ordered = try allocator.alloc(T, x.len);
    defer allocator.free(ordered);
    @memcpy(ordered, x);
    stdlib.mem.sort(T, ordered, {}, stdlib.sort.asc(T));
    const half = ordered.len / 2;
    if (ordered.len % 2 == 0) {
        return (ordered[half - 1] + ordered[half]) / @as(T, 2);
    }
    return ordered[half];
}

pub fn std(comptime T: type, x: []const T) T {
    support.assert_float(T);
    if (x.len == 0) return support.nan(T);
    return @sqrt(variance(T, x));
}

pub fn count(comptime T: type, x: []const T) usize {
    support.assert_float(T);
    var total: usize = 0;
    for (x) |value| {
        if (value != 0) total += 1;
    }
    return total;
}

pub fn count_true(x: []const bool) usize {
    var total: usize = 0;
    for (x) |value| {
        if (value) total += 1;
    }
    return total;
}

/// 总体方差（ddof=0）；空输入返回 0。
pub fn variance(comptime T: type, x: []const T) T {
    support.assert_float(T);
    if (x.len == 0) return 0;
    const average = mean(T, x);
    var total: T = 0;
    for (x) |value| {
        const delta = value - average;
        total += delta * delta;
    }
    return total / @as(T, @floatFromInt(x.len));
}

/// 总体协方差；长度不等或为空返回 0。
pub fn covariance(x: []const f64, y: []const f64) f64 {
    if (x.len != y.len or x.len == 0) return 0;
    const mean_x = mean(f64, x);
    const mean_y = mean(f64, y);
    var total: f64 = 0;
    for (x, y) |left, right| {
        total += (left - mean_x) * (right - mean_y);
    }
    return total / @as(f64, @floatFromInt(x.len));
}
