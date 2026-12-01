#pragma once
#ifndef NUM_CONVERT_H
#define NUM_CONVERT_H 1

// spec: type_strings.go

#include <array>
#include <charconv>
#include <cmath>
#include <cstddef>
#include <cstdint>
#include <limits>
#include <string>
#include <string_view>
#include <type_traits>
#include <vector>

#include "builtin.h"
#include "type.h"

//
// 字符串判据与数值转字符串：
//
//   - `is_empty`：去掉首尾空白后为空即算空（Go 的 strings.TrimSpace）；
//   - `string_is_nan`：去空白、转小写后等于 "nan"；
//   - `to_string`：整型走十进制，浮点走 Go 的 `FormatFloat(v, 'G', -1, bits)` 口径
//     （最短往返表示；十进制指数 < -4 或 >= 6 时用大写 E 的科学计数法，否则定点），
//     bool 走 "true" / "false"，字符串原样返回；
//   - `slice_to_string`：逐元素转字符串。
//
// 与 Go 的差异：
//
//   - Go 的 `AnyToString` / `PrintString` 先过 `ExtractValueFromPointer`（reflect 解指针），
//     C++ 侧没有这一层，`to_string` 直接吃值；
//   - `strings.TrimSpace` 认 Unicode 空白，这里只认 ASCII 空白（空格 / \t / \n / \r / \v / \f）；
//   - Go 的 `SliceToString` 靠 any 分派 14 种切片类型，C++ 侧是模板，类型在编译期确定；
//     字符串序列走 `std::vector<std::string>` 的重载。



namespace num {

    // 字符串形式的 NaN
    inline constexpr std::string_view string_nan = "NaN";
    // 空指针转字符串的结果
    inline constexpr std::string_view nil2string = "NaN";
    // bool 转字符串
    inline constexpr std::string_view true2string = "true";
    inline constexpr std::string_view false2string = "false";

    // 有可能出现的 NaN 字符串的全部选项
    inline constexpr std::array<std::string_view, 4> possible_na_of_string = {"NA", "NaN", "nan", "<nil>"};

    namespace detail {

        inline bool is_space(char c) {
            return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f';
        }

        inline std::string_view trim_space(std::string_view s) {
            while (!s.empty() && is_space(s.front())) {
                s.remove_prefix(1);
            }
            while (!s.empty() && is_space(s.back())) {
                s.remove_suffix(1);
            }
            return s;
        }

        // Go 的 strconv.FormatFloat(v, 'G', -1, bits)：
        // 有效数字取最短往返表示，十进制指数（首位的指数）< -4 或 >= 6 时走大写 E 的科学计数法。
        // eprec 固定为 6 是 Go 在 prec = -1（最短表示）时的取值。
        template<typename Float>
        inline std::string format_general(Float v) {
            if (std::isnan(v)) {
                return std::string(string_nan);
            }
            if (std::isinf(v)) {
                return v < 0 ? "-Inf" : "+Inf";
            }
            // 零要先判：正负零的指数写法由 to_chars 决定，Go 给的是 "0" / "-0"
            if (v == 0) {
                return std::signbit(v) ? "-0" : "0";
            }

            char buf[64];
            const auto res = std::to_chars(buf, buf + sizeof(buf), v, std::chars_format::scientific);
            const std::string sci(buf, static_cast<std::size_t>(res.ptr - buf));

            bool negative = false;
            std::size_t pos = 0;
            if (!sci.empty() && sci[0] == '-') {
                negative = true;
                pos = 1;
            }
            const std::size_t e_pos = sci.find('e');
            std::string digits;
            for (std::size_t i = pos; i < e_pos; ++i) {
                if (sci[i] != '.') {
                    digits.push_back(sci[i]);
                }
            }
            const int exp = std::stoi(sci.substr(e_pos + 1));  // 首位数字的十进制指数
            const int nd = static_cast<int>(digits.size());

            std::string out;
            if (negative) {
                out.push_back('-');
            }
            if (exp < -4 || exp >= 6) {
                out.push_back(digits[0]);
                if (nd > 1) {
                    out.push_back('.');
                    out.append(digits, 1, std::string::npos);
                }
                out.push_back('E');
                out.push_back(exp < 0 ? '-' : '+');
                const int abs_exp = exp < 0 ? -exp : exp;
                if (abs_exp < 10) {
                    out.push_back('0');
                }
                out += std::to_string(abs_exp);
                return out;
            }

            const int dp = exp + 1;  // 小数点位置（相对 digits）
            if (dp <= 0) {
                out += "0.";
                out.append(static_cast<std::size_t>(-dp), '0');
                out += digits;
            } else if (dp >= nd) {
                out += digits;
                out.append(static_cast<std::size_t>(dp - nd), '0');
            } else {
                out.append(digits, 0, static_cast<std::size_t>(dp));
                out.push_back('.');
                out.append(digits, static_cast<std::size_t>(dp), std::string::npos);
            }
            return out;
        }

