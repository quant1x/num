//! 与 convert.go 同语义：类型转换族。
//!
//! 覆盖 bool / 整型 / 浮点 / 字符串之间的互转、切片转换与字符串解析。口径以 Go 为准：
//! 字符串判据按词表精确匹配（先 trim），数值解析失败回落默认值而不是抛错。

const std = @import("std");

/// bool_to_f64 布尔转 f64：true = 1，false = 0。
pub fn bool_to_f64(value: bool) f64 {
    return if (value) 1.0 else 0.0;
}

/// bool_to_i64 布尔转 i64。
pub fn bool_to_i64(value: bool) i64 {
    return if (value) 1 else 0;
}

/// bools_to_f64 布尔切片转 f64。
pub fn bools_to_f64(allocator: std.mem.Allocator, values: []const bool) ![]f64 {
    const out = try allocator.alloc(f64, values.len);
    for (values, 0..) |value, index| {
        out[index] = bool_to_f64(value);
    }
    return out;
}

/// string_is_true 真值词表：true / y / yes / on / 1 / 真 / 对 / 好。
pub fn string_is_true(text: []const u8) bool {
    const value = std.mem.trim(u8, text, " \t\r\n");
    const truthy = [_][]const u8{ "true", "TRUE", "True", "y", "Y", "yes", "Yes", "YES", "on", "On", "ON", "1", "真", "对", "好" };
    for (truthy) |candidate| {
        if (std.mem.eql(u8, value, candidate)) return true;
    }
    return false;
}

/// string_is_false 假值词表：false / n / no / off / 0 / 假 / 错 / 坏。
pub fn string_is_false(text: []const u8) bool {
    const value = std.mem.trim(u8, text, " \t\r\n");
    const falsy = [_][]const u8{ "false", "FALSE", "False", "n", "N", "no", "No", "NO", "off", "Off", "OFF", "0", "假", "错", "坏" };
    for (falsy) |candidate| {
        if (std.mem.eql(u8, value, candidate)) return true;
    }
    return false;
}

/// is_empty 去掉首尾空白后为空即算空。
pub fn is_empty(text: []const u8) bool {
    return std.mem.trim(u8, text, " \t\r\n").len == 0;
}

/// string_is_nan 去空白、忽略大小写后等于 "nan"。
pub fn string_is_nan(text: []const u8) bool {
    return std.ascii.eqlIgnoreCase(std.mem.trim(u8, text, " \t\r\n"), "nan");
}

/// parse_bool 字符串解析布尔：先走真 / 假词表，再认 true / t / false / f。
pub fn parse_bool(text: []const u8) bool {
    const value = std.mem.trim(u8, text, " \t\r\n");
    if (string_is_true(value)) return true;
    if (string_is_false(value)) return false;
    if (std.ascii.eqlIgnoreCase(value, "true") or std.ascii.eqlIgnoreCase(value, "t")) return true;
    if (std.ascii.eqlIgnoreCase(value, "false") or std.ascii.eqlIgnoreCase(value, "f")) return false;
    return false;
}

/// parse_int32 先按 i64 解析再收窄。
pub fn parse_int32(text: []const u8) i32 {
    return @intCast(parse_int64(text));
}

/// parse_int64 解析失败回落 0；认 +/-、0x 十六进制与真 / 假词表。
pub fn parse_int64(text: []const u8) i64 {
    const value = std.mem.trim(u8, text, " \t\r\n");
    if (value.len == 0) return 0;
    if (string_is_true(value)) return 1;
    if (string_is_false(value)) return 0;
    if (string_is_nan(value)) return 0;
    if (std.mem.startsWith(u8, value, "0x") or std.mem.startsWith(u8, value, "0X")) {
        return std.fmt.parseInt(i64, value[2..], 16) catch 0;
    }
    return std.fmt.parseInt(i64, value, 10) catch 0;
}

/// parse_float32 先按 f64 解析再收窄。
pub fn parse_float32(text: []const u8) f32 {
    return @floatCast(parse_float64(text));
}

/// parse_float64 空串与解析失败都回落 NaN；认 NaN / Inf 词。
pub fn parse_float64(text: []const u8) f64 {
    const value = std.mem.trim(u8, text, " \t\r\n");
    if (value.len == 0) return std.math.nan(f64);
    if (string_is_nan(value)) return std.math.nan(f64);
    if (std.ascii.eqlIgnoreCase(value, "inf") or std.ascii.eqlIgnoreCase(value, "+inf")) {
        return std.math.inf(f64);
    }
    if (std.ascii.eqlIgnoreCase(value, "-inf")) return -std.math.inf(f64);
    return std.fmt.parseFloat(f64, value) catch std.math.nan(f64);
}

/// generic_parse 按目标类型解析字符串。
pub fn generic_parse(comptime T: type, text: []const u8) T {
    return switch (@typeInfo(T)) {
        .bool => parse_bool(text),
        .float => @floatCast(parse_float64(text)),
        .int => @intCast(parse_int64(text)),
        else => @compileError("不支持的解析类型"),
    };
}

/// float32_nan 类型无效值。
pub fn float32_nan() f32 {
    return std.math.nan(f32);
}

/// float32_is_nan 按 Go 口径：NaN 与 ±Inf 都算无效值。
pub fn float32_is_nan(value: f32) bool {
    return std.math.isNan(value) or std.math.isInf(value);
}

