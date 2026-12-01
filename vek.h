#pragma once
#ifndef NUM_VEK_H
#define NUM_VEK_H 1

// spec: x32/vek.go Inv / x64/vek.go Inv

#include <algorithm>
#include <cmath>
#include <cstddef>
#include <vector>

#include "num/builtin.h"
#include "num/logic.h"
#include "num/construct.h"
#include "num/type.h"

namespace num {

    template<typename T>
    inline Vector<T> inv(const Vector<T> &x) {
        Vector<T> d = Vector<T>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = T{1} / x[i];
        }
        return d;
    }

}  // namespace num

namespace num {

    template<typename T>
    inline Vector<T> neg(const Vector<T> &x) {
        Vector<T> d = Vector<T>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = -x[i];
        }
        return d;
    }

}  // namespace num

namespace num {

    template<typename T>
    inline T norm(const Vector<T> &x) {
        return std::sqrt(xt::sum(x * x, xt::evaluation_strategy::immediate)());
    }

    template<typename T>
    inline T manhattan_norm(const Vector<T> &x) {
        return xt::sum(xt::abs(x), xt::evaluation_strategy::immediate)();
    }

}  // namespace num

//
// 三条都是「两条等长向量 → 一个标量」的归约，累加顺序照抄 Go 的 *_Go_F64：
// 顺序累加，不做分块 / 并行（CONTRIBUTING.md §5.6.3 的归约顺序敏感）。
// Go 对空输入 panic、长度不等 panic；C++ 侧空输入返回 0，长度不等抛 LengthMismatch。



namespace num {

    // 欧氏距离：先累加平方差再开方。
    template<typename T>
    inline T distance(const Vector<T> &x, const Vector<T> &y) {
        if (x.size() != y.size()) {
            throw LengthMismatch();
        }
        const auto delta = x - y;
        return std::sqrt(xt::sum(delta * delta, xt::evaluation_strategy::immediate)());
    }

    // 曼哈顿距离：逐元素绝对差之和。
    template<typename T>
    inline T manhattan_distance(const Vector<T> &x, const Vector<T> &y) {
        if (x.size() != y.size()) {
            throw LengthMismatch();
        }
        return xt::sum(xt::abs(x - y), xt::evaluation_strategy::immediate)();
    }

    // 余弦相似度：点积除以两条模长之积。
    template<typename T>
    inline T cosine_similarity(const Vector<T> &x, const Vector<T> &y) {
        if (x.size() != y.size()) {
            throw LengthMismatch();
        }
        const T dot = xt::sum(x * y, xt::evaluation_strategy::immediate)();
        const T norm_x = xt::sum(x * x, xt::evaluation_strategy::immediate)();
        const T norm_y = xt::sum(y * y, xt::evaluation_strategy::immediate)();
        return dot / std::sqrt(norm_x * norm_y);
    }

}  // namespace num

//
// 保留 mask 为真的元素，顺序不变；x 与 mask 长度必须一致。


namespace num {

    template<typename T>
    inline Vector<T> select(const Vector<T> &x, const Vector<bool> &mask) {
        if (x.size() != mask.size()) {
            throw LengthMismatch();
        }
        std::size_t n = 0;
        for (std::size_t i = 0; i < mask.size(); ++i) {
            if (mask[i]) {
                ++n;
            }
        }
        Vector<T> d = Vector<T>::from_shape({n});
        std::size_t j = 0;
        for (std::size_t i = 0; i < x.size(); ++i) {
            if (mask[i]) {
                d[j++] = x[i];
            }
        }
        return d;
    }

}  // namespace num

//
// 返回首个匹配下标，未命中返回 -1（与 Go 一致）。


namespace num {

    template<typename T>
    inline i64 find(const Vector<T> &x, T value) {
        for (std::size_t i = 0; i < x.size(); ++i) {
            if (x[i] == value) {
                return static_cast<i64>(i);
            }
        }
        return -1;
    }

}  // namespace num

//
// 按下标取值；越界抛 RangeError（Go 是下标越界 panic）。


namespace num {

    template<typename T>
    inline Vector<T> gather(const Vector<T> &x, const Vector<i64> &index) {
        Vector<T> d = Vector<T>::from_shape({index.size()});
        for (std::size_t i = 0; i < index.size(); ++i) {
            const i64 position = index[i];
            if (position < 0 || static_cast<std::size_t>(position) >= x.size()) {
                throw RangeError();
            }
            d[i] = x[static_cast<std::size_t>(position)];
        }
        return d;
    }

}  // namespace num

//
// 在长度为 size 的零序列上按下标写入；x 与 idx 长度必须一致，越界抛 RangeError。


namespace num {