        // 字符串 → 整型的内核，口径对齐 Go 的 strconv.ParseInt(s, base, bits)：
        // 整串必须消费完、base 16 时不认 "0x" 前缀（Go 只在 base = 0 时认前缀）、认 +/- 符号、
        // 越界一律算失败（Go 返回 ErrRange，调用方按解析失败处理）。
        template<typename Int>
        inline bool parse_int_strict(std::string_view s, int base, Int &out) {
            bool negative = false;
            if (!s.empty() && (s.front() == '+' || s.front() == '-')) {
                negative = s.front() == '-';
                s.remove_prefix(1);
            }
            if (s.empty()) {
                return false;
            }
            if (base == 16 && s.size() >= 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X')) {
                return false;
            }
            i64 v = 0;
            const char *first = s.data();
            const char *last = s.data() + s.size();
            const auto res = std::from_chars(first, last, v, base);
            if (res.ec != std::errc{} || res.ptr != last) {
                return false;
            }
            if (negative) {
                v = -v;
            }
            if (v < static_cast<i64>(std::numeric_limits<Int>::min())
                || v > static_cast<i64>(std::numeric_limits<Int>::max())) {
                return false;
            }
            out = static_cast<Int>(v);
            return true;
        }

        // 字符串 → 浮点的内核，口径对齐 Go 的 strconv.ParseFloat：
        //   - 先剥符号，再按词识别 "nan" / "inf" / "infinity"（大小写不敏感，from_chars 不认这些词）；
        //   - 十六进制浮点（"0x1p-2"）剥掉 0x 前缀后按 hex 格式解析，与 Go 一致；
        //   - 其余按十进制解析，整串必须消费完；越界（ErrRange）算失败，调用方按解析失败处理。
        template<typename Float>
        inline bool parse_float_strict(std::string_view s, Float &out) {
            bool negative = false;
            if (!s.empty() && (s.front() == '+' || s.front() == '-')) {
                negative = s.front() == '-';
                s.remove_prefix(1);
            }
            const auto lower = [](std::string_view t) {
                std::string r;
                r.reserve(t.size());
                for (char c : t) {
                    r.push_back((c >= 'A' && c <= 'Z') ? static_cast<char>(c - 'A' + 'a') : c);
                }
                return r;
            };
            const std::string word = lower(s);
            if (word == "nan") {
                out = std::numeric_limits<Float>::quiet_NaN();
                return true;
            }
            if (word == "inf" || word == "infinity") {
                out = negative ? -std::numeric_limits<Float>::infinity()
                               : std::numeric_limits<Float>::infinity();
                return true;
            }
            // 十六进制浮点：Go 的 ParseFloat 认 "0x1p-2"，from_chars 不认前缀，先剥掉再按 hex 解析
            std::chars_format fmt = std::chars_format::general;
            if (s.size() >= 3 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X')) {
                s.remove_prefix(2);
                fmt = std::chars_format::hex;
            }
            Float v{};
            const char *first = s.data();
            const char *last = s.data() + s.size();
            const auto res = std::from_chars(first, last, v, fmt);
            if (res.ec != std::errc{} || res.ptr != last) {
                return false;
            }
            out = negative ? -v : v;
            return true;
        }

    }  // namespace detail

    // 去掉首尾空白后是否为空
    inline bool is_empty(std::string_view s) {
        return detail::trim_space(s).empty();
    }

    // 去空白、转小写后是否等于 "nan"
    inline bool string_is_nan(std::string_view s) {
        s = detail::trim_space(s);
        if (s.size() != 3) {
            return false;
        }
        const auto lower = [](char c) {
            return (c >= 'A' && c <= 'Z') ? static_cast<char>(c - 'A' + 'a') : c;
        };
        return lower(s[0]) == 'n' && lower(s[1]) == 'a' && lower(s[2]) == 'n';
    }

    inline std::string to_string(std::string_view v) {
        return std::string(v);
    }

    // 必须显式给 const char*：否则字符串字面量会走"指针 → bool"的标准转换，落进 bool 重载
    inline std::string to_string(const char *v) {
        return std::string(v);
    }

    inline std::string to_string(bool v) {
        return std::string(v ? true2string : false2string);
    }

    inline std::string to_string(f32 v) {
        return detail::format_general(v);
    }

    inline std::string to_string(f64 v) {
        return detail::format_general(v);
    }

