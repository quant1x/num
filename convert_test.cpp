#include <cmath>
#include <gtest/gtest.h>
#include <limits>
#include <string>
#include <vector>

#include <num/builtin.h>
#include <num/convert.h>
#include <num/type.h>

// spec: type_strings.go
//
// 覆盖口径：浮点转字符串按 Go 的 FormatFloat(v, 'G', -1, bits) —— 有效数字取最短往返表示，
// 十进制指数 < -4 或 >= 6 时用大写 E 的科学计数法，否则定点；负零是 "-0"、NaN 是 "NaN"、
// 无穷是 "+Inf" / "-Inf"。期望值由 Go 侧同值 FormatFloat 输出逐字核对过。




namespace {

    using num::f32;
    using num::f64;
    using num::i64;
    using num::u8;
    using num::Vector;

    TEST(TypeStrings, IsEmpty) {
        EXPECT_TRUE(num::is_empty(""));
        EXPECT_TRUE(num::is_empty("   "));
        EXPECT_TRUE(num::is_empty(std::string_view("\t\n\r\v\f", 5)));
        EXPECT_FALSE(num::is_empty(" x "));
        EXPECT_FALSE(num::is_empty("0"));
    }

    TEST(TypeStrings, StringIsNaN) {
        EXPECT_TRUE(num::string_is_nan("NaN"));
        EXPECT_TRUE(num::string_is_nan(" nan "));
        EXPECT_TRUE(num::string_is_nan("NAN"));
        EXPECT_FALSE(num::string_is_nan("nan0"));
        EXPECT_FALSE(num::string_is_nan("na"));
        EXPECT_FALSE(num::string_is_nan(""));
    }

    TEST(TypeStrings, ToStringIntegers) {
        EXPECT_EQ(num::to_string(static_cast<num::i8>(-128)), "-128");
        EXPECT_EQ(num::to_string(static_cast<u8>(255)), "255");
        EXPECT_EQ(num::to_string(static_cast<i64>(0)), "0");
        EXPECT_EQ(num::to_string(std::numeric_limits<i64>::min()), "-9223372036854775808");
    }

    TEST(TypeStrings, ToStringBool) {
        EXPECT_EQ(num::to_string(true), "true");
        EXPECT_EQ(num::to_string(false), "false");
    }

    TEST(TypeStrings, ToStringFloatGeneralForm) {
        EXPECT_EQ(num::to_string(123456.0), "123456");
        EXPECT_EQ(num::to_string(1234567.0), "1.234567E+06");
        EXPECT_EQ(num::to_string(1e6), "1E+06");
        EXPECT_EQ(num::to_string(1e-5), "1E-05");
        EXPECT_EQ(num::to_string(0.0001), "0.0001");
        EXPECT_EQ(num::to_string(0.00012345), "0.00012345");
        EXPECT_EQ(num::to_string(1.5), "1.5");
        EXPECT_EQ(num::to_string(0.1), "0.1");
        EXPECT_EQ(num::to_string(-1234.5678), "-1234.5678");
        EXPECT_EQ(num::to_string(1e300), "1E+300");
    }

    TEST(TypeStrings, ToStringSpecialValues) {
        EXPECT_EQ(num::to_string(0.0), "0");
        EXPECT_EQ(num::to_string(-0.0), "-0");
        EXPECT_EQ(num::to_string(std::numeric_limits<f64>::quiet_NaN()), "NaN");
        EXPECT_EQ(num::to_string(std::numeric_limits<f64>::infinity()), "+Inf");
        EXPECT_EQ(num::to_string(-std::numeric_limits<f64>::infinity()), "-Inf");
        EXPECT_EQ(num::to_string(std::numeric_limits<f64>::min()), "2.2250738585072014E-308");
    }

    TEST(TypeStrings, ToStringFloat32UsesShortestForSingle) {
        EXPECT_EQ(num::to_string(static_cast<f32>(0.1f)), "0.1");
        EXPECT_EQ(num::to_string(static_cast<f32>(1.1f)), "1.1");
        EXPECT_EQ(num::to_string(static_cast<f32>(123.456f)), "123.456");
        EXPECT_EQ(num::to_string(std::numeric_limits<f32>::max()), "3.4028235E+38");
        EXPECT_EQ(num::to_string(std::numeric_limits<f32>::denorm_min()), "1E-45");
    }

