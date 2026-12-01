//! 与 arithmetics.go 同语义：四则运算族。
//!
//! Go 侧按运行期 `[]T` 的类型切到 f32 / f64 / 泛型路径；Zig 的元素类型在编译期已知，
//! 由调用方直接给出对应实现，本文件只保留输入校验与空输入约定。

const std = @import("std");
const support = @import("support.zig");

pub fn unary_operations(
    comptime T: type,
    allocator: std.mem.Allocator,
    x: []const T,
    apply: *const fn (std.mem.Allocator, []const T) anyerror![]T,
) ![]T {
    if (x.len == 0) return allocator.alloc(T, 0);
    return apply(allocator, x);
}

pub fn unary_operations1(
    comptime T: type,
    x: []const T,
    apply: *const fn ([]const T) T,
) T {
    if (x.len == 0) return std.mem.zeroes(T);
    return apply(x);
}

pub fn unary_operations2(
    comptime T: type,
    comptime E: type,
    x: []const T,
    apply: *const fn ([]const T) E,
) E {
    if (x.len == 0) return std.mem.zeroes(E);
    return apply(x);
}

pub fn binary_operations(
    comptime T: type,
    allocator: std.mem.Allocator,
    x: []const T,
    y: []const T,
    apply: *const fn (std.mem.Allocator, []const T, []const T) anyerror![]T,
) ![]T {
    if (x.len == 0) return allocator.alloc(T, 0);
    return apply(allocator, x, y);
}

pub fn binary_operations2(
    comptime T: type,
    comptime E: type,
    allocator: std.mem.Allocator,
    x: []const T,
    y: []const T,
    apply: *const fn (std.mem.Allocator, []const T, []const T) anyerror![]E,
) ![]E {
    if (x.len == 0) return allocator.alloc(E, 0);
    return apply(allocator, x, y);
}

const BinOp = enum { add, sub, mul, div };

/// 逐元素二元运算：整块走 `@Vector`（32 字节一块，与 Go 的块大小一致），尾元素标量补齐。
/// 第二个操作数比第一个短时，缺位按 NaN 参与（与 Go 的 AnyToSlice 补默认值同口径）。
fn binary_kernel(
    comptime T: type,
    comptime op: BinOp,
    allocator: std.mem.Allocator,
    x: []const T,
    y: []const T,
) ![]T {
    support.assert_float(T);
    const lanes = support.vec_len(T);
    const V = @Vector(lanes, T);
    const out = try allocator.alloc(T, x.len);
    const common = @min(x.len, y.len);

    var index: usize = 0;
    while (index + lanes <= common) : (index += lanes) {
        const left: V = x[index..][0..lanes].*;
        const right: V = y[index..][0..lanes].*;
        const result: V = switch (op) {
            .add => left + right,
            .sub => left - right,
            .mul => left * right,
            .div => left / right,
        };
        out[index..][0..lanes].* = result;
    }
    while (index < x.len) : (index += 1) {
        const right = support.at_or_nan(T, y, index);
        out[index] = switch (op) {
            .add => x[index] + right,
            .sub => x[index] - right,
            .mul => x[index] * right,
            .div => x[index] / right,
        };
    }
    return out;
}

/// 按第一个操作数长度对齐，第二个短补 NaN。
pub fn add(comptime T: type, allocator: std.mem.Allocator, x: []const T, y: []const T) ![]T {
    return binary_kernel(T, .add, allocator, x, y);
}

pub fn div(comptime T: type, allocator: std.mem.Allocator, x: []const T, y: []const T) ![]T {
    return binary_kernel(T, .div, allocator, x, y);
}

pub fn mul(comptime T: type, allocator: std.mem.Allocator, x: []const T, y: []const T) ![]T {
    return binary_kernel(T, .mul, allocator, x, y);
}

pub fn sub(comptime T: type, allocator: std.mem.Allocator, x: []const T, y: []const T) ![]T {
    return binary_kernel(T, .sub, allocator, x, y);
}
