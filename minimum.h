#pragma once
#ifndef NUM_MINIMUM_H
#define NUM_MINIMUM_H 1

// spec: minimum.go

#include <cstddef>

#include "num/manipulate.h"
#include "num/type.h"

//
// 两个序列横向取小：长度按最长算、短的一侧用 type_default<T>() 补齐，
// 遇 NaN 保持原值（只有 y[i] < x[i] 成立才覆盖）。


namespace num {

    template<typename T>
    inline Vector<T> minimum(const Vector<T> &x, const Vector<T> &y) {
        const std::size_t n = x.size() > y.size() ? x.size() : y.size();
        Vector<T> d = align(x, type_default<T>(), n);
        const Vector<T> b = align(y, type_default<T>(), n);
        for (std::size_t i = 0; i < n; ++i) {
            if (b[i] < d[i]) {
                d[i] = b[i];
            }
        }
        return d;
    }

    template<typename T>
    inline Vector<T> minimum(const Vector<T> &x, T y) {
        Vector<T> d = x;
        for (std::size_t i = 0; i < d.size(); ++i) {
            if (y < d[i]) {
                d[i] = y;
            }
        }
        return d;
    }

}  // namespace num

//
// 最小值：空输入返回 0；NaN 参与比较恒为 false，故首个元素是 NaN 时结果就是 NaN。


namespace num {

    template<typename T>
    inline T min(const Vector<T> &x) {
        if (x.size() == 0) {
            return T{};
        }
        T m = x[0];
        for (std::size_t i = 1; i < x.size(); ++i) {
            if (x[i] < m) {
                m = x[i];
            }
        }
        return m;
    }

}  // namespace num

//
// 最小值下标：返回**首次**出现的下标（严格小于才更新）；空输入返回 0。
// NaN 参与比较恒为 false：首元素是 NaN 时下标停在 0，中间的 NaN 不会被选中。



namespace num {

    template<typename T>
    inline std::size_t argmin(const Vector<T> &x) {
        if (x.size() == 0) {
            return 0;
        }
        std::size_t idx = 0;
        T m = x[0];
        for (std::size_t i = 1; i < x.size(); ++i) {
            if (x[i] < m) {
                m = x[i];
                idx = i;
            }
        }
        return idx;
    }

}  // namespace num

#endif  // NUM_MINIMUM_H
