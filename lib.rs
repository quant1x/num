//! num 的 Rust 对齐实现：按 `tests/contract/NAME-MAP.tsv` 的语义名与最小参数集暴露函数。
//!
//! 语义以 `tests/contract/NAME-MAP.tsv` 的 `authority` 为准；其余与 Go 一致的已知差异（`fill` 连 Inf
//! 一起填、`concat1d` 列式 n×3 等）照搬 Go，不按 NumPy 另外推断。
//!
//! 源码按功能族一个文件平铺在仓库根（族名与 Go 一致）；`lib.rs` 只做模块声明与重导出。

mod aggregates;
mod arithmetics;
mod construct;
mod convert;
mod decimals;
mod elementwise;
mod fillna;
mod float;
mod freq;
mod logic;
mod manipulate;
mod matrix;
mod maximum;
mod minimum;
pub mod numb;
mod polynomial;
mod rolling;
mod simd;
mod slope;
mod support;
mod r#type;
mod vek;

pub use aggregates::*;
pub use arithmetics::*;
pub use construct::*;
pub use convert::*;
pub use decimals::*;
pub use elementwise::*;
pub use fillna::*;
pub use float::Float;
pub use freq::*;
pub use logic::*;
pub use manipulate::*;
pub use matrix::*;
pub use maximum::*;
pub use minimum::*;
pub use polynomial::*;
pub use rolling::*;
pub use simd::accelerated;
pub use slope::*;
pub use r#type::*;
pub use vek::*;
