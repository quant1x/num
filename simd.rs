//! SIMD 加速层：amd64 走 AVX2 + FMA、arm64 走 NEON，其余平台回落标量。
//!
//! 与 Go 的同名内核同口径：向量段只处理整块（f64 每块 4 个、f32 每块 8 个），
//! 不满一块的尾部由同一函数按标量补齐；归约是**分块**累加，不是逐元素顺序累加，
//! 与 `Sum_AVX2` 的累加顺序一致（CONTRIBUTING §5.6.3）。

use crate::float::Float;

/// 元素级二元运算的种类。
#[derive(Clone, Copy, PartialEq, Eq)]
pub enum BinOp {
    Add,
    Sub,
    Mul,
    Div,
}

/// 归约的种类：都是「两条等长序列 → 一个标量」。
#[derive(Clone, Copy, PartialEq, Eq)]
pub enum ReduceOp {
    /// 点积 `Σ x[i] * y[i]`
    Dot,
    /// 平方差和 `Σ (x[i] - y[i])^2`
    SqDist,
    /// 绝对差之和 `Σ |x[i] - y[i]|`
    AbsDiff,
    /// 绝对值之和 `Σ |x[i]|`（只看 x 一侧）
    AbsSum,
}

/// 标量版本：向量段之下的尾部与无 SIMD 平台共用。
#[inline]
fn scalar<T: Float>(op: BinOp, a: T, b: T) -> T {
    match op {
        BinOp::Add => a + b,
        BinOp::Sub => a - b,
        BinOp::Mul => a * b,
        BinOp::Div => a / b,
    }
}

/// 归约的标量版本，尾部与无 SIMD 平台共用。
#[inline]
fn scalar_reduce<T: Float>(op: ReduceOp, a: T, b: T) -> T {
    match op {
        ReduceOp::Dot => a * b,
        ReduceOp::SqDist => (a - b) * (a - b),
        ReduceOp::AbsDiff => (a - b).abs(),
        ReduceOp::AbsSum => a.abs(),
    }
}

/// `out[i] = x[i] op y[i]`，长度取三者最小值。
pub fn bin_f64(op: BinOp, x: &[f64], y: &[f64], out: &mut [f64]) {
    let n = x.len().min(y.len()).min(out.len());
    arch::bin_f64(op, x, y, out, n);
}

/// f32 版，口径同 `bin_f64`。
pub fn bin_f32(op: BinOp, x: &[f32], y: &[f32], out: &mut [f32]) {
    let n = x.len().min(y.len()).min(out.len());
    arch::bin_f32(op, x, y, out, n);
}

/// f64 求和。
pub fn sum_f64(x: &[f64]) -> f64 {
    arch::sum_f64(x)
}

/// f32 求和。
pub fn sum_f32(x: &[f32]) -> f32 {
    arch::sum_f32(x)
}

/// f64 归约，长度取两者最小值。
pub fn reduce_f64(op: ReduceOp, x: &[f64], y: &[f64]) -> f64 {
    arch::reduce_f64(op, x, y, x.len().min(y.len()))
}

/// f32 归约，口径同 `reduce_f64`。
pub fn reduce_f32(op: ReduceOp, x: &[f32], y: &[f32]) -> f32 {
    arch::reduce_f32(op, x, y, x.len().min(y.len()))
}

#[cfg(target_arch = "x86_64")]
mod arch {
    use super::{BinOp, ReduceOp, scalar, scalar_reduce};
    use std::arch::x86_64::*;

    /// AVX2 是否可用；不可用时全部走标量路径（与 Go 的 `UseAVX2` 同语义）。
    pub fn supported() -> bool {
        std::is_x86_feature_detected!("avx2") && std::is_x86_feature_detected!("fma")
    }

