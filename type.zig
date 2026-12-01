//! 与 type.go 同语义：类型边界。
//!
//! 无效值口径（Go 与 C++ 一致）：浮点 NaN、整型 0、bool false；判无效时 NaN 与 ±Inf 都算。

const std = @import("std");
const support = @import("support.zig");

/// type_default 返回类型的无效值：浮点 NaN、整型 0、bool false。
pub fn type_default(comptime T: type) T {
    if (@typeInfo(T) == .float) return std.math.nan(T);
    if (@typeInfo(T) == .bool) return false;
    return 0;
}

/// is_nan 按 Go 口径：NaN 与 ±Inf 都算无效值。
pub fn is_nan(comptime T: type, value: T) bool {
    return support.is_invalid(T, value);
}

/// dtype2int 与 to_int32 同义：向零截断。
pub fn dtype2int(allocator: std.mem.Allocator, x: []const f64) ![]i32 {
    const out = try allocator.alloc(i32, x.len);
    for (x, 0..) |value, index| {
        out[index] = std.math.lossyCast(i32, value);
    }
    return out;
}

/// any2dtype any 值按 dtype 口径取值。
pub fn any2dtype(value: @import("value.zig").Value) f64 {
    return @import("convert.zig").any_to_float64(value);
}