    template<typename T>
    inline Vector<T> scatter(const Vector<T> &x, const Vector<i64> &index, std::size_t size) {
        if (x.size() != index.size()) {
            throw LengthMismatch();
        }
        Vector<T> d = repeat(T{0}, size);
        for (std::size_t i = 0; i < index.size(); ++i) {
            const i64 position = index[i];
            if (position < 0 || static_cast<std::size_t>(position) >= size) {
                throw RangeError();
            }
            d[static_cast<std::size_t>(position)] = x[i];
        }
        return d;
    }

}  // namespace num

namespace num {

    template<typename T>
    inline T prod(const Vector<T> &x) {
        T value = T{1};
        for (std::size_t i = 0; i < x.size(); ++i) {
            value *= x[i];
        }
        return value;
    }

}  // namespace num

namespace num {

    template<typename T>
    inline Vector<T> cumprod(const Vector<T> &x) {
        Vector<T> d = Vector<T>::from_shape({x.size()});
        T total = T{1};
        for (std::size_t i = 0; i < x.size(); ++i) {
            total *= x[i];
            d[i] = total;
        }
        return d;
    }

}  // namespace num

//
// 线性插值：位置为 (n-1)*q，q 截断到 [0,1]；空输入抛 EmptyInput。



namespace num {

    template<typename T>
    inline T quantile(const Vector<T> &x, f64 q) {
        if (x.size() == 0) {
            throw EmptyInput();
        }
        if (x.size() == 1) {
            return x[0];
        }
        if (q < 0.0) {
            q = 0.0;
        }
        if (q > 1.0) {
            q = 1.0;
        }
        std::vector<T> sorted(x.begin(), x.end());
        std::sort(sorted.begin(), sorted.end());
        const f64 position = static_cast<f64>(sorted.size() - 1) * q;
        const std::size_t lower = static_cast<std::size_t>(position);
        const std::size_t upper = static_cast<std::size_t>(std::ceil(position));
        if (lower == upper) {
            return sorted[lower];
        }
        const f64 weight = position - static_cast<f64>(lower);
        return sorted[lower] + static_cast<T>((sorted[upper] - sorted[lower]) * weight);
    }

}  // namespace num

//
// round 为半数远离零（std::round），不是银行家舍入。



namespace num {

    template<typename T>
    inline Vector<T> ceil(const Vector<T> &x) {
        Vector<T> d = Vector<T>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = std::ceil(x[i]);
        }
        return d;
    }

    template<typename T>
    inline Vector<T> floor(const Vector<T> &x) {
        Vector<T> d = Vector<T>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = std::floor(x[i]);
        }
        return d;
    }

    template<typename T>
    inline Vector<T> round(const Vector<T> &x) {
        Vector<T> d = Vector<T>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = std::round(x[i]);
        }
        return d;
    }

}  // namespace num

//
// Go 侧目前只有 x32 入口；C++ 模板同时覆盖 f32 / f64，是同语义的两条宽度。



namespace num {

    template<typename T>
    inline Vector<T> sin(const Vector<T> &x) {
        Vector<T> d = Vector<T>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = std::sin(x[i]);
        }
        return d;
    }

    template<typename T>
    inline Vector<T> cos(const Vector<T> &x) {
        Vector<T> d = Vector<T>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            d[i] = std::cos(x[i]);
        }
        return d;
    }

    // 同时写正弦与余弦：两个输出都与输入等长，结果与分别调 sin / cos 一致。
    template<typename T>
    inline void sincos(const Vector<T> &x, Vector<T> &sin_out, Vector<T> &cos_out) {
        sin_out = Vector<T>::from_shape({x.size()});
        cos_out = Vector<T>::from_shape({x.size()});
        for (std::size_t i = 0; i < x.size(); ++i) {
            sin_out[i] = std::sin(x[i]);
            cos_out[i] = std::cos(x[i]);
        }
    }

}  // namespace num

//
// 两个 4×4 行主序矩阵相乘；输入长度必须为 16。


namespace num {

    template<typename T>
    inline Vector<T> mat4mul(const Vector<T> &x, const Vector<T> &y) {
        if (x.size() != 16 || y.size() != 16) {
            throw LengthMismatch();
        }
        Vector<T> d = Vector<T>::from_shape({16});
        for (std::size_t row = 0; row < 4; ++row) {
            for (std::size_t col = 0; col < 4; ++col) {
                T value = T{0};
                for (std::size_t k = 0; k < 4; ++k) {
                    value += x[row * 4 + k] * y[k * 4 + col];
                }
                d[row * 4 + col] = value;
            }
        }
        return d;
    }

}  // namespace num

//
// 全部为 false 时返回 true；空输入为 true。


namespace num {

    template<typename T>
    inline bool none(const Vector<T> &x) {
        return !any(x);
    }

}  // namespace num

#endif  // NUM_VEK_H