    #[inline]
    pub fn bin_f64(op: BinOp, x: &[f64], y: &[f64], out: &mut [f64], n: usize) {
        if supported() {
            // SAFETY: 进入前已确认 AVX2/FMA 可用，长度取自三个切片的最小值。
            unsafe { avx2_bin_f64(op, x.as_ptr(), y.as_ptr(), out.as_mut_ptr(), n) };
            return;
        }
        for i in 0..n {
            out[i] = scalar(op, x[i], y[i]);
        }
    }

    #[inline]
    pub fn bin_f32(op: BinOp, x: &[f32], y: &[f32], out: &mut [f32], n: usize) {
        if supported() {
            // SAFETY: 同上。
            unsafe { avx2_bin_f32(op, x.as_ptr(), y.as_ptr(), out.as_mut_ptr(), n) };
            return;
        }
        for i in 0..n {
            out[i] = scalar(op, x[i], y[i]);
        }
    }

    #[target_feature(enable = "avx2,fma")]
    unsafe fn avx2_bin_f64(op: BinOp, x: *const f64, y: *const f64, out: *mut f64, n: usize) {
        unsafe {
            let mut i = 0;
            while i + 4 <= n {
                let a = _mm256_loadu_pd(x.add(i));
                let b = _mm256_loadu_pd(y.add(i));
                let r = match op {
                    BinOp::Add => _mm256_add_pd(a, b),
                    BinOp::Sub => _mm256_sub_pd(a, b),
                    BinOp::Mul => _mm256_mul_pd(a, b),
                    BinOp::Div => _mm256_div_pd(a, b),
                };
                _mm256_storeu_pd(out.add(i), r);
                i += 4;
            }
            while i < n {
                *out.add(i) = scalar(op, *x.add(i), *y.add(i));
                i += 1;
            }
        }
    }

    #[target_feature(enable = "avx2,fma")]
    unsafe fn avx2_bin_f32(op: BinOp, x: *const f32, y: *const f32, out: *mut f32, n: usize) {
        unsafe {
            let mut i = 0;
            while i + 8 <= n {
                let a = _mm256_loadu_ps(x.add(i));
                let b = _mm256_loadu_ps(y.add(i));
                let r = match op {
                    BinOp::Add => _mm256_add_ps(a, b),
                    BinOp::Sub => _mm256_sub_ps(a, b),
                    BinOp::Mul => _mm256_mul_ps(a, b),
                    BinOp::Div => _mm256_div_ps(a, b),
                };
                _mm256_storeu_ps(out.add(i), r);
                i += 8;
            }
            while i < n {
                *out.add(i) = scalar(op, *x.add(i), *y.add(i));
                i += 1;
            }
        }
    }

    pub fn sum_f64(x: &[f64]) -> f64 {
        if supported() {
            // SAFETY: 已确认 AVX2 可用；只读输入。
            return unsafe { avx2_sum_f64(x.as_ptr(), x.len()) };
        }
        x.iter().fold(0.0, |acc, value| acc + *value)
    }

    pub fn sum_f32(x: &[f32]) -> f32 {
        if supported() {
            // SAFETY: 同上。
            return unsafe { avx2_sum_f32(x.as_ptr(), x.len()) };
        }
        x.iter().fold(0.0, |acc, value| acc + *value)
    }

    #[target_feature(enable = "avx2,fma")]
    unsafe fn avx2_sum_f64(x: *const f64, n: usize) -> f64 {
        unsafe {
            let mut acc = _mm256_setzero_pd();
            let mut i = 0;
            while i + 4 <= n {
                acc = _mm256_add_pd(acc, _mm256_loadu_pd(x.add(i)));
                i += 4;
            }
            let hi = _mm256_extractf128_pd(acc, 1);
            let lo = _mm256_castpd256_pd128(acc);
            let pair = _mm_add_pd(hi, lo);
            let pair = _mm_hadd_pd(pair, pair);
            let mut total = _mm_cvtsd_f64(pair);
            while i < n {
                total += *x.add(i);
                i += 1;
            }
            total
        }
    }