    TEST(TypeStrings, ToStringString) {
        EXPECT_EQ(num::to_string(std::string_view("abc")), "abc");
        EXPECT_EQ(num::to_string(""), "");
    }

    TEST(TypeStrings, SliceToString) {
        const Vector<i64> v = {1, -2, 3};
        const std::vector<std::string> s = num::slice_to_string(v);
        ASSERT_EQ(s.size(), 3u);
        EXPECT_EQ(s[0], "1");
        EXPECT_EQ(s[1], "-2");
        EXPECT_EQ(s[2], "3");
    }

    TEST(TypeStrings, SliceToStringFloatAndBool) {
        const Vector<f64> v = {1.5, 1e7};
        const std::vector<std::string> s = num::slice_to_string(v);
        ASSERT_EQ(s.size(), 2u);
        EXPECT_EQ(s[0], "1.5");
        EXPECT_EQ(s[1], "1E+07");

        const Vector<bool> b = {true, false};
        const std::vector<std::string> bs = num::slice_to_string(b);
        ASSERT_EQ(bs.size(), 2u);
        EXPECT_EQ(bs[0], "true");
        EXPECT_EQ(bs[1], "false");
    }

    TEST(TypeStrings, SliceToStringEmpty) {
        const Vector<f64> v = Vector<f64>::from_shape({0});
        EXPECT_TRUE(num::slice_to_string(v).empty());
    }

    TEST(TypeStrings, SliceToStringPassesStringsThrough) {
        const std::vector<std::string> in = {"a", "b"};
        EXPECT_EQ(num::slice_to_string(in), in);
    }

    TEST(TypeStrings, Constants) {
        EXPECT_EQ(num::string_nan, "NaN");
        EXPECT_EQ(num::nil2string, "NaN");
        EXPECT_EQ(num::true2string, "true");
        EXPECT_EQ(num::false2string, "false");
        ASSERT_EQ(num::possible_na_of_string.size(), 4u);
        EXPECT_EQ(num::possible_na_of_string[0], "NA");
        EXPECT_EQ(num::possible_na_of_string[3], "<nil>");
    }

}  // namespace

//
// 覆盖口径：true / false 词表（含大小写混写与中文词，两边都不命中时两个函数都返回 false）；
// ParseBool 认 strconv 的固定词表且**不去空白**；解析失败按 ignore_parse_exceptions 返回 false
// 或抛 DomainError；to_bool 对字符串先看空、再看词表、最后落到 parse_bool。




namespace {

    using num::f32;
    using num::f64;
    using num::i64;
    using num::u8;
    using num::Vector;

    TEST(TypeBool, StringIsTrue) {
        EXPECT_TRUE(num::string_is_true("true"));
        EXPECT_TRUE(num::string_is_true("TRUE"));
        EXPECT_TRUE(num::string_is_true("True"));
        EXPECT_TRUE(num::string_is_true("y"));
        EXPECT_TRUE(num::string_is_true("Yes"));
        EXPECT_TRUE(num::string_is_true("ON"));
        EXPECT_TRUE(num::string_is_true("1"));
        EXPECT_TRUE(num::string_is_true("真"));
        EXPECT_FALSE(num::string_is_true("false"));
        EXPECT_FALSE(num::string_is_true(""));
        EXPECT_FALSE(num::string_is_true("maybe"));
    }

    TEST(TypeBool, StringIsFalse) {
        EXPECT_TRUE(num::string_is_false("false"));
        EXPECT_TRUE(num::string_is_false("FALSE"));
        EXPECT_TRUE(num::string_is_false("No"));
        EXPECT_TRUE(num::string_is_false("off"));
        EXPECT_TRUE(num::string_is_false("0"));
        EXPECT_TRUE(num::string_is_false("假"));
        EXPECT_FALSE(num::string_is_false("true"));
        EXPECT_FALSE(num::string_is_false("maybe"));
    }

    TEST(TypeBool, UnknownWordHitsNeither) {
        EXPECT_FALSE(num::string_is_true("maybe"));
        EXPECT_FALSE(num::string_is_false("maybe"));
    }