    // 整型（含 i8 / u8 这类窄类型）走十进制
    template<typename T, std::enable_if_t<std::is_integral_v<T> && !std::is_same_v<T, bool>, int> = 0>
    inline std::string to_string(T v) {
        return std::to_string(static_cast<i64>(v));
    }

    template<typename T>
    inline std::vector<std::string> slice_to_string(const Vector<T> &v) {
        std::vector<std::string> d;
        d.reserve(v.size());
        for (std::size_t i = 0; i < v.size(); ++i) {
            d.push_back(to_string(v[i]));
        }
        return d;
    }

    // Go 的 SliceToString 对 []string 原样返回
    inline std::vector<std::string> slice_to_string(const std::vector<std::string> &v) {
        return v;
    }

}  // namespace num

//
// bool 的判据与转换：
//
//   - `string_is_true` / `string_is_false`：字符串的 true / false 词表（大小写混写与中文词），
//     两边都不命中时**两个函数都返回 false**，不要把它当互斥判断；
//   - `bool_to_int` / `bool_to_int32` / `bool_to_int64` / `bool_to_float32` / `bool_to_float64`：
//     true 对应 1，false 对应 0；
//   - `bool_to_string`："true" / "false"（常量与 type_strings.h 同源）；
//   - `parse_bool`：Go 的 strconv.ParseBool（认 "1"/"t"/"T"/"true" 等与 "0"/"f"/"F"/"false" 等，
//     **不去空白**）；解析失败按 builtin.h 的 `ignore_parse_exceptions` 处理 —— true 时返回 false，
//     false 时抛 DomainError（Go 侧是故意 panic）；
//   - `to_bool`：Go 的 AnyToBool 的可移植部分（bool / 整型 / 浮点 / 字符串），字符串先看空、
//     再看 true / false 词表，最后落到 parse_bool；
//   - `slice_to_bool`：逐元素转 bool。
//
// 与 Go 的差异：
//
//   - Go 的 AnyToBool 还认指针（`*bool` / `*int64` / `*string` …）与 default 分支的
//     `fmt.Sprintf("%v")`，C++ 侧没有指针解引用与运行期格式化这一层，只保留值重载；
//   - Go 的 `SliceToBool` 对 []float64 走 x64.ToBool 加速、对 []bool 原样返回；C++ 侧统一走
//     模板循环（结果相同，加速内核属另一条交付线）；
//   - `bool_to_int32` / `bool_to_int64` 在 Go 里返回 type_int32.go / type_int64.go 的
//     True2Int32 / True2Int64 常量，那两个文件尚未移植，这里直接给同值 1 / 0。



namespace num {

    inline constexpr bool nil2bool = false;    // 空指针转 bool
    inline constexpr bool bool_nan = false;    // bool 无效值
    inline constexpr bool true2bool = true;
    inline constexpr bool false2bool = false;
    inline constexpr f32 true2float32 = 1.0f;
    inline constexpr f32 false2float32 = 0.0f;

    inline constexpr bool string_bad2bool = false;  // 字符串解析 bool 异常
    inline constexpr bool string_true2bool = true;
    inline constexpr bool string_false2bool = false;

    inline bool string_is_true(std::string_view s) {
        if (s == "true" || s == "TRUE" || s == "True") {
            return true;
        }
        if (s == "y" || s == "Y" || s == "yes" || s == "Yes" || s == "YES"
            || s == "on" || s == "On" || s == "ON") {
            return true;
        }
        if (s == "1") {
            return true;
        }
        if (s == "真" || s == "对" || s == "好") {
            return true;
        }
        return false;
    }

    inline bool string_is_false(std::string_view s) {
        if (s == "false" || s == "FALSE" || s == "False") {
            return true;
        }
        if (s == "n" || s == "N" || s == "no" || s == "No" || s == "NO"
            || s == "off" || s == "Off" || s == "OFF") {
            return true;
        }
        if (s == "0") {
            return true;
        }
        if (s == "假" || s == "错" || s == "坏") {
            return true;
        }
        return false;
    }

    inline i8 bool_to_int(bool b) {
        return static_cast<i8>(b ? 1 : 0);
    }

    inline i32 bool_to_int32(bool b) {
        return b ? 1 : 0;
    }

    inline i64 bool_to_int64(bool b) {
        return b ? 1 : 0;
    }

    inline f32 bool_to_float32(bool b) {
        return b ? true2float32 : false2float32;
    }

    inline f64 bool_to_float64(bool b) {
        return b ? 1.0 : 0.0;
    }

    inline std::string bool_to_string(bool b) {
        return std::string(b ? true2string : false2string);
    }

