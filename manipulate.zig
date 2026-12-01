//! 与 manipulate.go 同语义：数组变形族。

const std = @import("std");
const support = @import("support.zig");

/// 超长截断、不足补 value。
pub fn @"align"(comptime T: type, allocator: std.mem.Allocator, x: []const T, value: T, n: usize) ![]T {
    if (x.len == n) return allocator.dupe(T, x);
    if (x.len > n) return allocator.dupe(T, x[0..n]);
    const out = try allocator.alloc(T, n);
    @memset(out, value);
    @memcpy(out[0..x.len], x);
    return out;
}

/// 一维时列数为 0。
pub fn shape(comptime T: type, x: []const T) [2]usize {
    return .{ x.len, 0 };
}

pub fn shape_2d(comptime T: type, x: []const []const T) [2]usize {
    return .{ x.len, if (x.len == 0) 0 else x[0].len };
}

/// n > 0 向右、n < 0 向左，越界位填 NaN。
pub fn shift(comptime T: type, allocator: std.mem.Allocator, x: []const T, n: i64) ![]T {
    support.assert_float(T);
    const out = try allocator.alloc(T, x.len);
    @memset(out, support.nan(T));
    if (n == 0) {
        @memcpy(out, x);
        return out;
    }
    const offset: usize = @intCast(if (n < 0) -n else n);
    if (offset >= x.len) return out;
    if (n > 0) {
        @memcpy(out[offset..], x[0 .. x.len - offset]);
    } else {
        @memcpy(out[0 .. x.len - offset], x[offset..]);
    }
    return out;
}

/// 按最长对齐，缺位为默认值（NaN）。
pub fn where_select(comptime T: type, allocator: std.mem.Allocator, condition: []const bool, x: []const T, y: []const T) ![]T {
    support.assert_float(T);
    const size = @max(@max(condition.len, x.len), y.len);
    const out = try allocator.alloc(T, size);
    for (0..size) |index| {
        const keep = if (index < condition.len) condition[index] else false;
        out[index] = if (keep) support.at_or_nan(T, x, index) else support.at_or_nan(T, y, index);
    }
    return out;
}

/// 方向为 `s[i-n] - s[i]`（与 pandas 相反）。
pub fn diff(comptime T: type, allocator: std.mem.Allocator, x: []const T, n: i64) ![]T {
    support.assert_float(T);
    const shifted = try shift(T, allocator, x, n);
    const out = try allocator.alloc(T, x.len);
    for (x, shifted, 0..) |current, previous, index| {
        out[index] = previous - current;
    }
    return out;
}
