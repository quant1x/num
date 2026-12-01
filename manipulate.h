#pragma once
#ifndef NUM_MANIPULATE_H
#define NUM_MANIPULATE_H 1

// spec: align.go

#include <cstddef>
#include <type_traits>
#include <utility>

#include "num/type.h"

//
// 把向量对齐到长度 n：比 n 长则截断，比 n 短则用 a 补齐。
// 缺位填什么由调用方决定 —— 二元算子传 type_default<T>()（浮点是 NaN），
// 这是 Go 侧 Align 的用法，不要在这里改成 0。


namespace num {

    // 对齐到长度 n（值语义：总是返回新向量，不改入参）
    template<typename T>
    inline Vector<T> align(const Vector<T> &x, T a, std::size_t n) {
        if (x.size() == n) {
            return x;
        }
        Vector<T> d = Vector<T>::from_shape({n});
        const std::size_t m = x.size() < n ? x.size() : n;
        for (std::size_t i = 0; i < m; ++i) {
            d[i] = x[i];
        }
        for (std::size_t i = m; i < n; ++i) {
            d[i] = a;
        }
        return d;
    }

}  // namespace num

//
// 形状查询：`(行数, 列数)`。一维容器的第二维按 Go 的习惯报 0（不是 1）。
//
// Go 的 Shape 靠 any 分派，另外两条分支在 C++ 没有对应：标量（any 为单值）报
// (0, 0)、非切片类型报 (-1, -1) —— C++ 的类型在编译期已知，用不上这两条。



namespace num {

    // 一维：(长度, 0)
    template<typename T>
    inline std::pair<i64, i64> shape(const Vector<T> &x) {
        return {static_cast<i64>(x.size()), 0};
    }

    // 二维：(行, 列)
    template<typename T>
    inline std::pair<i64, i64> shape(const Matrix<T> &x) {
        return {static_cast<i64>(x.shape(0)), static_cast<i64>(x.shape(1))};
    }

}  // namespace num

//
// 按周期数平移索引：n > 0 向右（前部留空），n < 0 向左（尾部留空），
// 越界与缺失的位置填 type_default<T>()（浮点是 NaN）。|n| >= len 时整条都是默认值。
//
// n == 0 返回**原序列**（位移 0 位不改变序列，见 num.md §2 缺失值填充）。



namespace num {

    // 常量位移
    template<typename T>
    inline Vector<T> shift(const Vector<T> &s, int n) {
        const std::size_t len = s.size();
        Vector<T> d = Vector<T>::from_shape({len});
        const auto m = static_cast<std::size_t>(n < 0 ? -static_cast<i64>(n) : static_cast<i64>(n));
        if (m == 0) {
            d = s;
            return d;
        }
        if (m >= len) {
            d.fill(type_default<T>());
            return d;
        }
        if (n > 0) {
            for (std::size_t i = m; i < len; ++i) {
                d[i] = s[i - m];
            }
            for (std::size_t i = 0; i < m; ++i) {
                d[i] = type_default<T>();
            }
        } else {
            for (std::size_t i = 0; i + m < len; ++i) {
                d[i] = s[i + m];
            }
            for (std::size_t i = len - m; i < len; ++i) {
                d[i] = type_default<T>();
            }
        }
        return d;
    }

    // 位移周期必须是整数：非 int 的算术常量（0.5 / 1L / 1u …）一律拒绝，不静默截断
    template<typename T, typename N,
             typename = std::enable_if_t<std::is_arithmetic_v<N> && !std::is_same_v<N, int>>>
    Vector<T> shift(const Vector<T> &, N) = delete;

    // 逐元素位移：n[i] 为 NaN 或越界时该位置填默认值
    template<typename T>
    inline Vector<T> shift(const Vector<T> &s, const Vector<DType> &n) {
        const std::size_t len = s.size();
        Vector<T> d = Vector<T>::from_shape({len});
        for (std::size_t i = 0; i < len; ++i) {
            const DType period = i < n.size() ? n[i] : nan();
            if (is_nan(period)) {
                d[i] = type_default<T>();
                continue;
            }
            const auto pos = static_cast<i64>(period);
            const i64 src = static_cast<i64>(i) - pos;
            if (src < 0 || src >= static_cast<i64>(len)) {
                d[i] = type_default<T>();
                continue;
            }
            d[i] = s[static_cast<std::size_t>(src)];
        }
        return d;
    }

}  // namespace num

//
// 条件选择：condition 为真取 x，否则取 y。三个入参按**最长**对齐，缺位用
// type_default<T>() 补齐；条件按「不为 0」判真，故 NaN 条件算真。


namespace num {

    template<typename T>
    inline Vector<T> where(const Vector<T> &condition, const Vector<T> &x, const Vector<T> &y) {
        std::size_t n = condition.size();
        if (x.size() > n) {
            n = x.size();
        }
        if (y.size() > n) {
            n = y.size();
        }
        const Vector<T> c = align(condition, type_default<T>(), n);
        const Vector<T> a = align(x, type_default<T>(), n);
        const Vector<T> b = align(y, type_default<T>(), n);

        Vector<T> d = Vector<T>::from_shape({n});
        for (std::size_t i = 0; i < n; ++i) {
            d[i] = (c[i] != T{0}) ? a[i] : b[i];
        }
        return d;
    }

}  // namespace num

//
// 一阶离散差分：diff(s, n)[i] = shift(s, n)[i] - s[i] = s[i-n] - s[i]。
//
// 方向是「前一格减当前格」，递增序列得到负值 —— 这是 Go 的口径，与 pandas 的
// diff（当前减前一）符号相反，不要按 pandas 的直觉改。
// 平移引入的越界位是默认值（浮点为 NaN），故这些位置的结果也是 NaN。


namespace num {

    template<typename T>
    inline Vector<T> diff(const Vector<T> &s, int n = 1) {
        Vector<T> d = shift(s, n);
        for (std::size_t i = 0; i < d.size(); ++i) {
            d[i] = static_cast<T>(d[i] - s[i]);
        }
        return d;
    }

}  // namespace num

#endif  // NUM_MANIPULATE_H
