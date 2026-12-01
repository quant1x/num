//! 与 builtin.go 同语义：容器适配、any 转换与运行期加速开关。

const std = @import("std");
const manipulate = @import("manipulate.zig");
const parse = @import("convert.zig");
const rolling_mod = @import("rolling.zig");
const type_default = @import("type.zig").type_default;
const value_mod = @import("value.zig");

pub const Value = value_mod.Value;

var enabled: bool = true;

/// 非线程安全，只允许在用例与基准里切换。
pub fn get_avx2_enabled() bool {
    return enabled;
}

pub fn set_avx2_enabled(value: bool) void {
    enabled = value;
}

/// NdArray 泛型切片上的平移与滚动方法。
pub fn NdArray(comptime T: type) type {
    return struct {
        data: []T,

        pub fn shift(self: @This(), allocator: std.mem.Allocator, n: i64) ![]T {
            return manipulate.shift(T, allocator, self.data, n);
        }

        pub fn checkBoundary(self: @This(), index: i64) bool {
            return index >= 0 and index < @as(i64, @intCast(self.data.len));
        }

        pub fn rolling(self: @This(), allocator: std.mem.Allocator, window: rolling_mod.Window, apply: *const fn (usize, T) T) ![]T {
            const out = try allocator.alloc(T, self.data.len);
            const fallback = type_default(T);
            for (self.data, 0..) |value, index| {
                const period = window.at(index);
                if (period < 0) {
                    out[index] = fallback;
                    continue;
                }
                const target = @as(i64, @intCast(index)) - period;
                if (target < 0 or target >= @as(i64, @intCast(self.data.len))) {
                    out[index] = fallback;
                } else {
                    out[index] = apply(index, self.data[@intCast(target)]);
                }
                _ = value;
            }
            return out;
        }
    };
}

fn from_f64(comptime T: type, number: f64) T {
    return switch (@typeInfo(T)) {
        .float => @floatCast(number),
        .int => std.math.lossyCast(T, number),
        .bool => number != 0,
        else => @compileError("不支持的切片元素类型"),
    };
}

fn from_i64(comptime T: type, number: i64) T {
    return switch (@typeInfo(T)) {
        .int => @intCast(number),
        .float => @floatFromInt(number),
        .bool => number != 0,
        else => @compileError("不支持的切片元素类型"),
    };
}

fn from_bool(comptime T: type, flag: bool) T {
    return switch (@typeInfo(T)) {
        .bool => flag,
        .int => if (flag) 1 else 0,
        .float => if (flag) 1 else 0,
        else => @compileError("不支持的切片元素类型"),
    };
}

fn from_text(comptime T: type, text: []const u8) T {
    return switch (@typeInfo(T)) {
        .bool => parse.parse_bool(text),
        .int => @intCast(parse.parse_int64(text)),
        .float => @floatCast(parse.parse_float64(text)),
        else => @compileError("不支持的切片元素类型"),
    };
}

/// any_to_generic 标量值转目标类型，未命中回落类型默认值。
pub fn any_to_generic(comptime T: type, v: Value) T {
    return switch (v) {
        .none => type_default(T),
        .boolean => |flag| from_bool(T, flag),
        .integer => |number| from_i64(T, number),
        .float => |number| from_f64(T, number),
        .text => |text| from_text(T, text),
        .floats, .integers, .booleans, .texts => type_default(T),
    };
}

fn repeat_value(comptime T: type, allocator: std.mem.Allocator, element: T, n: usize) ![]T {
    const out = try allocator.alloc(T, n);
    @memset(out, element);
    return out;
}

/// any_to_slice 标量重复 N 次；切片逐元素转换后按 N 对齐（截断或补默认值）。
pub fn any_to_slice(comptime T: type, allocator: std.mem.Allocator, v: Value, n: usize) ![]T {
    return switch (v) {
        .none => repeat_value(T, allocator, type_default(T), n),
        .boolean, .integer, .float, .text => repeat_value(T, allocator, any_to_generic(T, v), n),
        .floats => |values| blk: {
            const converted = try allocator.alloc(T, values.len);
            defer allocator.free(converted);
            for (values, 0..) |number, index| converted[index] = from_f64(T, number);
            break :blk manipulate.@"align"(T, allocator, converted, type_default(T), n);
        },
        .integers => |values| blk: {
            const converted = try allocator.alloc(T, values.len);
            defer allocator.free(converted);
            for (values, 0..) |number, index| converted[index] = from_i64(T, number);
            break :blk manipulate.@"align"(T, allocator, converted, type_default(T), n);
        },
        .booleans => |values| blk: {
            const converted = try allocator.alloc(T, values.len);
            defer allocator.free(converted);
            for (values, 0..) |flag, index| converted[index] = from_bool(T, flag);
            break :blk manipulate.@"align"(T, allocator, converted, type_default(T), n);
        },
        .texts => |values| blk: {
            const converted = try allocator.alloc(T, values.len);
            defer allocator.free(converted);
            for (values, 0..) |text, index| converted[index] = from_text(T, text);
            break :blk manipulate.@"align"(T, allocator, converted, type_default(T), n);
        },
    };
}