    #[target_feature(enable = "avx2,fma")]
    unsafe fn avx2_sum_f32(x: *const f32, n: usize) -> f32 {
        unsafe {
            let mut acc = _mm256_setzero_ps();
            let mut i = 0;
            while i + 8 <= n {
                acc = _mm256_add_ps(acc, _mm256_loadu_ps(x.add(i)));
                i += 8;
            }
            let hi = _mm256_extractf128_ps(acc, 1);
            let lo = _mm256_castps256_ps128(acc);
            let quad = _mm_add_ps(hi, lo);
            let quad = _mm_hadd_ps(quad, quad);
            let quad = _mm_hadd_ps(quad, quad);
            let mut total = _mm_cvtss_f32(quad);
            while i < n {
                total += *x.add(i);
                i += 1;
            }
            total
        }
    }

    pub fn reduce_f64(op: ReduceOp, x: &[f64], y: &[f64], n: usize) -> f64 {
        if supported() {
            // SAFETY: 已确认 AVX2/FMA 可用；长度取两者最小值。
            return unsafe { avx2_reduce_f64(op, x.as_ptr(), y.as_ptr(), n) };
        }
        let mut total = 0.0;
        for i in 0..n {
            total += scalar_reduce(op, x[i], y[i]);
        }
        total
    }

    pub fn reduce_f32(op: ReduceOp, x: &[f32], y: &[f32], n: usize) -> f32 {
        if supported() {
            // SAFETY: 同上。
            return unsafe { avx2_reduce_f32(op, x.as_ptr(), y.as_ptr(), n) };
        }
        let mut total = 0.0;
        for i in 0..n {
            total += scalar_reduce(op, x[i], y[i]);
        }
        total
    }

    #[target_feature(enable = "avx2,fma")]
    unsafe fn avx2_reduce_f64(op: ReduceOp, x: *const f64, y: *const f64, n: usize) -> f64 {
        unsafe {
            let sign = _mm256_set1_pd(-0.0);
            let mut acc = _mm256_setzero_pd();
            let mut i = 0;
            while i + 4 <= n {
                let a = _mm256_loadu_pd(x.add(i));
                let b = _mm256_loadu_pd(y.add(i));
                let term = match op {
                    ReduceOp::Dot => _mm256_mul_pd(a, b),
                    ReduceOp::SqDist => {
                        let d = _mm256_sub_pd(a, b);
                        _mm256_mul_pd(d, d)
                    }
                    ReduceOp::AbsDiff => _mm256_andnot_pd(sign, _mm256_sub_pd(a, b)),
                    ReduceOp::AbsSum => _mm256_andnot_pd(sign, a),
                };
                acc = _mm256_add_pd(acc, term);
                i += 4;
            }
            let hi = _mm256_extractf128_pd(acc, 1);
            let lo = _mm256_castpd256_pd128(acc);
            let pair = _mm_add_pd(hi, lo);
            let pair = _mm_hadd_pd(pair, pair);
            let mut total = _mm_cvtsd_f64(pair);
            while i < n {
                total += scalar_reduce(op, *x.add(i), *y.add(i));
                i += 1;
            }
            total
        }
    }

    #[target_feature(enable = "avx2,fma")]
    unsafe fn avx2_reduce_f32(op: ReduceOp, x: *const f32, y: *const f32, n: usize) -> f32 {
        unsafe {
            let sign = _mm256_set1_ps(-0.0);
            let mut acc = _mm256_setzero_ps();
            let mut i = 0;
            while i + 8 <= n {
                let a = _mm256_loadu_ps(x.add(i));
                let b = _mm256_loadu_ps(y.add(i));
                let term = match op {
                    ReduceOp::Dot => _mm256_mul_ps(a, b),
                    ReduceOp::SqDist => {
                        let d = _mm256_sub_ps(a, b);
                        _mm256_mul_ps(d, d)
                    }
                    ReduceOp::AbsDiff => _mm256_andnot_ps(sign, _mm256_sub_ps(a, b)),
                    ReduceOp::AbsSum => _mm256_andnot_ps(sign, a),
                };
                acc = _mm256_add_ps(acc, term);
                i += 8;
            }
            let hi = _mm256_extractf128_ps(acc, 1);
            let lo = _mm256_castps256_ps128(acc);
            let quad = _mm_add_ps(hi, lo);
            let quad = _mm_hadd_ps(quad, quad);
            let quad = _mm_hadd_ps(quad, quad);
            let mut total = _mm_cvtss_f32(quad);
            while i < n {
                total += scalar_reduce(op, *x.add(i), *y.add(i));
                i += 1;
            }
            total
        }
    }
}

