//! 取小与极值下标族（对应 Go 的 `minimum.go`）。

use crate::float::Float;
use crate::support::at_or_nan;

/// minimum 按最长对齐取小，NaN 口径同 maximum。
pub fn minimum<T: Float>(x: &[T], y: &[T]) -> Vec<T> {
    let size = x.len().max(y.len());
    (0..size)
        .map(|i| {
            let left = at_or_nan(x, i);
            let right = at_or_nan(y, i);
            if right < left { right } else { left }
        })
        .collect()
}

/// min 最小值；空输入返回 NaN。
pub fn min<T: Float>(x: &[T]) -> T {
    let mut value = T::nan();
    let mut first = true;
    for item in x {
        if first {
            value = *item;
            first = false;
        } else if *item < value {
            value = *item;
        }
    }
    value
}

/// argmin 最小值的首个下标；空输入返回 -1。
pub fn argmin<T: Float>(x: &[T]) -> i64 {
    let mut index = -1i64;
    let mut value = T::nan();
    for (i, item) in x.iter().enumerate() {
        if index < 0 || *item < value {
            value = *item;
            index = i as i64;
        }
    }
    index
}
