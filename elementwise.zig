//! 与 elementwise.go 同语义：逐元素一元运算族。

const std = @import("std");
const support = @import("support.zig");

const UnOp = enum { abs, sqrt };

/// 逐元素一元运算：整块走 `@Vector`（32 字节一块），尾元素标量补齐。
fn unary_kernel(comptime T: type, comptime op: UnOp, allocator: std.mem.Allocator, x: []const T) ![]T {
    support.assert_float(T);
    const lanes = support.vec_len(T);
    const V = @Vector(lanes, T);
    const out = try allocator.alloc(T, x.len);

    var index: usize = 0;
    while (index + lanes <= x.len) : (index += lanes) {
        const input: V = x[index..][0..lanes].*;
        const result: V = switch (op) {
            .abs => @abs(input),
            .sqrt => @sqrt(input),
        };
        out[index..][0..lanes].* = result;
    }
    while (index < x.len) : (index += 1) {
        out[index] = switch (op) {
            .abs => @abs(x[index]),
            .sqrt => @sqrt(x[index]),
        };
    }
    return out;
}

pub fn abs(comptime T: type, allocator: std.mem.Allocator, x: []const T) ![]T {
    return unary_kernel(T, .abs, allocator, x);
}

/// 有符号整型逐元素绝对值。
pub fn abs_int(comptime T: type, allocator: std.mem.Allocator, x: []const T) ![]T {
    if (@typeInfo(T) != .int) @compileError("需要整型");
    const out = try allocator.alloc(T, x.len);
    for (x, 0..) |value, index| out[index] = if (value < 0) -value else value;
    return out;
}

pub fn abs_float32(allocator: std.mem.Allocator, x: []const f32) ![]f32 {
    return abs(f32, allocator, x);
}

pub fn abs_float64(allocator: std.mem.Allocator, x: []const f64) ![]f64 {
    return abs(f64, allocator, x);
}

pub fn sqrt(comptime T: type, allocator: std.mem.Allocator, x: []const T) ![]T {
    return unary_kernel(T, .sqrt, allocator, x);
}

fn powi(comptime T: type, base: T, exponent: i32) T {
    var result: T = 1;
    var factor = base;
    var power: u32 = @intCast(if (exponent < 0) -exponent else exponent);
    while (power > 0) : (power >>= 1) {
        if (power & 1 == 1) result *= factor;
        factor *= factor;
    }
    return if (exponent < 0) 1 / result else result;
}

pub fn pow_integer(comptime T: type, allocator: std.mem.Allocator, x: []const T, n: i32) ![]T {
    support.assert_float(T);
    const out = try allocator.alloc(T, x.len);
    for (x, 0..) |value, index| {
        out[index] = powi(T, value, n);
    }
    return out;
}

/// pow_float 按第一个操作数长度对齐，第二个短补 NaN。
pub fn pow_float(comptime T: type, allocator: std.mem.Allocator, x: []const T, y: []const T) ![]T {
    support.assert_float(T);
    const out = try allocator.alloc(T, x.len);
    for (0..x.len) |index| {
        out[index] = std.math.pow(T, x[index], support.at_or_nan(T, y, index));
    }
    return out;
}

pub fn expm1(comptime T: type, allocator: std.mem.Allocator, x: []const T) ![]T {
    support.assert_float(T);
    const out = try allocator.alloc(T, x.len);
    for (x, 0..) |value, index| {
        out[index] = std.math.expm1(value);
    }
    return out;
}

pub fn log1p(comptime T: type, allocator: std.mem.Allocator, x: []const T) ![]T {
    support.assert_float(T);
    const out = try allocator.alloc(T, x.len);
    for (x, 0..) |value, index| {
        out[index] = @log(1 + value);
    }
    return out;
}
