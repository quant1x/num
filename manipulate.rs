//! 数组变形族（对应 Go 的 `manipulate.go`）。

use crate::float::Float;
use crate::support::{at_or_false, at_or_nan};

/// align 补默认值到 n：超长截断、不足补 value。
pub fn align<T: Float>(x: &[T], value: T, n: usize) -> Vec<T> {
    if x.len() == n {
        return x.to_vec();
    }
    if x.len() > n {
        return x[..n].to_vec();
    }
    let mut out = vec![value; n];
    out[..x.len()].copy_from_slice(x);
    out
}

/// shape 返回 (行, 列)；一维时列数为 0。
pub fn shape<T>(x: &[T]) -> (usize, usize) {
    (x.len(), 0)
}

/// shape_2d 返回二维矩阵的 (行, 列)。
pub fn shape_2d<T>(x: &[Vec<T>]) -> (usize, usize) {
    (x.len(), x.first().map_or(0, Vec::len))
}

/// shift 索引平移：n > 0 向右、n < 0 向左，越界位填默认值。
pub fn shift<T: Float>(x: &[T], n: i64) -> Vec<T> {
    let length = x.len();
    let mut out = vec![T::nan(); length];
    if n == 0 {
        return x.to_vec();
    }
    let offset = n.unsigned_abs() as usize;
    if offset >= length {
        return out;
    }
    if n > 0 {
        out[offset..].copy_from_slice(&x[..length - offset]);
    } else {
        out[..length - offset].copy_from_slice(&x[offset..]);
    }
    out
}

/// where_select 条件为真取 x，否则取 y；按最长对齐，缺位为默认值（NaN）。
pub fn where_select<T: Float>(condition: &[bool], x: &[T], y: &[T]) -> Vec<T> {
    let size = condition.len().max(x.len()).max(y.len());
    (0..size)
        .map(|i| {
            if at_or_false(condition, i) {
                at_or_nan(x, i)
            } else {
                at_or_nan(y, i)
            }
        })
        .collect()
}

/// diff 一阶离散差分：方向为 `s[i-n] - s[i]`（与 pandas 相反）。
pub fn diff<T: Float>(x: &[T], n: i64) -> Vec<T> {
    let shifted = shift(x, n);
    shifted
        .iter()
        .zip(x.iter())
        .map(|(left, right)| *left - *right)
        .collect()
}
