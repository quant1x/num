//! 线代与点积族（对应 Go 的 `matrix.go`）。

use crate::float::Float;

/// concat1d 把三条等长序列逐元素拼成 n×3 矩阵（列式，不是按行）。
pub fn concat1d<T: Copy>(a: &[T], b: &[T], c: &[T]) -> Vec<Vec<T>> {
    (0..a.len()).map(|i| vec![a[i], b[i], c[i]]).collect()
}

/// transpose2d 二维转置。
pub fn transpose2d<T: Copy>(x: &[Vec<T>]) -> Vec<Vec<T>> {
    let rows = x.len();
    if rows == 0 {
        return Vec::new();
    }
    let cols = x[0].len();
    let mut out = vec![Vec::with_capacity(rows); cols];
    for row in x {
        for (j, value) in row.iter().take(cols).enumerate() {
            out[j].push(*value);
        }
    }
    out
}

/// inverse 2×2 及以上方阵求逆；与 Go 一致，不做主元搜索。
pub fn inverse(a: &[Vec<f64>]) -> Vec<Vec<f64>> {
    let n = a.len();
    assert!(n > 0, "空矩阵");
    assert!(a.iter().all(|row| row.len() == n), "不是方阵");
    let mut aug = vec![vec![0.0; 2 * n]; n];
    for i in 0..n {
        for j in 0..n {
            aug[i][j] = a[i][j];
        }
        aug[i][n + i] = 1.0;
    }
    for col in 0..n {
        let pivot = aug[col][col];
        for value in aug[col].iter_mut() {
            *value /= pivot;
        }
        let pivot_row = aug[col].clone();
        for (row, values) in aug.iter_mut().enumerate() {
            if row == col {
                continue;
            }
            let factor = values[col];
            if factor == 0.0 {
                continue;
            }
            for (dst, src) in values.iter_mut().zip(pivot_row.iter()) {
                *dst -= factor * *src;
            }
        }
    }
    aug.iter().map(|row| row[n..].to_vec()).collect()
}

/// dot1d 一维点积，按第一个操作数长度对齐。
pub fn dot1d<T: Float>(x: &[T], y: &[T]) -> T {
    if x.len() == y.len() {
        return T::simd_dot(x, y);
    }
    // 长度不一致时按 Go 的补位口径逐元素算：缺位是 NaN，结果必然传播为 NaN。
    let mut total = T::zero();
    for (i, value) in x.iter().enumerate() {
        total += *value * y.get(i).copied().unwrap_or_else(T::nan);
    }
    total
}

/// dot2d 矩阵乘：`a` 的列数必须等于 `b` 的行数。
pub fn dot2d(a: &[Vec<f64>], b: &[Vec<f64>]) -> Vec<Vec<f64>> {
    assert!(!a.is_empty() && !b.is_empty(), "空矩阵");
    assert_eq!(a[0].len(), b.len(), "矩阵维度不匹配");
    let rows = a.len();
    let inner = b.len();
    let cols = b[0].len();
    let mut out = vec![vec![0.0; cols]; rows];
    for i in 0..rows {
        for k in 0..inner {
            let value = a[i][k];
            for j in 0..cols {
                out[i][j] += value * b[k][j];
            }
        }
    }
    out
}

/// dot2d1 矩阵乘向量。
pub fn dot2d1(a: &[Vec<f64>], v: &[f64]) -> Vec<f64> {
    assert!(!a.is_empty(), "空矩阵");
    assert_eq!(a[0].len(), v.len(), "矩阵与向量维度不匹配");
    a.iter()
        .map(|row| row.iter().zip(v.iter()).map(|(x, y)| x * y).sum())
        .collect()
}