#[cfg(target_arch = "aarch64")]
mod arch {
    use super::{BinOp, ReduceOp, scalar, scalar_reduce};
    use std::arch::aarch64::*;

    /// NEON 是 arm64 的必备指令集，无需运行期探测。
    pub fn supported() -> bool {
        true
    }

    #[inline]
    pub fn bin_f64(op: BinOp, x: &[f64], y: &[f64], out: &mut [f64], n: usize) {
        // SAFETY: NEON 是 aarch64 基线指令集，长度取自三个切片的最小值。
        unsafe { neon_bin_f64(op, x.as_ptr(), y.as_ptr(), out.as_mut_ptr(), n) };
    }

    #[inline]
    pub fn bin_f32(op: BinOp, x: &[f32], y: &[f32], out: &mut [f32], n: usize) {
        // SAFETY: 同上。
        unsafe { neon_bin_f32(op, x.as_ptr(), y.as_ptr(), out.as_mut_ptr(), n) };
    }

    unsafe fn neon_bin_f64(op: BinOp, x: *const f64, y: *const f64, out: *mut f64, n: usize) {
        unsafe {
            let mut i = 0;
            while i + 2 <= n {
                let a = vld1q_f64(x.add(i));
                let b = vld1q_f64(y.add(i));
                let r = match op {
                    BinOp::Add => vaddq_f64(a, b),
                    BinOp::Sub => vsubq_f64(a, b),
                    BinOp::Mul => vmulq_f64(a, b),
                    BinOp::Div => vdivq_f64(a, b),
                };
                vst1q_f64(out.add(i), r);
                i += 2;
            }
            while i < n {
                *out.add(i) = scalar(op, *x.add(i), *y.add(i));
                i += 1;
            }
        }
    }

    unsafe fn neon_bin_f32(op: BinOp, x: *const f32, y: *const f32, out: *mut f32, n: usize) {
        unsafe {
            let mut i = 0;
            while i + 4 <= n {
                let a = vld1q_f32(x.add(i));
                let b = vld1q_f32(y.add(i));
                let r = match op {
                    BinOp::Add => vaddq_f32(a, b),
                    BinOp::Sub => vsubq_f32(a, b),
                    BinOp::Mul => vmulq_f32(a, b),
                    BinOp::Div => vdivq_f32(a, b),
                };
                vst1q_f32(out.add(i), r);
                i += 4;
            }
            while i < n {
                *out.add(i) = scalar(op, *x.add(i), *y.add(i));
                i += 1;
            }
        }
    }

    pub fn sum_f64(x: &[f64]) -> f64 {
        // SAFETY: NEON 基线指令集；只读输入。
        unsafe {
            let mut acc = vdupq_n_f64(0.0);
            let mut i = 0;
            while i + 2 <= x.len() {
                acc = vaddq_f64(acc, vld1q_f64(x.as_ptr().add(i)));
                i += 2;
            }
            let mut total = vaddvq_f64(acc);
            while i < x.len() {
                total += x[i];
                i += 1;
            }
            total
        }
    }