    // Go 的 strconv.ParseBool：不去空白，只认固定词表
    inline bool parse_bool(std::string_view s) {
        if (s == "1" || s == "t" || s == "T" || s == "TRUE" || s == "true" || s == "True") {
            return true;
        }
        if (s == "0" || s == "f" || s == "F" || s == "FALSE" || s == "false" || s == "False") {
            return false;
        }
        if (ignore_parse_exceptions) {
            return nil2bool;
        }
        throw DomainError(std::string("strconv.ParseBool: parsing \"") + std::string(s)
                          + "\": invalid syntax");
    }

    inline bool to_bool(bool v) {
        return v ? true2bool : false2bool;
    }

    template<typename T, std::enable_if_t<std::is_integral_v<T> && !std::is_same_v<T, bool>, int> = 0>
    inline bool to_bool(T v) {
        return v != 0;
    }

    template<typename T, std::enable_if_t<std::is_floating_point_v<T>, int> = 0>
    inline bool to_bool(T v) {
        return v != 0;
    }

    inline bool to_bool(std::string_view v) {
        if (is_empty(v)) {
            return nil2bool;
        }
        if (string_is_true(v)) {
            return string_true2bool;
        }
        if (string_is_false(v)) {
            return string_false2bool;
        }
        return parse_bool(v);
    }

    // 必须显式给 const char*：否则字符串字面量会走"指针 → bool"的标准转换，落进 bool 重载
    inline bool to_bool(const char *v) {
        return to_bool(std::string_view(v));
    }

    template<typename T>
    inline Vector<bool> slice_to_bool(const Vector<T> &v) {
        Vector<bool> d = Vector<bool>::from_shape({v.size()});
        for (std::size_t i = 0; i < v.size(); ++i) {
            d[i] = to_bool(v[i]);
        }
        return d;
    }

    // Go 的 SliceToBool 对 []bool 原样返回
    inline Vector<bool> slice_to_bool(const Vector<bool> &v) {
        return v;
    }

    // Go 的 SliceToBool 对 []string 逐个走 AnyToBool
    inline Vector<bool> slice_to_bool(const std::vector<std::string> &values) {
        Vector<bool> d = Vector<bool>::from_shape({values.size()});
        for (std::size_t i = 0; i < values.size(); ++i) {
            d[i] = to_bool(std::string_view(values[i]));
        }
        return d;
    }

}  // namespace num

//
// Vector 级的类型转换：from_* 从 bool / 整型 / 浮点转目标类型；to_* 从数值转 bool / 整型 / 浮点。
// 整型转换按向零截断（C++ 的 static_cast 语义），与 Go 一致。



namespace num {

    template<typename T>
    inline Vector<T> from_bool(const Vector<bool> &x) {
        Vector<T> d = Vector<T>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = x[i] ? T{1} : T{0};
        }
        return d;
    }

    template<typename T>
    inline Vector<T> from_int32(const Vector<i32> &x) {
        Vector<T> d = Vector<T>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = static_cast<T>(x[i]);
        }
        return d;
    }

    template<typename T>
    inline Vector<T> from_int64(const Vector<i64> &x) {
        Vector<T> d = Vector<T>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = static_cast<T>(x[i]);
        }
        return d;
    }

    template<typename T>
    inline Vector<T> from_float32(const Vector<f32> &x) {
        Vector<T> d = Vector<T>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = static_cast<T>(x[i]);
        }
        return d;
    }

    template<typename T>
    inline Vector<T> from_float64(const Vector<f64> &x) {
        Vector<T> d = Vector<T>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = static_cast<T>(x[i]);
        }
        return d;
    }

    template<typename T>
    inline Vector<bool> to_bool(const Vector<T> &x) {
        Vector<bool> d = Vector<bool>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = x[i] != T{0};
        }
        return d;
    }

    template<typename T>
    inline Vector<i32> to_int32(const Vector<T> &x) {
        Vector<i32> d = Vector<i32>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = static_cast<i32>(x[i]);
        }
        return d;
    }

    template<typename T>
    inline Vector<i64> to_int64(const Vector<T> &x) {
        Vector<i64> d = Vector<i64>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = static_cast<i64>(x[i]);
        }
        return d;
    }

    template<typename T>
    inline Vector<f32> to_float32(const Vector<T> &x) {
        Vector<f32> d = Vector<f32>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = static_cast<f32>(x[i]);
        }
        return d;
    }

    template<typename T>
    inline Vector<f64> to_float64(const Vector<T> &x) {
        Vector<f64> d = Vector<f64>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = static_cast<f64>(x[i]);
        }
        return d;
    }

    inline Vector<i32> dtype2int(const Vector<f64> &x) { return to_int32(x); }

}  // namespace num