    TEST(TypeBool, BoolToNumbers) {
        EXPECT_EQ(num::bool_to_int(true), 1);
        EXPECT_EQ(num::bool_to_int(false), 0);
        EXPECT_EQ(num::bool_to_int32(true), 1);
        EXPECT_EQ(num::bool_to_int64(false), 0);
        EXPECT_FLOAT_EQ(num::bool_to_float32(true), 1.0f);
        EXPECT_FLOAT_EQ(num::bool_to_float32(false), 0.0f);
        EXPECT_DOUBLE_EQ(num::bool_to_float64(true), 1.0);
        EXPECT_DOUBLE_EQ(num::bool_to_float64(false), 0.0);
    }

    TEST(TypeBool, BoolToString) {
        EXPECT_EQ(num::bool_to_string(true), "true");
        EXPECT_EQ(num::bool_to_string(false), "false");
    }

    TEST(TypeBool, ParseBoolKnownWords) {
        EXPECT_TRUE(num::parse_bool("1"));
        EXPECT_TRUE(num::parse_bool("t"));
        EXPECT_TRUE(num::parse_bool("T"));
        EXPECT_TRUE(num::parse_bool("true"));
        EXPECT_TRUE(num::parse_bool("TRUE"));
        EXPECT_TRUE(num::parse_bool("True"));
        EXPECT_FALSE(num::parse_bool("0"));
        EXPECT_FALSE(num::parse_bool("f"));
        EXPECT_FALSE(num::parse_bool("F"));
        EXPECT_FALSE(num::parse_bool("false"));
        EXPECT_FALSE(num::parse_bool("FALSE"));
        EXPECT_FALSE(num::parse_bool("False"));
    }

    TEST(TypeBool, ParseBoolInvalidFallsBackToFalse) {
        // 默认 ignore_parse_exceptions = true：解析失败返回零值
        EXPECT_TRUE(num::ignore_parse_exceptions);
        EXPECT_FALSE(num::parse_bool("yes"));   // strconv.ParseBool 不认 yes
        EXPECT_FALSE(num::parse_bool(""));
        EXPECT_FALSE(num::parse_bool(" true")); // 不去空白
    }

    TEST(TypeBool, ParseBoolInvalidThrowsWhenNotIgnored) {
        num::ignore_parse_exceptions = false;
        EXPECT_THROW(num::parse_bool("yes"), num::DomainError);
        num::ignore_parse_exceptions = true;
        EXPECT_FALSE(num::parse_bool("yes"));
    }

    TEST(TypeBool, ToBoolFromNumbers) {
        EXPECT_TRUE(num::to_bool(true));
        EXPECT_FALSE(num::to_bool(false));
        EXPECT_TRUE(num::to_bool(1));
        EXPECT_FALSE(num::to_bool(0));
        EXPECT_TRUE(num::to_bool(-5));
        EXPECT_TRUE(num::to_bool(0.5));
        EXPECT_FALSE(num::to_bool(0.0));
        EXPECT_TRUE(num::to_bool(static_cast<u8>(200)));
        EXPECT_TRUE(num::to_bool(static_cast<i64>(-1)));
    }

    TEST(TypeBool, ToBoolFromStrings) {
        EXPECT_FALSE(num::to_bool(""));       // 空串按 nil2bool
        EXPECT_FALSE(num::to_bool("   "));
        EXPECT_TRUE(num::to_bool("yes"));      // 词表命中，不走 ParseBool
        EXPECT_FALSE(num::to_bool("no"));
        EXPECT_TRUE(num::to_bool("真"));
        EXPECT_TRUE(num::to_bool("true"));
        EXPECT_FALSE(num::to_bool("false"));
        EXPECT_FALSE(num::to_bool("maybe"));   // 词表不命中 → ParseBool 失败 → false
    }

    TEST(TypeBool, SliceToBoolFromNumbers) {
        const Vector<i64> v = {0, 1, -2};
        const Vector<bool> b = num::slice_to_bool(v);
        ASSERT_EQ(b.size(), 3u);
        EXPECT_FALSE(b[0]);
        EXPECT_TRUE(b[1]);
        EXPECT_TRUE(b[2]);
    }

