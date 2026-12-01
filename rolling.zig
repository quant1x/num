//! 与 rolling.go 同语义：滑动窗口族。

const std = @import("std");
const support = @import("support.zig");

/// 每个位置的窗口切片；窗口不足时为空切片。
pub fn rolling(comptime T: type, allocator: std.mem.Allocator, x: []const T, window: Window, min_periods: ?i64) ![][]T {
    support.assert_float(T);
    const minimum = min_periods orelse 0;
    const out = try allocator.alloc([]T, x.len);
    for (0..x.len) |index| {
        const size = window.at(index);
        const available: i64 = @intCast(index + 1);
        const length: ?i64 = if (size < 0)
            null
        else if (minimum <= 0)
            (if (size > available) null else size)
        else if (size > available)
            (if (available < minimum) null else available)
        else if (size < minimum)
            null
        else
            size;
        if (length) |value| {
            const count: usize = @intCast(value);
            const start = index + 1 - count;
            out[index] = try allocator.dupe(T, x[start .. index + 1]);
        } else {
            out[index] = try allocator.alloc(T, 0);
        }
    }
    return out;
}

/// 对每个完整窗口求值；窗口不足时填 NaN。
pub fn rolling_apply(comptime T: type, allocator: std.mem.Allocator, x: []const T, window: Window, apply: *const fn (f64, []const T) T) ![]T {
    support.assert_float(T);
    const out = try allocator.alloc(T, x.len);
    for (0..x.len) |index| {
        const size = window.at(index);
        if (size <= 0 or size > @as(i64, @intCast(index + 1))) {
            out[index] = support.nan(T);
            continue;
        }
        const count: usize = @intCast(size);
        out[index] = apply(@floatFromInt(size), x[index + 1 - count .. index + 1]);
    }
    return out;
}

/// 窗口内均值，用于 rolling_apply 的 fixture。
pub fn mean_of_window(comptime T: type, count: f64, values: []const T) T {
    var total: T = 0;
    for (values) |value| total += value;
    return total / @as(T, @floatCast(count));
}

pub const Period = struct {
    value: f64,
    good: bool,
};

pub const Periods = struct {
    array: []const f64,
    constant: f64,
    min: i64,

    /// 越界返回常量；窗口不足或为负时 good = false。
    pub fn at(self: Periods, index: usize) Period {
        var original = self.constant;
        if (index < self.array.len) original = self.array[index];
        if (std.math.isNan(original)) return .{ .value = original, .good = false };
        if (original < 0) return .{ .value = original, .good = false };
        const available: i64 = @intCast(index + 1);
        const window: i64 = @intFromFloat(original);
        if (self.min <= 0) {
            return .{ .value = original, .good = window <= available };
        }
        if (window > available) {
            return .{ .value = @floatFromInt(available), .good = available >= self.min };
        }
        return .{ .value = original, .good = window >= self.min };
    }

    pub fn is_const(self: Periods) bool {
        return self.array.len == 0 and self.constant != 0;
    }
};

pub fn periods(allocator: std.mem.Allocator, array: []const f64, constant: f64, min: i64) !Periods {
    return .{ .array = try allocator.dupe(f64, array), .constant = constant, .min = min };
}

/// Window 是常量窗口或逐位置窗口。
pub const Window = union(enum) {
    constant: i64,
    per_position: []const i64,

    pub fn at(self: Window, index: usize) i64 {
        return switch (self) {
            .constant => |value| value,
            .per_position => |values| if (index < values.len) values[index] else 0,
        };
    }
};

/// rolling_window 从窗口长度序列构造 Window；空序列为常量 0。
pub fn rolling_window(allocator: std.mem.Allocator, values: []const i64) !Window {
    if (values.len == 0) return .{ .constant = 0 };
    if (values.len == 1) return .{ .constant = values[0] };
    return .{ .per_position = try allocator.dupe(i64, values) };
}