//
// float64 的无效值、解析与序列转换：
//
//   - `float64_nan()`：IEEE 754 的 NaN；`float64_is_nan(f)`：NaN 或 ±Inf 都算（与 type.h 的
//     `is_nan` 同一口径，这里保留 Go 的独立入口）；
//   - `parse_float64`：空串 → NaN；true 词 → 1、false 词 → 0；NaN / Inf 词按 strconv 的口径识别；
//     其余按十进制解析，失败按 `ignore_parse_exceptions` 返回 NaN 或抛 DomainError；
//   - `slice_to_float64`：数值 / bool / 字符串序列转 float64（Go 的 SliceToFloat64）。
//
// 与 Go 的差异：
//
//   - Go 的签名带 `v any`（只用于 panic 日志），C++ 侧去掉；
//   - 十六进制浮点（"0x1p-2"）Go 的 ParseFloat 认，这里不认（见 type_strings.h 的已知差异）；
//   - Go 的 `SliceToFloat64` 靠 any 分派，C++ 侧是重载；[]float64 在 Go 里原样返回同一底层数组，
//     C++ 侧返回副本。



namespace num {

    inline constexpr f64 max_float64 = std::numeric_limits<f64>::max();
    inline constexpr f64 min_float64 = std::numeric_limits<f64>::denorm_min();
    inline constexpr f64 true2float64 = 1.0;
    inline constexpr f64 false2float64 = 0.0;
    inline constexpr f64 string_nil2float = 0.0;    // deprecated：字符串空指针转 float64
    inline constexpr f64 string_bad2float = 0.0;    // deprecated：字符串解析 float64 异常
    inline constexpr f64 string_true2float64 = 1.0;
    inline constexpr f64 string_false2float64 = 0.0;

    // 空串 / 解析失败时的返回值（Go 的 __nilToFloat64）
    inline f64 nil_to_float64() {
        return std::numeric_limits<f64>::quiet_NaN();
    }

    inline f64 float64_nan() {
        return std::numeric_limits<f64>::quiet_NaN();
    }

    // NaN 与 ±Inf 都算无效值
    inline bool float64_is_nan(f64 f) {
        return std::isnan(f) || std::isinf(f);
    }

    inline f64 parse_float64(std::string_view s) {
        if (is_empty(s)) {
            return nil_to_float64();
        }
        if (string_is_true(s)) {
            return string_true2float64;
        }
        if (string_is_false(s)) {
            return string_false2float64;
        }
        f64 v = 0;
        if (detail::parse_float_strict(s, v)) {
            return v;
        }
        if (ignore_parse_exceptions) {
            return nil_to_float64();
        }
        throw DomainError(std::string("strconv.ParseFloat: parsing \"") + std::string(s)
                          + "\": invalid syntax");
    }

    template<typename T, std::enable_if_t<std::is_arithmetic_v<T> && !std::is_same_v<T, bool>, int> = 0>
    inline Vector<f64> slice_to_float64(const Vector<T> &v) {
        Vector<f64> d = Vector<f64>::from_shape({v.size()});
        for (std::size_t i = 0; i < v.size(); ++i) {
            d[i] = static_cast<f64>(v[i]);
        }
        return d;
    }

    // Go 的 SliceToFloat64 对 []bool 走 x64.FromBool：true → 1、false → 0
    inline Vector<f64> slice_to_float64(const Vector<bool> &v) {
        Vector<f64> d = Vector<f64>::from_shape({v.size()});
        for (std::size_t i = 0; i < v.size(); ++i) {
            d[i] = v[i] ? 1.0 : 0.0;
        }
        return d;
    }

    // Go 的 SliceToFloat64 对 []string 逐个走 AnyToFloat64（即 ParseFloat64）
    inline Vector<f64> slice_to_float64(const std::vector<std::string> &values) {
        Vector<f64> d = Vector<f64>::from_shape({values.size()});
        for (std::size_t i = 0; i < values.size(); ++i) {
            d[i] = parse_float64(values[i]);
        }
        return d;
    }

}  // namespace num

//
// int64 的取值口径与解析：
//
//   - 常量 `max_int64` / `min_int64` / `nil2int64` / `int64_nan` / `true2int64` / `false2int64` /
//     `string_bad2int64` / `string_true2int64` / `string_false2int64`；
//   - `parse_int64`：先判空 / true 词 / false 词 / NaN 词，再按 10 进制解析，失败接着按 16 进制解析；
//     两次都失败时按 builtin.h 的 `ignore_parse_exceptions` 返回 0 或抛 DomainError；
//   - `slice_float_to_int64`：浮点序列转 int64，截断取整（Go 的 x64.ToInt64）。
//
// 与 Go 的差异：
//
//   - Go 的签名是 `ParseInt64(s string, v any)`，第二个参数只用来打 panic 日志，C++ 侧去掉；
//   - Go 的 `int64ToString` 是私有辅助，没被任何导出符号使用，不移植；
//   - 浮点转整型的边界：NaN / ±Inf / 越界一律给 MinInt64（实测 Go 在 amd64 上就是这个结果），
//     C++ 侧显式判断后返回，不触发 float → int 的未定义行为。