    TEST(TypeBool, SliceToBoolFromFloats) {
        const Vector<f64> v = {0.0, 0.5, -1.0};
        const Vector<bool> b = num::slice_to_bool(v);
        EXPECT_FALSE(b[0]);
        EXPECT_TRUE(b[1]);
        EXPECT_TRUE(b[2]);

        const Vector<f32> f = {0.0f, 2.0f};
        const Vector<bool> fb = num::slice_to_bool(f);
        EXPECT_FALSE(fb[0]);
        EXPECT_TRUE(fb[1]);
    }

    TEST(TypeBool, SliceToBoolFromBoolIsPassthrough) {
        const Vector<bool> in = {true, false};
        EXPECT_EQ(num::slice_to_bool(in), in);
    }

    TEST(TypeBool, SliceToBoolFromStrings) {
        const std::vector<std::string> in = {"yes", "no", "", "maybe"};
        const Vector<bool> b = num::slice_to_bool(in);
        ASSERT_EQ(b.size(), 4u);
        EXPECT_TRUE(b[0]);
        EXPECT_FALSE(b[1]);
        EXPECT_FALSE(b[2]);
        EXPECT_FALSE(b[3]);
    }

    TEST(TypeBool, SliceToBoolEmpty) {
        const Vector<f64> v = Vector<f64>::from_shape({0});
        EXPECT_EQ(num::slice_to_bool(v).size(), 0u);
    }

}  // namespace

//
// 覆盖口径：期望值全部取自 Go 侧的实际输出。几个容易踩的点：
//   - `parse_int64("1e5")` 是 485 —— 10 进制失败后会按 16 进制再解析一次；
//   - `parse_int64("0x1F")` 是 0 —— Go 只在 base = 0 时认 "0x" 前缀，显式 base 16 不认；
//   - `parse_float32("1e50")` 是 NaN —— 32 位精度越界按解析失败处理；
//   - 浮点转整型的 NaN / ±Inf / 越界一律给 MinInt32 / MinInt64（Go 在 amd64 上的结果）。




namespace {

    using num::f32;
    using num::f64;
    using num::i32;
    using num::i64;
    using num::Vector;

    TEST(ParseInt64, DecimalAndHexFallback) {
        EXPECT_EQ(num::parse_int64("123"), 123);
        EXPECT_EQ(num::parse_int64("-45"), -45);
        EXPECT_EQ(num::parse_int64("1F"), 31);
        EXPECT_EQ(num::parse_int64("1e5"), 485);      // 16 进制回退：0x1e5
        EXPECT_EQ(num::parse_int64("0x1F"), 0);       // Go 不认 0x 前缀
        EXPECT_EQ(num::parse_int64(" 42 "), 0);       // 不去空白
        EXPECT_EQ(num::parse_int64("9223372036854775808"), 0);
        EXPECT_EQ(num::parse_int64("+7"), 7);
    }

    TEST(ParseInt64, WordTable) {
        EXPECT_EQ(num::parse_int64(""), 0);
        EXPECT_EQ(num::parse_int64("   "), 0);
        EXPECT_EQ(num::parse_int64("true"), 1);
        EXPECT_EQ(num::parse_int64("no"), 0);
        EXPECT_EQ(num::parse_int64("nan"), 0);
        EXPECT_EQ(num::parse_int64("NaN"), 0);
    }

    TEST(ParseInt32, RangeAndHex) {
        EXPECT_EQ(num::parse_int32("2147483647"), 2147483647);
        EXPECT_EQ(num::parse_int32("-2147483648"), -2147483648);
        EXPECT_EQ(num::parse_int32("2147483648"), 0);   // 越界
        EXPECT_EQ(num::parse_int32("1F"), 31);
        EXPECT_EQ(num::parse_int32("true"), 1);
        EXPECT_EQ(num::parse_int32(""), 0);
    }

