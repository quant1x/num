#pragma once
#ifndef NUM_ELEMENTWISE_H
#define NUM_ELEMENTWISE_H 1

// spec: abs.go

#include <cmath>
#include <cstddef>
#include <string>
#include <type_traits>
#include <xtensor/core/xmath.hpp>

#include "num/builtin.h"
#include "num/type.h"

//
// 逐元素绝对值 + 标量绝对值。浮点按位清符号位（与 Go 一致：abs(-0.0) = +0.0，
// abs(NaN) 仍是 NaN），整型用 Go 的 (n ^ shifted) - shifted 口径（最小值溢出仍返回
// 自身，与 Go 相同）。




namespace num {

    // 逐元素绝对值；无符号类型原样返回（Go Abs 同口径）
    template<typename T>
    inline Vector<T> abs(const Vector<T> &x) {
        if constexpr (std::is_unsigned_v<T>) {
            return x;
        } else {
            Vector<T> d = xt::abs(x);
            return d;
        }
    }

    template<typename T>
    inline void abs_inplace(Vector<T> &x) {
        if constexpr (!std::is_unsigned_v<T>) {
            x = xt::abs(x);
        }
    }

    inline i8 abs_int8(i8 n) {
        const i8 shifted = static_cast<i8>(n >> 7);
        return static_cast<i8>((n ^ shifted) - shifted);
    }

    inline i16 abs_int16(i16 n) {
        const i16 shifted = static_cast<i16>(n >> 15);
        return static_cast<i16>((n ^ shifted) - shifted);
    }

    inline i32 abs_int32(i32 n) {
        const i32 shifted = n >> 31;
        return (n ^ shifted) - shifted;
    }

    inline i64 abs_int64(i64 n) {
        const i64 shifted = n >> 63;
        return (n ^ shifted) - shifted;
    }

    inline i64 abs_int(i64 n) {
        const i64 shifted = n >> 63;
        return (n ^ shifted) - shifted;
    }

    inline f32 abs_float32(f32 n) { return std::fabs(n); }

    inline f64 abs_float64(f64 n) { return std::fabs(n); }

}  // namespace num

//
// 逐元素平方根。特殊值按 IEEE：sqrt(+Inf) = +Inf、sqrt(-Inf) = NaN、sqrt(±0) = ±0，
// 次正规输入不归零。




namespace num {

    // 非浮点类型在编译期即拒绝（Go 侧是同义的运行期 ErrUnsupportedType）
    template<typename T>
    inline Vector<T> sqrt(const Vector<T> &x) {
        static_assert(std::is_floating_point_v<T>, "sqrt 只支持 f32 / f64");
        Vector<T> d = xt::sqrt(x);
        return d;
    }

    template<typename T>
    inline void sqrt_inplace(Vector<T> &x) {
        static_assert(std::is_floating_point_v<T>, "sqrt 只支持 f32 / f64");
        x = xt::sqrt(x);
    }

}  // namespace num

//
// 逐元素整数次幂。求值口径与 Go 一致：**先升到 f64 求幂再落回 T**，
// 因此 f32 输入走的是 f64 精度的 pow，不要改成 f32 精度以求快。



namespace num {

    template<typename T>
    inline Vector<T> pow(const Vector<T> &x, int n) {
        const f64 e = static_cast<f64>(n);
        Vector<T> d = Vector<T>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = static_cast<T>(std::pow(static_cast<f64>(x[i]), e));
        }
        return d;
    }

    template<typename T>
    inline void pow_inplace(Vector<T> &x, int n) {
        x = pow(x, n);
    }


    // 逐元素幂：两个序列等长；浮点求值升到 f64 再落回 T（与整数幂同口径）
    template<typename T>
    inline Vector<T> pow(const Vector<T> &x, const Vector<T> &y) {
        if (x.size() != y.size()) {
            throw LengthMismatch();
        }
        Vector<T> d = Vector<T>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = static_cast<T>(std::pow(static_cast<f64>(x[i]), static_cast<f64>(y[i])));
        }
        return d;
    }

}  // namespace num

//
// log1p / expm1 是为小参数保精度而设的对数 / 指数族：x ≈ 0 时直接算 log(1+x) 会把
// 1+x 舍成 1、直接算 e^x - 1 会把 e^x 舍成 1，有效数字全丢，故走 std::log1p /
// std::expm1。
//
// 输出固定为 Vector<f64>：与 Go 返回 []float64 同口径，不随入参宽度变化（f32 入参
// 也返回 f64），不要改成同宽度返回。
//
// log1p 在 1 + x <= 0 处无定义，抛 DomainError（Go 返回 error）；NaN 一路传出去 ——
// 1 + NaN <= 0 为假，不触发定义域检查。
//
// Go 的 Log1pUnrolled / Expm1Unrolled 是手写四路展开的性能路径，C++ 侧由 xtensor
// 表达式向量化承担，不另设同名入口。



namespace num {

    // 逐元素 log(1 + x)
    template<typename T>
    inline Vector<f64> log1p(const Vector<T> &x) {
        static_assert(std::is_arithmetic_v<T> && !std::is_same_v<T, bool>, "log1p 只接受数值类型");
        const std::size_t n = x.size();
        Vector<f64> d = Vector<f64>::from_shape({n});
        for (std::size_t i = 0; i < n; ++i) {
            const f64 v = static_cast<f64>(x[i]);
            if (1.0 + v <= 0.0) {
                throw DomainError(std::string("Log1p undefined for x[") + std::to_string(i) + "]=" +
                                  std::to_string(v) + ": 1 + x <= 0");
            }
            d[i] = std::log1p(v);
        }
        return d;
    }

    // 逐元素 e^x - 1
    template<typename T>
    inline Vector<f64> expm1(const Vector<T> &x) {
        static_assert(std::is_arithmetic_v<T> && !std::is_same_v<T, bool>, "expm1 只接受数值类型");
        const std::size_t n = x.size();
        Vector<f64> d = Vector<f64>::from_shape({n});
        for (std::size_t i = 0; i < n; ++i) {
            d[i] = std::expm1(static_cast<f64>(x[i]));
        }
        return d;
    }


    // 逐元素 e^x
    template<typename T>
    inline Vector<T> exp(const Vector<T> &x) {
        Vector<T> d = Vector<T>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = std::exp(x[i]);
        }
        return d;
    }

    // 逐元素自然对数
    template<typename T>
    inline Vector<T> log(const Vector<T> &x) {
        Vector<T> d = Vector<T>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = std::log(x[i]);
        }
        return d;
    }

    // 逐元素以 2 为底的对数
    template<typename T>
    inline Vector<T> log2(const Vector<T> &x) {
        Vector<T> d = Vector<T>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = std::log2(x[i]);
        }
        return d;
    }

    // 逐元素以 10 为底的对数
    template<typename T>
    inline Vector<T> log10(const Vector<T> &x) {
        Vector<T> d = Vector<T>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = std::log10(x[i]);
        }
        return d;
    }

}  // namespace num

#endif  // NUM_ELEMENTWISE_H