namespace num {

    inline constexpr i64 max_int64 = std::numeric_limits<i64>::max();
    inline constexpr i64 min_int64 = std::numeric_limits<i64>::min();
    inline constexpr i64 nil2int64 = 0;          // 空指针转 int64
    inline constexpr i64 int64_nan = 0;          // int64 无效值
    inline constexpr i64 true2int64 = 1;
    inline constexpr i64 false2int64 = 0;
    inline constexpr i64 string_bad2int64 = 0;   // 字符串解析 int64 异常
    inline constexpr i64 string_true2int64 = 1;
    inline constexpr i64 string_false2int64 = 0;

    inline i64 parse_int64(std::string_view s) {
        if (is_empty(s)) {
            return nil2int64;
        }
        if (string_is_true(s)) {
            return string_true2int64;
        }
        if (string_is_false(s)) {
            return string_false2int64;
        }
        if (string_is_nan(s)) {
            return string_false2int64;
        }
        i64 v = 0;
        if (detail::parse_int_strict(s, 10, v)) {
            return v;
        }
        // 10 进制失败后按 16 进制再试一次
        if (detail::parse_int_strict(s, 16, v)) {
            return v;
        }
        if (ignore_parse_exceptions) {
            return string_bad2int64;
        }
        throw DomainError(std::string("strconv.ParseInt: parsing \"") + std::string(s)
                          + "\": invalid syntax");
    }

    // 浮点转 int64：截断取零方向；NaN / ±Inf / 越界给 MinInt64（与 Go 在 amd64 上一致）
    inline i64 float_to_int64(f64 v) {
        constexpr f64 k_min = -9223372036854775808.0;   // -2^63
        constexpr f64 k_max = 9223372036854775808.0;    // 2^63（开区间）
        if (!(v >= k_min && v < k_max)) {
            return std::numeric_limits<i64>::min();
        }
        return static_cast<i64>(v);
    }

    template<typename T, std::enable_if_t<std::is_floating_point_v<T>, int> = 0>
    inline Vector<i64> slice_float_to_int64(const Vector<T> &x) {
        Vector<i64> d = Vector<i64>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = float_to_int64(static_cast<f64>(x[i]));
        }
        return d;
    }

    // Go 的 SliceToInts 对 []string 逐个走 AnyToGeneric[int]（即 ParseInt64）
    inline Vector<i64> slice_to_ints(const std::vector<std::string> &values) {
        Vector<i64> d = Vector<i64>::from_shape({values.size()});
        for (std::size_t i = 0; i < values.size(); ++i) {
            d[i] = parse_int64(values[i]);
        }
        return d;
    }

}  // namespace num

//
// 与 type_float64.h 同一套口径，宽度换成 32 位：
//
//   - 常量 `max_float32` / `min_float32` / `string_true2float32` / `string_false2float32`；
//   - `float32_nan()` / `float32_is_nan(f)`（NaN 与 ±Inf 都算）；
//   - `parse_float32`：空串 → NaN；true 词 → 1、false 词 → 0；解析按 32 位精度，**越界算解析失败**
//     （Go 的 ParseFloat(s, 32) 在越界时返回 ErrRange，代码随即落到 NaN 分支）；
//   - `slice_to_float32`：数值 / bool / 字符串序列转 float32（Go 的 SliceToFloat32）。
//
// 与 Go 的差异：签名去掉 `v any`（只用于 panic 日志）；Go 的 []float32 分支原样返回同一底层数组，
// C++ 侧返回副本。



namespace num {

    inline constexpr f32 max_float32 = std::numeric_limits<f32>::max();
    inline constexpr f32 min_float32 = std::numeric_limits<f32>::denorm_min();
    inline constexpr f32 string_true2float32 = 1.0f;
    inline constexpr f32 string_false2float32 = 0.0f;

    // 空串 / 解析失败时的返回值（Go 的 __nilToFloat32）
    inline f32 nil_to_float32() {
        return std::numeric_limits<f32>::quiet_NaN();
    }

    inline f32 float32_nan() {
        return std::numeric_limits<f32>::quiet_NaN();
    }