    TEST(ParseFloat64, NumbersAndWords) {
        EXPECT_DOUBLE_EQ(num::parse_float64("3.14"), 3.14);
        EXPECT_DOUBLE_EQ(num::parse_float64("1e3"), 1000.0);
        EXPECT_DOUBLE_EQ(num::parse_float64("-2.5"), -2.5);
        EXPECT_TRUE(std::isnan(num::parse_float64("NaN")));
        EXPECT_TRUE(std::isnan(num::parse_float64("nan")));
        EXPECT_TRUE(std::isinf(num::parse_float64("Inf")));
        EXPECT_GT(num::parse_float64("Inf"), 0.0);
        EXPECT_LT(num::parse_float64("-Infinity"), 0.0);
        EXPECT_DOUBLE_EQ(num::parse_float64("0x1p-2"), 0.25);   // 十六进制浮点
        EXPECT_DOUBLE_EQ(num::parse_float64("true"), 1.0);
        EXPECT_DOUBLE_EQ(num::parse_float64("false"), 0.0);
    }

    TEST(ParseFloat64, FailuresBecomeNaN) {
        EXPECT_TRUE(std::isnan(num::parse_float64("")));
        EXPECT_TRUE(std::isnan(num::parse_float64("   ")));
        EXPECT_TRUE(std::isnan(num::parse_float64("abc")));
        EXPECT_TRUE(std::isnan(num::parse_float64("1e400")));   // 越界
    }

    TEST(ParseFloat32, NarrowedPrecision) {
        EXPECT_FLOAT_EQ(num::parse_float32("0.1"), 0.1f);
        EXPECT_FLOAT_EQ(num::parse_float32("3.4e38"), 3.4e38f);
        EXPECT_TRUE(std::isnan(num::parse_float32("1e50")));    // 32 位越界
        EXPECT_TRUE(std::isnan(num::parse_float32("abc")));
        EXPECT_FLOAT_EQ(num::parse_float32("true"), 1.0f);
    }

    TEST(ParseErrors, ThrowWhenNotIgnored) {
        // 注意 "abc" 不是非法输入：它是合法的 16 进制（= 2748），故用 "xyz"
        num::ignore_parse_exceptions = false;
        EXPECT_THROW(num::parse_int64("xyz"), num::DomainError);
        EXPECT_THROW(num::parse_int32("xyz"), num::DomainError);
        EXPECT_THROW(num::parse_float64("xyz"), num::DomainError);
        EXPECT_THROW(num::parse_float32("xyz"), num::DomainError);
        num::ignore_parse_exceptions = true;
        EXPECT_EQ(num::parse_int64("xyz"), 0);
        EXPECT_TRUE(std::isnan(num::parse_float64("xyz")));
    }

    TEST(ParseInt, HexLettersAreValidHex) {
        // Go 侧同样如此：10 进制失败后按 16 进制再解析，"abc" 得到 2748
        EXPECT_EQ(num::parse_int64("abc"), 0xabc);
        EXPECT_EQ(num::parse_int32("abc"), 0xabc);
    }

    TEST(FloatToInt, TruncatesTowardZero) {
        EXPECT_EQ(num::float_to_int64(2.7), 2);
        EXPECT_EQ(num::float_to_int64(-2.7), -2);
        EXPECT_EQ(num::float_to_int32(2.7), 2);
        EXPECT_EQ(num::float_to_int32(-2.7), -2);
    }

    TEST(FloatToInt, OutOfRangeGivesMinValue) {
        constexpr f64 inf = std::numeric_limits<f64>::infinity();
        const f64 nan = std::numeric_limits<f64>::quiet_NaN();
        EXPECT_EQ(num::float_to_int64(nan), std::numeric_limits<i64>::min());
        EXPECT_EQ(num::float_to_int64(inf), std::numeric_limits<i64>::min());
        EXPECT_EQ(num::float_to_int64(-inf), std::numeric_limits<i64>::min());
        EXPECT_EQ(num::float_to_int64(1e20), std::numeric_limits<i64>::min());
        EXPECT_EQ(num::float_to_int32(nan), std::numeric_limits<i32>::min());
        EXPECT_EQ(num::float_to_int32(1e20), std::numeric_limits<i32>::min());
        EXPECT_EQ(num::float_to_int32(-1e20), std::numeric_limits<i32>::min());
    }

