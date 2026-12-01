#pragma once
#ifndef NUM_ARITHMETICS_H
#define NUM_ARITHMETICS_H 1

// spec: arithmetics.go

#include "num/manipulate.h"
#include "num/construct.h"
#include "num/type.h"

//
// Go 的 arithmetics.go 是"按运行时类型分派到 x32 / x64 / 包内回退"的那一层，
// C++ 用模板在编译期完成同一件事，故本文件只保留二元算子共用的**操作数对齐**：
// 第二操作数按第一个操作数的长度对齐 —— 标量广播，向量比目标短则用默认值补齐、
// 长则截断（与 Go AnyToSlice(y, len(x)) 同口径）。


namespace num {

    // 向量操作数对齐到长度 n
    template<typename T>
    inline Vector<T> binary_operand(const Vector<T> &y, std::size_t n) {
        return align(y, type_default<T>(), n);
    }

    // 标量操作数广播成长度 n
    template<typename T>
    inline Vector<T> binary_operand(T y, std::size_t n) { return repeat(y, n); }

}  // namespace num

//
// 逐元素加：结果长度与第一个操作数相同；第二个操作数可以是标量或向量。


namespace num {

    template<typename T>
    inline Vector<T> add(const Vector<T> &x, const Vector<T> &y) {
        Vector<T> d = x + binary_operand(y, x.size());
        return d;
    }

    template<typename T>
    inline Vector<T> add(const Vector<T> &x, T y) {
        Vector<T> d = x + y;
        return d;
    }

    template<typename T>
    inline void add_inplace(Vector<T> &x, const Vector<T> &y) {
        x += binary_operand(y, x.size());
    }

    template<typename T>
    inline void add_inplace(Vector<T> &x, T y) {
        x += y;
    }

}  // namespace num

//
// 逐元素除。除零按 IEEE 走（±Inf / NaN），不抛异常 —— 与 Go 的浮点除零一致。


namespace num {

    template<typename T>
    inline Vector<T> div(const Vector<T> &x, const Vector<T> &y) {
        Vector<T> d = x / binary_operand(y, x.size());
        return d;
    }

    template<typename T>
    inline Vector<T> div(const Vector<T> &x, T y) {
        Vector<T> d = x / y;
        return d;
    }

    template<typename T>
    inline void div_inplace(Vector<T> &x, const Vector<T> &y) {
        x /= binary_operand(y, x.size());
    }

    template<typename T>
    inline void div_inplace(Vector<T> &x, T y) {
        x /= y;
    }

}  // namespace num

//
// 逐元素乘。


namespace num {

    template<typename T>
    inline Vector<T> mul(const Vector<T> &x, const Vector<T> &y) {
        Vector<T> d = x * binary_operand(y, x.size());
        return d;
    }

    template<typename T>
    inline Vector<T> mul(const Vector<T> &x, T y) {
        Vector<T> d = x * y;
        return d;
    }

    template<typename T>
    inline void mul_inplace(Vector<T> &x, const Vector<T> &y) {
        x *= binary_operand(y, x.size());
    }

    template<typename T>
    inline void mul_inplace(Vector<T> &x, T y) {
        x *= y;
    }

}  // namespace num

//
// 逐元素减 z = x - y；sub_inplace 为原地形态（Go SubInplace）。


namespace num {

    template<typename T>
    inline Vector<T> sub(const Vector<T> &x, const Vector<T> &y) {
        Vector<T> d = x - binary_operand(y, x.size());
        return d;
    }

    template<typename T>
    inline Vector<T> sub(const Vector<T> &x, T y) {
        Vector<T> d = x - y;
        return d;
    }

    template<typename T>
    inline void sub_inplace(Vector<T> &x, const Vector<T> &y) {
        x -= binary_operand(y, x.size());
    }

    template<typename T>
    inline void sub_inplace(Vector<T> &x, T y) {
        x -= y;
    }

}  // namespace num

#endif  // NUM_ARITHMETICS_H
