#pragma once
#ifndef NUM_CONSTRUCT_H
#define NUM_CONSTRUCT_H 1

// spec: repeat.go

#include "builtin.h"
#include "type.h"

//
// 重复构造：把标量 a 铺成 n 个元素的向量。n < 1 返回空向量（Go 同口径）。


namespace num {

    // 构造长度 n、元素全为 a 的向量
    template<typename T>
    inline Vector<T> repeat(T a, std::size_t n) {
        if (n < 1) {
            return Vector<T>::from_shape({0});
        }
        Vector<T> d = Vector<T>::from_shape({n});
        d.fill(a);
        return d;
    }

    // 把前 n 个元素写成 a（其余不动），等价 Go RepeatInto
    template<typename T>
    inline void repeat_into(Vector<T> &s, T a, std::size_t n) {
        const std::size_t m = n < s.size() ? n : s.size();
        for (std::size_t i = 0; i < m; ++i) {
            s[i] = a;
        }
    }

}  // namespace num

//
// 给定长度、元素全为 0 的向量。


namespace num {

    template<typename T>
    inline Vector<T> zeros(std::size_t shape) { return repeat(T{0}, shape); }

}  // namespace num

//
// 与 zeros.h 的不对称来自 Go：Zeros 取长度（shape），Ones 取一个样本向量，
// 返回**同样长度**、元素全为 1 的新向量。


namespace num {

    template<typename T>
    inline Vector<T> ones(const Vector<T> &v) { return repeat(T{1}, v.size()); }

}  // namespace num

//
// 等差序列：arange（起止步长）/ linspace（起止个数）/ range（0..n-1）。
// 步长为 0 时 arange 无解，抛 RangeError（Go 侧同等输入是死循环，属缺陷，不复制）。


namespace num {

    // [start, end) 上按 step 等距取值；step 全为正值时取 v < end，负值时取 v > end
    template<typename T>
    inline Vector<T> arange(T start, T end, T step = T{1}) {
        if (step == T{0}) {
            throw RangeError();
        }
        const bool forward = step > T{0};
        std::size_t n = 0;
        for (T v = start; forward ? v < end : v > end; v += step) {
            ++n;
        }
        Vector<T> d = Vector<T>::from_shape({n});
        std::size_t i = 0;
        for (T v = start; i < n; v += step, ++i) {
            d[i] = v;
        }
        return d;
    }

    // [start, end] 上 n 个等距点；endpoint 为 false 时不含 end
    template<typename T>
    inline Vector<T> linspace(T start, T end, std::size_t n, bool endpoint = true) {
        if (n == 0) {
            return Vector<T>::from_shape({0});
        }
        if (n == 1) {
            Vector<T> one = Vector<T>::from_shape({1});
            one[0] = start;
            return one;
        }
        const std::size_t num = endpoint ? n - 1 : n;
        const T step = (end - start) / static_cast<T>(num);
        Vector<T> d = Vector<T>::from_shape({n});
        for (std::size_t i = 0; i < n; ++i) {
            d[i] = start + static_cast<T>(i) * step;
        }
        return d;
    }

    // 0, 1, ..., n-1
    template<typename E>
    inline Vector<E> range(std::size_t n) {
        Vector<E> d = Vector<E>::from_shape({n});
        for (std::size_t i = 0; i < n; ++i) {
            d[i] = static_cast<E>(i);
        }
        return d;
    }


    // 浮点区间：a, a+1, ..., < b（x32/x64 的 Range(a, b)）
    template<typename T>
    inline Vector<T> range(T a, T b) {
        return arange(a, b, T{1});
    }

}  // namespace num

#endif  // NUM_CONSTRUCT_H