    TEST(SliceFloatToInt, TruncatesEachElement) {
        const Vector<f64> v = {2.7, -2.7, 0.5, -0.5};
        const Vector<i64> d64 = num::slice_float_to_int64(v);
        ASSERT_EQ(d64.size(), 4u);
        EXPECT_EQ(d64[0], 2);
        EXPECT_EQ(d64[1], -2);
        EXPECT_EQ(d64[2], 0);
        EXPECT_EQ(d64[3], 0);

        const Vector<i32> d32 = num::slice_float_to_int32(v);
        EXPECT_EQ(d32[0], 2);
        EXPECT_EQ(d32[1], -2);
    }

    TEST(SliceToInts, NumbersBoolsAndStrings) {
        const Vector<f64> f = {2.7, -2.7};
        const Vector<i64> a = num::slice_to_ints(f);
        EXPECT_EQ(a[0], 2);
        EXPECT_EQ(a[1], -2);

        const Vector<bool> b = {true, false};
        const Vector<i64> c = num::slice_to_ints(b);
        EXPECT_EQ(c[0], 1);
        EXPECT_EQ(c[1], 0);

        const std::vector<std::string> s = {"11", "x", "true"};
        const Vector<i64> e = num::slice_to_ints(s);
        ASSERT_EQ(e.size(), 3u);
        EXPECT_EQ(e[0], 11);
        EXPECT_EQ(e[1], 0);
        EXPECT_EQ(e[2], 1);
    }

    TEST(SliceToFloat64, FromEverySource) {
        const Vector<i64> ints = {1, -2};
        const Vector<f64> a = num::slice_to_float64(ints);
        EXPECT_DOUBLE_EQ(a[0], 1.0);
        EXPECT_DOUBLE_EQ(a[1], -2.0);

        const Vector<f32> single = {0.1f};
        const Vector<f64> b = num::slice_to_float64(single);
        EXPECT_DOUBLE_EQ(b[0], static_cast<f64>(0.1f));   // 单精度原值，不是 0.1

        const Vector<bool> flags = {true, false};
        const Vector<f64> c = num::slice_to_float64(flags);
        EXPECT_DOUBLE_EQ(c[0], 1.0);
        EXPECT_DOUBLE_EQ(c[1], 0.0);

        const std::vector<std::string> s = {"1.5", "x", "false"};
        const Vector<f64> e = num::slice_to_float64(s);
        ASSERT_EQ(e.size(), 3u);
        EXPECT_DOUBLE_EQ(e[0], 1.5);
        EXPECT_TRUE(std::isnan(e[1]));
        EXPECT_DOUBLE_EQ(e[2], 0.0);
    }

    TEST(SliceToFloat32, NarrowsFromFloat64) {
        const Vector<f64> v = {0.1, 1e40};
        const Vector<f32> d = num::slice_to_float32(v);
        ASSERT_EQ(d.size(), 2u);
        EXPECT_FLOAT_EQ(d[0], 0.1f);
        EXPECT_TRUE(std::isinf(d[1]));   // 超出单精度范围，转成 +Inf（与 Go 的类型转换一致）
    }

    TEST(Float64IsNaN, NaNAndInfBothCount) {
        EXPECT_TRUE(num::float64_is_nan(std::numeric_limits<f64>::quiet_NaN()));
        EXPECT_TRUE(num::float64_is_nan(std::numeric_limits<f64>::infinity()));
        EXPECT_TRUE(num::float64_is_nan(-std::numeric_limits<f64>::infinity()));
        EXPECT_FALSE(num::float64_is_nan(1.0));
        EXPECT_TRUE(num::float32_is_nan(std::numeric_limits<f32>::quiet_NaN()));
        EXPECT_TRUE(num::float32_is_nan(std::numeric_limits<f32>::infinity()));
        EXPECT_FALSE(num::float32_is_nan(0.0f));
    }

    TEST(Constants, NumericLimits) {
        EXPECT_EQ(num::max_int64, std::numeric_limits<i64>::max());
        EXPECT_EQ(num::min_int64, std::numeric_limits<i64>::min());
        EXPECT_EQ(num::max_int32, std::numeric_limits<i32>::max());
        EXPECT_EQ(num::min_int32, std::numeric_limits<i32>::min());
        EXPECT_DOUBLE_EQ(num::max_float64, std::numeric_limits<f64>::max());
        EXPECT_DOUBLE_EQ(num::min_float64, std::numeric_limits<f64>::denorm_min());
        EXPECT_FLOAT_EQ(num::max_float32, std::numeric_limits<f32>::max());
        EXPECT_DOUBLE_EQ(num::true2float64, 1.0);
        EXPECT_DOUBLE_EQ(num::false2float64, 0.0);
    }

}  // namespace

