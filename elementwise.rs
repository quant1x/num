//! 逐元素一元运算族（对应 Go 的 `elementwise.go`）。

use crate::float::Float;
use crate::support::at_or_nan;

/// abs 逐元素绝对值。
pub fn abs<T: Float>(x: &[T]) -> Vec<T> {
    x.iter().map(|value| value.abs()).collect()
}

/// sqrt 逐元素平方根。
pub fn sqrt<T: Float>(x: &[T]) -> Vec<T> {
    x.iter().map(|value| value.sqrt()).collect()
}

/// pow_integer 整数次幂。
pub fn pow_integer<T: Float>(x: &[T], n: i32) -> Vec<T> {
    x.iter().map(|value| value.powi(n)).collect()
}

/// pow_float 逐元素幂，按第一个操作数长度对齐。
pub fn pow_float<T: Float>(x: &[T], y: &[T]) -> Vec<T> {
    (0..x.len()).map(|i| x[i].powf(at_or_nan(y, i))).collect()
}

/// expm1 逐元素 `e^x - 1`。
pub fn expm1<T: Float>(x: &[T]) -> Vec<T> {
    x.iter().map(|value| value.exp_m1()).collect()
}

/// log1p 逐元素 `ln(1+x)`。
pub fn log1p<T: Float>(x: &[T]) -> Vec<T> {
    x.iter().map(|value| value.ln_1p()).collect()
}
