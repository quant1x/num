//! 归约与统计族（对应 Go 的 `aggregates.go`）。

use crate::float::Float;

/// sum 求和。
pub fn sum<T: Float>(x: &[T]) -> T {
    T::simd_sum(x)
}

/// cumsum 前缀和。
pub fn cumsum<T: Float>(x: &[T]) -> Vec<T> {
    let mut out = Vec::with_capacity(x.len());
    let mut total = T::zero();
    for value in x {
        total += *value;
        out.push(total);
    }
    out
}

/// mean 均值；空输入返回 NaN。
pub fn mean<T: Float>(x: &[T]) -> T {
    if x.is_empty() {
        return T::nan();
    }
    sum(x) / T::from_f64(x.len() as f64)
}

/// median 先排序再取中位数：空输入 NaN、单元素返回其本身、偶数位取中间两值平均、
/// 任一 NaN 传播。
pub fn median<T: Float>(x: &[T]) -> T {
    if x.is_empty() {
        return T::nan();
    }
    if x.iter().any(|value| value.is_nan()) {
        return T::nan();
    }
    let mut ordered = x.to_vec();
    ordered.sort_unstable_by(|left, right| left.partial_cmp(right).expect("NaN 已在上方拦截"));
    let n = ordered.len();
    if n.is_multiple_of(2) {
        let i = n / 2;
        return (ordered[i - 1] + ordered[i]) / T::from_f64(2.0);
    }
    ordered[n / 2]
}

/// std 总体标准差；空输入返回类型默认值。
pub fn std<T: Float>(x: &[T]) -> T {
    if x.is_empty() {
        return T::nan();
    }
    variance(x).sqrt()
}

/// count 统计非零元素。
pub fn count<T: Float>(x: &[T]) -> usize {
    x.iter().filter(|value| **value != T::zero()).count()
}

/// count_true 统计布尔序列中 true 的个数。
pub fn count_true(x: &[bool]) -> usize {
    x.iter().filter(|value| **value).count()
}

/// variance 总体方差（ddof=0）；空输入返回 0（与 Go 一致）。
pub fn variance<T: Float>(x: &[T]) -> T {
    if x.is_empty() {
        return T::zero();
    }
    let average = mean(x);
    let mut total = T::zero();
    for value in x {
        let delta = *value - average;
        total += delta * delta;
    }
    total / T::from_f64(x.len() as f64)
}

/// covariance 总体协方差（ddof=0）；长度不等或为空返回 0。
pub fn covariance(x: &[f64], y: &[f64]) -> f64 {
    if x.len() != y.len() || x.is_empty() {
        return 0.0;
    }
    let mean_x = mean(x);
    let mean_y = mean(y);
    let mut total = 0.0;
    for (left, right) in x.iter().zip(y.iter()) {
        total += (left - mean_x) * (right - mean_y);
    }
    total / x.len() as f64
}