//
// 覆盖口径：整型目标先按 float64 解析（不是 parse_int64），所以 "1e5" 得 100000、"1F" 得 0；
// NaN / ±Inf 给 0；越界先落到 i64（MinInt64）再按目标宽度截断。期望值全部取自 Go 侧实测。




namespace {

    using num::f32;
    using num::f64;
    using num::i8;
    using num::i16;
    using num::i32;
    using num::i64;
    using num::u8;
    using num::u32;
    using num::u64;

    TEST(GenericParse, IntegersGoThroughFloat64) {
        EXPECT_EQ(num::generic_parse<i32>("1e5"), 100000);   // 不是 parse_int32 的 485
        EXPECT_EQ(num::generic_parse<i64>("123"), 123);
        EXPECT_EQ(num::generic_parse<i64>("-45"), -45);
        EXPECT_EQ(num::generic_parse<i16>("300"), 300);
        EXPECT_EQ(num::generic_parse<i64>("true"), 1);       // true 词 → ParseFloat64 得 1
        EXPECT_EQ(num::generic_parse<i64>("0x1p-2"), 0);     // 0.25 截断为 0
    }

    TEST(GenericParse, HexLookingStringsFailToZero) {
        // ParseFloat64 不认 16 进制整数写法，失败给 NaN，非浮点目标随即给 0
        EXPECT_EQ(num::generic_parse<i64>("1F"), 0);
        EXPECT_EQ(num::generic_parse<i64>("abc"), 0);
        EXPECT_EQ(num::generic_parse<i64>(""), 0);
        EXPECT_EQ(num::generic_parse<i64>("+Inf"), 0);
        EXPECT_EQ(num::generic_parse<i64>("NaN"), 0);
    }

    TEST(GenericParse, NarrowIntegersWrap) {
        EXPECT_EQ(num::generic_parse<i8>("300"), 44);
        EXPECT_EQ(num::generic_parse<u8>("-1"), 255);
        EXPECT_EQ(num::generic_parse<i8>("1e20"), 0);
        EXPECT_EQ(num::generic_parse<u32>("1e20"), 0);
        EXPECT_EQ(num::generic_parse<i64>("1e20"), std::numeric_limits<i64>::min());
        EXPECT_EQ(num::generic_parse<u64>("-1"), std::numeric_limits<u64>::max());
    }

    TEST(GenericParse, FloatsKeepNaNInf) {
        EXPECT_DOUBLE_EQ(num::generic_parse<f64>("3.14"), 3.14);
        EXPECT_DOUBLE_EQ(num::generic_parse<f64>("0x1p-2"), 0.25);
        EXPECT_TRUE(std::isnan(num::generic_parse<f32>("abc")));
        EXPECT_TRUE(std::isinf(num::generic_parse<f32>("1e50")));       // 收窄越界 → +Inf
        EXPECT_GT(num::generic_parse<f32>("1e50"), 0.0f);
        EXPECT_TRUE(std::isnan(num::generic_parse<f64>("")));
        EXPECT_FLOAT_EQ(num::generic_parse<f32>("0.1"), 0.1f);
    }

    TEST(GenericParse, Bools) {
        EXPECT_TRUE(num::generic_parse<bool>("yes"));
        EXPECT_TRUE(num::generic_parse<bool>("true"));
        EXPECT_TRUE(num::generic_parse<bool>("1"));
        EXPECT_FALSE(num::generic_parse<bool>("no"));
        EXPECT_FALSE(num::generic_parse<bool>(""));
        EXPECT_FALSE(num::generic_parse<bool>("maybe"));
    }

    TEST(GenericParse, StringsPassThrough) {
        EXPECT_EQ(num::generic_parse<std::string>("x"), "x");
        EXPECT_EQ(num::generic_parse<std::string>(""), "");
    }

}  // namespace
