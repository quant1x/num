//! 与 maximum.go 同语义：取大与极值下标族。

const std = @import("std");
const support = @import("support.zig");

/// NaN 只在 `y > x` 成立时被覆盖，不传播。
pub fn maximum(comptime T: type, allocator: std.mem.Allocator, x: []const T, y: []const T) ![]T {
    support.assert_float(T);
    const size = @max(x.len, y.len);
    const out = try allocator.alloc(T, size);
    for (0..size) |index| {
        const left = support.at_or_nan(T, x, index);
        const right = support.at_or_nan(T, y, index);
        out[index] = if (right > left) right else left;
    }
    return out;
}

/// 空输入返回 NaN。
pub fn max(comptime T: type, x: []const T) T {
    support.assert_float(T);
    if (x.len == 0) return support.nan(T);
    var value = x[0];
    for (x[1..]) |item| {
        if (item > value) value = item;
    }
    return value;
}

/// 空输入返回 -1。
pub fn argmax(comptime T: type, x: []const T) i64 {
    support.assert_float(T);
    if (x.len == 0) return -1;
    var index: usize = 0;
    var value = x[0];
    for (x[1..], 1..) |item, position| {
        if (item > value) {
            value = item;
            index = position;
        }
    }
    return @intCast(index);
}
