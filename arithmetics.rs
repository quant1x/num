//! 四则运算族（对应 Go 的 `arithmetics.go`）。

use crate::float::Float;
use crate::simd::BinOp;

/// 逐元素二元运算：整块走向量内核（AVX2 / NEON），尾部按第一个操作数长度补齐。
///
/// 第二个操作数更短时缺位按 NaN 参与（Go 的 `AnyToSlice` 补默认值同口径），
/// 因此缺口位置的结果恒为 NaN，输出缓冲先按 NaN 预置即可。
fn binary<T: Float>(op: BinOp, x: &[T], y: &[T]) -> Vec<T> {
    let mut out = vec![T::nan(); x.len()];
    T::simd_bin(op, x, y, &mut out);
    out
}

/// add 逐元素加：按第一个操作数长度对齐，第二个短补默认值（NaN）。
pub fn add<T: Float>(x: &[T], y: &[T]) -> Vec<T> {
    binary(BinOp::Add, x, y)
}

/// sub 逐元素减，长度口径同 add。
pub fn sub<T: Float>(x: &[T], y: &[T]) -> Vec<T> {
    binary(BinOp::Sub, x, y)
}

/// mul 逐元素乘，长度口径同 add。
pub fn mul<T: Float>(x: &[T], y: &[T]) -> Vec<T> {
    binary(BinOp::Mul, x, y)
}

/// div 逐元素除，长度口径同 add。
pub fn div<T: Float>(x: &[T], y: &[T]) -> Vec<T> {
    binary(BinOp::Div, x, y)
}