    inline bool float32_is_nan(f32 f) {
        return std::isnan(f) || std::isinf(f);
    }

    inline f32 parse_float32(std::string_view s) {
        if (is_empty(s)) {
            return nil_to_float32();
        }
        if (string_is_true(s)) {
            return string_true2float32;
        }
        if (string_is_false(s)) {
            return string_false2float32;
        }
        f32 v = 0;
        if (detail::parse_float_strict(s, v)) {
            return v;
        }
        if (ignore_parse_exceptions) {
            return nil_to_float32();
        }
        throw DomainError(std::string("strconv.ParseFloat: parsing \"") + std::string(s)
                          + "\": invalid syntax");
    }

    template<typename T, std::enable_if_t<std::is_arithmetic_v<T> && !std::is_same_v<T, bool>, int> = 0>
    inline Vector<f32> slice_to_float32(const Vector<T> &v) {
        Vector<f32> d = Vector<f32>::from_shape({v.size()});
        for (std::size_t i = 0; i < v.size(); ++i) {
            d[i] = static_cast<f32>(v[i]);
        }
        return d;
    }

    // Go 的 SliceToFloat32 对 []bool 走 x32.FromBool：true → 1、false → 0
    inline Vector<f32> slice_to_float32(const Vector<bool> &v) {
        Vector<f32> d = Vector<f32>::from_shape({v.size()});
        for (std::size_t i = 0; i < v.size(); ++i) {
            d[i] = v[i] ? 1.0f : 0.0f;
        }
        return d;
    }

    // Go 的 SliceToFloat32 对 []string 逐个走 float32(AnyToFloat64(iv))
    inline Vector<f32> slice_to_float32(const std::vector<std::string> &values) {
        Vector<f32> d = Vector<f32>::from_shape({values.size()});
        for (std::size_t i = 0; i < values.size(); ++i) {
            d[i] = static_cast<f32>(parse_float64(values[i]));
        }
        return d;
    }

}  // namespace num

//
// 与 type_int64.h 同一套口径，宽度换成 32 位：
//
//   - 常量 `max_int32` / `min_int32` / `nil2int32` / `int32_nan` / `true2int32` / `false2int32` /
//     `string_bad2int32` / `string_true2int32` / `string_false2int32`；
//   - `parse_int32`：先判空 / 词表，再按 10 进制、失败转 16 进制；都失败按 `ignore_parse_exceptions`
//     返回 0 或抛 DomainError；
//   - `slice_float_to_int32`：浮点序列转 int32，截断取整（Go 的 x64.ToInt32 / x32.ToInt32）。
//
// 与 Go 的差异：
//
//   - Go 的签名带 `v any`（只用于 panic 日志），C++ 侧去掉；私有辅助 `int32ToString` 未移植；
//   - 浮点转整型的边界：NaN / ±Inf / 越界一律给 MinInt32（实测 Go 在 amd64 上就是这个结果）。



namespace num {

    inline constexpr i32 max_int32 = std::numeric_limits<i32>::max();
    inline constexpr i32 min_int32 = std::numeric_limits<i32>::min();
    inline constexpr i32 nil2int32 = 0;
    inline constexpr i32 int32_nan = 0;
    inline constexpr i32 true2int32 = 1;
    inline constexpr i32 false2int32 = 0;
    inline constexpr i32 string_bad2int32 = 0;
    inline constexpr i32 string_true2int32 = 1;
    inline constexpr i32 string_false2int32 = 0;

    inline i32 parse_int32(std::string_view s) {
        if (is_empty(s)) {
            return nil2int32;
        }
        if (string_is_true(s)) {
            return string_true2int32;
        }
        if (string_is_false(s)) {
            return string_false2int32;
        }
        if (string_is_nan(s)) {
            return string_false2int32;
        }
        i32 v = 0;
        if (detail::parse_int_strict(s, 10, v)) {
            return v;
        }
        if (detail::parse_int_strict(s, 16, v)) {
            return v;
        }
        if (ignore_parse_exceptions) {
            return string_bad2int32;
        }
        throw DomainError(std::string("strconv.ParseInt: parsing \"") + std::string(s)
                          + "\": invalid syntax");
    }

    // 浮点转 int32：截断取零方向；NaN / ±Inf / 越界给 MinInt32（与 Go 在 amd64 上一致）
    inline i32 float_to_int32(f64 v) {
        constexpr f64 k_min = -2147483649.0;  // 截断后落在 -2^31 上的最小值
        constexpr f64 k_max = 2147483648.0;   // 2^31（开区间）
        if (!(v > k_min && v < k_max)) {
            return std::numeric_limits<i32>::min();
        }
        return static_cast<i32>(v);
    }

