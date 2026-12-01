#pragma once
#ifndef NUM_AGGREGATES_H
#define NUM_AGGREGATES_H 1

// spec: sum.go

#include <algorithm>
#include <cmath>
#include <cstddef>
#include <type_traits>
#include <vector>

#include "num/type.h"

//
// 求和：走 xtensor 的归约表达式（xsimd 后端分块向量化），空输入返回 0。
// 分块累加与 Go 的 `Sum_AVX2` 同口径，不与 `Sum_Go` 的逐元素顺序一致；
// 用例按 NumPy 的容差比较（CONTRIBUTING.md §5.6.3）。


namespace num {

    template<typename T>
    inline T sum(const Vector<T> &x) {
        return xt::sum(x, xt::evaluation_strategy::immediate)();
    }

}  // namespace num

//
// 均值：空输入返回 0（Go 门面层 Mean 经 UnaryOperations1，长度 0 时返回零值，
// 不是抛错 —— 不要照 x32/x64 的 panic 改）。


namespace num {

    template<typename T>
    inline T mean(const Vector<T> &x) {
        if (x.size() == 0) {
            return T{};
        }
        return sum(x) / static_cast<T>(x.size());
    }

}  // namespace num

//
// 中位数：先排序再取中点。空序列 NaN；单元素返回其本身；偶长取中间两数的平均；
// 奇长取中间那个；任一 NaN 传播。



namespace num {

    template<typename T>
    inline DType median(const Vector<T> &values) {
        const std::size_t n = values.size();
        if (n == 0) {
            return nan();
        }
        std::vector<T> ordered(values.cbegin(), values.cend());
        if constexpr (std::is_floating_point_v<T>) {
            for (const T value : ordered) {
                if (std::isnan(value)) {
                    return nan();
                }
            }
        }
        std::sort(ordered.begin(), ordered.end());
        const std::size_t i = n / 2;
        if (n % 2 == 0) {
            return static_cast<DType>(ordered[i - 1] + ordered[i]) / 2.0;
        }
        return static_cast<DType>(ordered[i]);
    }

}  // namespace num

//
// 标准差（总体口径：除以 n，不是 n-1 的样本口径）。空输入返回 0。
//
// 命名：Go 的 Std 在 C++ 侧不能叫 std —— `num::std` 会把 `std::` 限定名遮蔽，
// 同命名空间内所有 `std::xxx` 立刻编不过；故统一叫 stddev，对照表已登记。



namespace num {

    template<typename T>
    inline T stddev(const Vector<T> &x) {
        static_assert(std::is_floating_point_v<T>, "stddev 只支持 f32 / f64");
        if (x.size() == 0) {
            return T{};
        }
        const T m = mean(x);
        const auto dv = x - m;
        const T acc = xt::sum(dv * dv, xt::evaluation_strategy::immediate)();
        return static_cast<T>(std::sqrt(static_cast<f64>(acc / static_cast<T>(x.size()))));
    }

}  // namespace num

//
// 非零计数：数值按「不为 0」计入（NaN 不为 0，故**计入**），布尔按「为真」计入。



namespace num {

    template<typename T>
    inline std::size_t count(const Vector<T> &x) {
        std::size_t n = 0;
        for (std::size_t i = 0; i < x.size(); ++i) {
            if constexpr (std::is_same_v<T, bool>) {
                if (x[i]) {
                    ++n;
                }
            } else {
                if (x[i] != T{0}) {
                    ++n;
                }
            }
        }
        return n;
    }

}  // namespace num

//
// 协方差与方差（均为总体口径：除以 n）。长度不等或空输入一律返回 0，
// 不抛异常 —— 与 Go 一致。


namespace num {

    inline f64 covariance(const Vector<f64> &x, const Vector<f64> &y) {
        if (x.size() != y.size() || x.size() == 0) {
            return 0;
        }
        const f64 mx = mean(x);
        const f64 my = mean(y);
        f64 s = 0.0;
        for (std::size_t i = 0; i < x.size(); ++i) {
            s += (x[i] - mx) * (y[i] - my);
        }
        return s / static_cast<f64>(x.size());
    }

    inline f64 variance(const Vector<f64> &x) {
        if (x.size() == 0) {
            return 0;
        }
        const f64 m = mean(x);
        f64 s = 0.0;
        for (std::size_t i = 0; i < x.size(); ++i) {
            const f64 dv = x[i] - m;
            s += dv * dv;
        }
        return s / static_cast<f64>(x.size());
    }

}  // namespace num

//
// 累计和：第 i 个元素等于 x[0..i] 之和（顺序累加，不重排）。


namespace num {

    template<typename T>
    inline Vector<T> cumsum(const Vector<T> &x) {
        Vector<T> d = x;
        T s{};
        for (std::size_t i = 0; i < d.size(); ++i) {
            s += d[i];
            d[i] = s;
        }
        return d;
    }

    template<typename T>
    inline void cumsum_inplace(Vector<T> &x) {
        T s{};
        for (std::size_t i = 0; i < x.size(); ++i) {
            s += x[i];
            x[i] = s;
        }
    }

}  // namespace num

#endif  // NUM_AGGREGATES_H
