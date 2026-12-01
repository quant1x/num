#pragma once
#ifndef NUM_MAXIMUM_H
#define NUM_MAXIMUM_H 1

// spec: maximum.go

#include <cstddef>

#include "num/manipulate.h"
#include "num/type.h"

//
// 两个序列横向取大：
// - 长度按**最长**的算，短的一侧用 type_default<T>() 补齐（浮点是 NaN）；
// - 遇 NaN 保持原值：只有 y[i] > x[i] 成立才覆盖，NaN 参与比较恒为 false。
//   这一点与 NumPy 的 maximum 不同（NumPy 传播 NaN），不要换成 xt::maximum。


namespace num {

    template<typename T>
    inline Vector<T> maximum(const Vector<T> &x, const Vector<T> &y) {
        const std::size_t n = x.size() > y.size() ? x.size() : y.size();
        Vector<T> d = align(x, type_default<T>(), n);
        const Vector<T> b = align(y, type_default<T>(), n);
        for (std::size_t i = 0; i < n; ++i) {
            if (b[i] > d[i]) {
                d[i] = b[i];
            }
        }
        return d;
    }

    template<typename T>
    inline Vector<T> maximum(const Vector<T> &x, T y) {
        Vector<T> d = x;
        for (std::size_t i = 0; i < d.size(); ++i) {
            if (y > d[i]) {
                d[i] = y;
            }
        }
        return d;
    }

}  // namespace num

//
// 最大值：空输入返回 0；NaN 参与比较恒为 false，故首个元素是 NaN 时结果就是 NaN。


namespace num {

    template<typename T>
    inline T max(const Vector<T> &x) {
        if (x.size() == 0) {
            return T{};
        }
        T m = x[0];
        for (std::size_t i = 1; i < x.size(); ++i) {
            if (x[i] > m) {
                m = x[i];
            }
        }
        return m;
    }

}  // namespace num

//
// 最大值下标：返回**首次**出现的下标（严格大于才更新）；空输入返回 0。
// NaN 参与比较恒为 false：首元素是 NaN 时下标停在 0，中间的 NaN 不会被选中。



namespace num {

    template<typename T>
    inline std::size_t argmax(const Vector<T> &x) {
        if (x.size() == 0) {
            return 0;
        }
        std::size_t idx = 0;
        T m = x[0];
        for (std::size_t i = 1; i < x.size(); ++i) {
            if (x[i] > m) {
                m = x[i];
                idx = i;
            }
        }
        return idx;
    }

}  // namespace num

#endif  // NUM_MAXIMUM_H