    pub fn sum_f32(x: &[f32]) -> f32 {
        // SAFETY: 同上。
        unsafe {
            let mut acc = vdupq_n_f32(0.0);
            let mut i = 0;
            while i + 4 <= x.len() {
                acc = vaddq_f32(acc, vld1q_f32(x.as_ptr().add(i)));
                i += 4;
            }
            let mut total = vaddvq_f32(acc);
            while i < x.len() {
                total += x[i];
                i += 1;
            }
            total
        }
    }

    pub fn reduce_f64(op: ReduceOp, x: &[f64], y: &[f64], n: usize) -> f64 {
        // SAFETY: NEON 基线指令集；长度取两者最小值。
        unsafe {
            let mut acc = vdupq_n_f64(0.0);
            let mut i = 0;
            while i + 2 <= n {
                let a = vld1q_f64(x.as_ptr().add(i));
                let b = vld1q_f64(y.as_ptr().add(i));
                let term = match op {
                    ReduceOp::Dot => vmulq_f64(a, b),
                    ReduceOp::SqDist => {
                        let d = vsubq_f64(a, b);
                        vmulq_f64(d, d)
                    }
                    ReduceOp::AbsDiff => vabsq_f64(vsubq_f64(a, b)),
                    ReduceOp::AbsSum => vabsq_f64(a),
                };
                acc = vaddq_f64(acc, term);
                i += 2;
            }
            let mut total = vaddvq_f64(acc);
            while i < n {
                total += scalar_reduce(op, x[i], y[i]);
                i += 1;
            }
            total
        }
    }

    pub fn reduce_f32(op: ReduceOp, x: &[f32], y: &[f32], n: usize) -> f32 {
        // SAFETY: 同上。
        unsafe {
            let mut acc = vdupq_n_f32(0.0);
            let mut i = 0;
            while i + 4 <= n {
                let a = vld1q_f32(x.as_ptr().add(i));
                let b = vld1q_f32(y.as_ptr().add(i));
                let term = match op {
                    ReduceOp::Dot => vmulq_f32(a, b),
                    ReduceOp::SqDist => {
                        let d = vsubq_f32(a, b);
                        vmulq_f32(d, d)
                    }
                    ReduceOp::AbsDiff => vabsq_f32(vsubq_f32(a, b)),
                    ReduceOp::AbsSum => vabsq_f32(a),
                };
                acc = vaddq_f32(acc, term);
                i += 4;
            }
            let mut total = vaddvq_f32(acc);
            while i < n {
                total += scalar_reduce(op, x[i], y[i]);
                i += 1;
            }
            total
        }
    }
}

#[cfg(not(any(target_arch = "x86_64", target_arch = "aarch64")))]
mod arch {
    use super::{BinOp, ReduceOp, scalar, scalar_reduce};

    pub fn supported() -> bool {
        false
    }

    pub fn bin_f64(op: BinOp, x: &[f64], y: &[f64], out: &mut [f64], n: usize) {
        for i in 0..n {
            out[i] = scalar(op, x[i], y[i]);
        }
    }

    pub fn bin_f32(op: BinOp, x: &[f32], y: &[f32], out: &mut [f32], n: usize) {
        for i in 0..n {
            out[i] = scalar(op, x[i], y[i]);
        }
    }

    pub fn sum_f64(x: &[f64]) -> f64 {
        x.iter().fold(0.0, |acc, value| acc + *value)
    }

    pub fn sum_f32(x: &[f32]) -> f32 {
        x.iter().fold(0.0, |acc, value| acc + *value)
    }

    pub fn reduce_f64(op: ReduceOp, x: &[f64], y: &[f64], n: usize) -> f64 {
        (0..n).fold(0.0, |acc, i| acc + scalar_reduce(op, x[i], y[i]))
    }

    pub fn reduce_f32(op: ReduceOp, x: &[f32], y: &[f32], n: usize) -> f32 {
        (0..n).fold(0.0, |acc, i| acc + scalar_reduce(op, x[i], y[i]))
    }
}

/// 当前平台是否真的走向量路径（用例与基准据此判断）。
pub fn accelerated() -> bool {
    arch::supported()
}