/// slice_to_bool 浮点切片转 bool：非零为真。
pub fn slice_to_bool(allocator: std.mem.Allocator, values: []const f64) ![]bool {
    const out = try allocator.alloc(bool, values.len);
    for (values, 0..) |value, index| out[index] = value != 0;
    return out;
}

/// slice_to_float32 收窄到 f32。
pub fn slice_to_float32(allocator: std.mem.Allocator, values: []const f64) ![]f32 {
    const out = try allocator.alloc(f32, values.len);
    for (values, 0..) |value, index| out[index] = @floatCast(value);
    return out;
}

/// slice_to_int 向零截断转 i64。
pub fn slice_to_int(allocator: std.mem.Allocator, values: []const f64) ![]i64 {
    const out = try allocator.alloc(i64, values.len);
    for (values, 0..) |value, index| out[index] = std.math.lossyCast(i64, value);
    return out;
}

/// floats_to_int32 向零截断转 i32。
pub fn floats_to_int32(allocator: std.mem.Allocator, values: []const f64) ![]i32 {
    const out = try allocator.alloc(i32, values.len);
    for (values, 0..) |value, index| {
        out[index] = std.math.lossyCast(i32, value);
    }
    return out;
}

/// floats_to_int64 向零截断转 i64。
pub fn floats_to_int64(allocator: std.mem.Allocator, values: []const f64) ![]i64 {
    const out = try allocator.alloc(i64, values.len);
    for (values, 0..) |value, index| {
        out[index] = std.math.lossyCast(i64, value);
    }
    return out;
}

/// ints_to_f64 整型切片转 f64。
pub fn ints_to_f64(allocator: std.mem.Allocator, values: []const i64) ![]f64 {
    const out = try allocator.alloc(f64, values.len);
    for (values, 0..) |value, index| {
        out[index] = @floatFromInt(value);
    }
    return out;
}

/// slice_to_string 浮点切片转字符串：NaN / ±Inf 用固定词。
pub fn slice_to_string(allocator: std.mem.Allocator, values: []const f64) ![][]const u8 {
    const out = try allocator.alloc([]const u8, values.len);
    for (values, 0..) |value, index| {
        if (std.math.isNan(value)) {
            out[index] = try allocator.dupe(u8, "NaN");
        } else if (std.math.isInf(value)) {
            out[index] = try allocator.dupe(u8, if (value > 0) "+Inf" else "-Inf");
        } else {
            out[index] = try std.fmt.allocPrint(allocator, "{d}", .{value});
        }
    }
    return out;
}

/// any_to_bool any 值转 bool。
pub fn any_to_bool(value: @import("value.zig").Value) bool {
    return switch (value) {
        .none => false,
        .boolean => |flag| flag,
        .integer => |number| number != 0,
        .float => |number| number != 0,
        .text => |text| string_is_true(text),
        .floats, .integers, .booleans, .texts => false,
    };
}

/// any_to_int32 any 值转 i32。
pub fn any_to_int32(value: @import("value.zig").Value) i32 {
    return switch (value) {
        .none => 0,
        .boolean => |flag| if (flag) 1 else 0,
        .integer => |number| std.math.lossyCast(i32, number),
        .float => |number| std.math.lossyCast(i32, number),
        .text => |text| parse_int32(text),
        .floats, .integers, .booleans, .texts => 0,
    };
}

/// any_to_int64 any 值转 i64。
pub fn any_to_int64(value: @import("value.zig").Value) i64 {
    return switch (value) {
        .none => 0,
        .boolean => |flag| if (flag) 1 else 0,
        .integer => |number| number,
        .float => |number| std.math.lossyCast(i64, number),
        .text => |text| parse_int64(text),
        .floats, .integers, .booleans, .texts => 0,
    };
}

/// any_to_float32 any 值转 f32。
pub fn any_to_float32(value: @import("value.zig").Value) f32 {
    return switch (value) {
        .none => std.math.nan(f32),
        .boolean => |flag| if (flag) 1 else 0,
        .integer => |number| @floatFromInt(number),
        .float => |number| @floatCast(number),
        .text => |text| parse_float32(text),
        .floats, .integers, .booleans, .texts => std.math.nan(f32),
    };
}

/// any_to_float64 any 值转 f64。
pub fn any_to_float64(value: @import("value.zig").Value) f64 {
    return switch (value) {
        .none => std.math.nan(f64),
        .boolean => |flag| if (flag) 1 else 0,
        .integer => |number| @floatFromInt(number),
        .float => |number| number,
        .text => |text| parse_float64(text),
        .floats, .integers, .booleans, .texts => std.math.nan(f64),
    };
}

/// any_to_string any 值转字符串。
pub fn any_to_string(allocator: std.mem.Allocator, v: @import("value.zig").Value) ![]const u8 {
    return switch (v) {
        .none => allocator.dupe(u8, ""),
        .boolean => |flag| allocator.dupe(u8, if (flag) "true" else "false"),
        .integer => |number| std.fmt.allocPrint(allocator, "{d}", .{number}),
        .float => |number| blk: {
            if (std.math.isNan(number)) break :blk allocator.dupe(u8, "NaN");
            if (std.math.isInf(number)) break :blk allocator.dupe(u8, if (number > 0) "+Inf" else "-Inf");
            break :blk std.fmt.allocPrint(allocator, "{d}", .{number});
        },
        .text => |text| allocator.dupe(u8, text),
        .floats, .integers, .booleans, .texts => allocator.dupe(u8, ""),
    };
}