    template<typename T, std::enable_if_t<std::is_floating_point_v<T>, int> = 0>
    inline Vector<i32> slice_float_to_int32(const Vector<T> &x) {
        Vector<i32> d = Vector<i32>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = float_to_int32(static_cast<f64>(x[i]));
        }
        return d;
    }

}  // namespace num

//
// 整型序列的转换：
//
//   - `slice_to_ints`：数值序列逐个转 int64（Go 的 `sliceNumberConvert[F, int]`，Go 的 `int` 在
//     amd64 上是 64 位，故 C++ 侧落 i64）；bool 序列转 1 / 0。
//
// 字符串序列的那条分支（Go 里逐个走 AnyToGeneric[int]，落到 ParseInt64）放在 type_int64.h ——
// 它需要 `parse_int64`，放这里会形成头文件循环。



namespace num {

    template<typename T, std::enable_if_t<std::is_arithmetic_v<T> && !std::is_same_v<T, bool>, int> = 0>
    inline Vector<i64> slice_to_ints(const Vector<T> &v) {
        Vector<i64> d = Vector<i64>::from_shape({v.size()});
        for (std::size_t i = 0; i < v.size(); ++i) {
            d[i] = static_cast<i64>(v[i]);
        }
        return d;
    }

    // Go 的 SliceToInts 对 []bool 逐个走 AnyToGeneric[int]：true → 1、false → 0
    inline Vector<i64> slice_to_ints(const Vector<bool> &v) {
        Vector<i64> d = Vector<i64>::from_shape({v.size()});
        for (std::size_t i = 0; i < v.size(); ++i) {
            d[i] = v[i] ? 1 : 0;
        }
        return d;
    }

}  // namespace num

//
// `generic_parse<T>(text)`：按目标类型 T 解析一个字符串，对应 Go 的 `GenericParse[T]`。
// 口径照抄 Go 的 `AnyToGeneric` → `__anyToNumber`：
//
//   - T = string：原样返回；
//   - T = bool：走 `to_bool`（空串 → false，true / false 词表，其余落到 parse_bool）；
//   - T 是浮点：**先按 float64 解析**，再收窄到 T（`"1e50"` 转 float32 得 +Inf，与 Go 一致）；
//   - T 是整型：同样先按 float64 解析（**不是** `parse_int64`，所以 `"1e5"` 得 100000、
//     `"1F"` / `"abc"` 得 0）；解析结果为 NaN / ±Inf 时给 0，否则先取整到 i64 再按目标宽度
//     按位截断（`int8("300")` 得 44、`uint8("-1")` 得 255、`int64("1e20")` 得 MinInt64，
//     都与 Go 在 amd64 上的实测一致）。
//
// 与 Go 的差异：
//
//   - Go 的 `AnyToGeneric[T]` 与 `GenericParse[T]` 共用 any 分派，C++ 侧只有字符串入口
//     `generic_parse<T>`；数值 → 目标类型请直接用 `slice_to_*` / `to_bool` / `to_string`；
//   - `type_generic.go` 本身只有 `CheckoutRawType`（reflect 取切片元素类型），C++ 侧类型在
//     编译期已知，不移植；
//   - `AnyToSlice`（vectors.go，按 any 分派 17 种切片）同样不移植，需要时直接调 `repeat` / `align`。



namespace num {

    template<typename T>
    inline T generic_parse(std::string_view text) {
        if constexpr (std::is_same_v<T, std::string>) {
            return std::string(text);
        } else if constexpr (std::is_same_v<T, bool>) {
            return to_bool(text);
        } else if constexpr (std::is_floating_point_v<T>) {
            return static_cast<T>(parse_float64(text));
        } else if constexpr (std::is_integral_v<T>) {
            const f64 vt = parse_float64(text);
            if (is_nan(vt)) {
                // Go 的 Float64IsNaN 把 ±Inf 也算无效值：目标不是浮点时一律给 0
                return T{};
            }
            // 先取整到 i64（越界时 Go 在 amd64 上得到 MinInt64），再按目标宽度按位截断
            i64 wide = std::numeric_limits<i64>::min();
            constexpr f64 k_min = -9223372036854775808.0;  // -2^63
            constexpr f64 k_max = 9223372036854775808.0;   // 2^63（开区间）
            if (vt >= k_min && vt < k_max) {
                wide = static_cast<i64>(vt);
            }
            return static_cast<T>(static_cast<std::make_unsigned_t<T>>(static_cast<u64>(wide)));
        } else {
            static_assert(std::is_same_v<T, void>,
                          "generic_parse 只支持 string / bool / 整型 / 浮点");
        }
    }

}  // namespace num

#endif  // NUM_CONVERT_H