#[cfg(test)]
mod tests {
    use super::*;

    fn samples(n: usize) -> (Vec<f64>, Vec<f64>) {
        let x = (0..n).map(|i| (i as f64) * 0.5 - 3.0).collect();
        let y = (0..n).map(|i| 1.0 + (i as f64) * 0.25).collect();
        (x, y)
    }

    #[test]
    fn binary_matches_scalar() {
        for n in [0usize, 1, 3, 4, 5, 7, 8, 15, 16, 17, 63, 64, 65] {
            let (x, y) = samples(n);
            for op in [BinOp::Add, BinOp::Sub, BinOp::Mul, BinOp::Div] {
                let mut out = vec![0.0; n];
                bin_f64(op, &x, &y, &mut out);
                for i in 0..n {
                    let want = match op {
                        BinOp::Add => x[i] + y[i],
                        BinOp::Sub => x[i] - y[i],
                        BinOp::Mul => x[i] * y[i],
                        BinOp::Div => x[i] / y[i],
                    };
                    assert_eq!(out[i].to_bits(), want.to_bits(), "n={n} i={i}");
                }
            }
        }
    }

    #[test]
    fn reductions_close_to_sequential() {
        for n in [1usize, 3, 4, 8, 17, 64, 1000] {
            let (x, y) = samples(n);
            let seq: f64 = x.iter().sum();
            assert!((sum_f64(&x) - seq).abs() <= 1e-9 * seq.abs().max(1.0));

            let dot_seq: f64 = (0..n).map(|i| x[i] * y[i]).sum();
            assert!(
                (reduce_f64(ReduceOp::Dot, &x, &y) - dot_seq).abs()
                    <= 1e-9 * dot_seq.abs().max(1.0)
            );

            let sq_seq: f64 = (0..n).map(|i| (x[i] - y[i]) * (x[i] - y[i])).sum();
            assert!(
                (reduce_f64(ReduceOp::SqDist, &x, &y) - sq_seq).abs()
                    <= 1e-9 * sq_seq.abs().max(1.0)
            );

            let diff_seq: f64 = (0..n).map(|i| (x[i] - y[i]).abs()).sum();
            assert!(
                (reduce_f64(ReduceOp::AbsDiff, &x, &y) - diff_seq).abs()
                    <= 1e-9 * diff_seq.abs().max(1.0)
            );

            let abs_seq: f64 = x.iter().map(|v| v.abs()).sum();
            assert!(
                (reduce_f64(ReduceOp::AbsSum, &x, &x) - abs_seq).abs()
                    <= 1e-9 * abs_seq.abs().max(1.0)
            );
        }
    }

    #[test]
    fn accelerated_on_supported_arch() {
        #[cfg(any(target_arch = "x86_64", target_arch = "aarch64"))]
        assert!(accelerated());
    }
}

#[cfg(test)]
mod f32_tests {
    use super::*;

    #[test]
    fn f32_binary_and_reductions_match_scalar() {
        for n in [1usize, 7, 8, 9, 17, 33] {
            let x: Vec<f32> = (0..n).map(|i| i as f32).collect();
            let y: Vec<f32> = (0..n).map(|_| 2.0f32).collect();

            let mut out = vec![0.0f32; n];
            bin_f32(BinOp::Mul, &x, &y, &mut out);
            for i in 0..n {
                assert_eq!(out[i], x[i] * y[i]);
            }
            assert!((sum_f32(&x) - (n * (n - 1) / 2) as f32).abs() <= 1e-3);
            assert!(
                (reduce_f32(ReduceOp::Dot, &x, &y) - (2 * n * (n - 1) / 2) as f32).abs() <= 1e-3
            );
            assert!(
                (reduce_f32(ReduceOp::AbsSum, &x, &x) - (n * (n - 1) / 2) as f32).abs() <= 1e-3
            );
        }
    }
}
