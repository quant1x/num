num
===

[![Sourcegraph](https://sourcegraph.com/github.com/quant1x/num/-/badge.svg)](https://sourcegraph.com/github.com/quant1x/num?badge)
[![Build Status](https://api.travis-ci.com/repos/quant1x/num.png)](https://travis-ci.com/quant1x/num)
[![codecov](https://codecov.io/gh/quant1x/num/branch/master/graph/badge.svg)](https://codecov.io/gh/quant1x/num)
![Golang 1.27.3+](https://img.shields.io/badge/Golang-1.27.3+-orange.svg?style=flat)
![tag](https://img.shields.io/github/tag/quant1x/num.svg?style=flat)
![license](https://img.shields.io/github/license/quant1x/num.svg)


# 1. 介绍

num 是类似 numpy 的数值工具包，按语言**平行实现、语义相同**：

- **Go**：已落地（门面层 + `x32` / `x64` 强类型层 + AVX2 / NEON 汇编内核）；
- **C++**：已落地 132 / 134 行（算术、归约、逻辑比较、构造与整形、舍入、指数对数、缺失值填充、滑动窗口、
  一维点积、向量距离 / 余弦、直线与趋势；余 `any2dtype` / `avx2_switch` 不移植），基于 `xtensor` + `xsimd`，
  构建走 conan2 + CMake，见 [BUILDING.md](BUILDING.md) §6.2；
- **Rust**：部分落地 112 / 134 行（`Cargo.toml`；`simd.rs` 按 amd64 AVX2+FMA / arm64 NEON 做运行期分派，`Float` trait 上的 `simd_bin` / `simd_sum` / `simd_dot` 承载加减乘除、求和与点积，见 [BUILDING.md](BUILDING.md) §6.3）；
- **Zig**：已落地 134 / 134 行（24 个模块；`arithmetics` / `elementwise` / `vek` 与归约走 `@Vector` 整块向量化；`zig test num_test.zig`、`zig test num_fixture_test.zig`，165 / 165 个 npz 样本对拍，见 [BUILDING.md](BUILDING.md) §6.4）；
- **Python**：已落地 spec（`pyproject.toml`，包即仓库根），覆盖契约表 134 行中的 122 行，
  见 [BUILDING.md](BUILDING.md) §4.5。

一致性由 `tests/fixtures` 的 165 个 npz 样本 + `.numb` 黄金样本承担：Go / C++ / Rust / Python 读同一批
输入、逐值比对；`NAME-MAP.tsv` 的 `authority` 逐行标出当前以哪门语言为准（已切 python 122 行，
其余以 Go 为临时基准，理由写在 note）。

各语言的算子对照、统一口径与落地缺口见 [num.md](num.md)。

# 2. 模块划分

Go / Python / C++ / Rust 四门按**功能族**一文件，族名与族边界跨语言对位（`arithmetics.go` / `arithmetics.py` /
`arithmetics.h` / `arithmetics.rs`）；Zig 作为扩展语言仍按语义一文件。下表列出 Go 侧的族文件，其余三门的同族文件
用同名不同后缀：

| 源文件 | 覆盖的语义 |
| --- | --- |
| `arithmetics.go` | `Add` / `Sub` / `SubInplace` / `Mul` / `Div`，以及类型分发内核 `UnaryOperations*` / `BinaryOperations*` |
| `aggregates.go` | `Sum` / `CumSum` / `Mean` / `Median` / `Std` / `Variance` / `Covariance` / `Count` |
| `elementwise.go` | `Abs` / `Sqrt` / `Pow` / `Log1p` / `Expm1` 及其 `Unrolled` 变体 |
| `maximum.go` | `Maximum` / `Max` / `Max2` / `ArgMax` / `ArgMax2` |
| `minimum.go` | `Minimum` / `Min` / `Min2` / `ArgMin` / `ArgMin2` |
| `logic.go` | `Gt` / `Gte` / `Lt` / `Lte` / `And` / `Or` / `Not` / `All` / `Any` / `Equal` / `NotEqual` |
| `construct.go` | `Zeros` / `Ones` / `Repeat` / `RepeatInto` / `Arange` / `Linspace` / `Range` |
| `manipulate.go` | `Align` / `Shape` / `Shift` / `Where` / `Diff` / `V2Diff` |
| `matrix.go` | `Concat1D` / `Transpose2D` / `Inverse` 与 `Dot` 族 |
| `rolling.go` | `Rolling` / `RollingApply` / `Periods` / `Window` / `RollingWindow` |
| `slope.go` | `Slope` / `Line` / `Point` / `FitLine` / `Cross` / `PeeksAndValleys` / `ArgRelExtrema` |
| `polynomial.go` | `PolyFit` / `PolyVal` |
| `type.go` | 泛型约束（`Number` / `BaseType` …）、`DType`、`TypeDefault`、`CheckoutRawType` |
| `convert.go` | `AnyTo*` / `SliceTo*` / `Parse*` 与字符串判定 |
| `builtin.go` | `Array` / `DTypeArray` / `AnyToSlice` 等门面基础设施与加速开关 |
| `errors.go` | `TypeError` 失败约定 |
| `decimals.go` | `Decimal` / `ChangeRate` / `NetChangeRate` / `IsNaN` |
| `fillna.go` | `Fill` / `FillNa` |
| `freq.go` | `ParseFreq` / `DateRange` |
| `ztable.go` / `ztable_data.go` | 正态分布分位与置信区间换算（表数据单独成文件） |

算子的跨语言对照与统一口径见 [num.md](num.md) §2。

# 3. 示例

## Rolling 窗口与 min_period 使用说明

num 提供了灵活的滑动窗口工具。推荐且唯一的对外调用方式为：

- Rolling(S, N)            // 完整窗口
- Rolling(S, N, minPeriod) // 启用 min_period：可用观测数达到 minPeriod 即可计算

参数说明：
- S: 源序列（例如 []float64）
- N: 窗口，可以是常量（int）或切片（每个位置不同窗口），也可以直接传入支持的类型（AnyToSlice 可识别的类型）
- minPeriod: 可选参数。提供时启用 min_period 语义：可用观测数 >= minPeriod 即计算，窗口不足时用已有观测
  （partial window）；`minPeriod <= 0` 视为未设置，`minPeriod` 大于窗口长度时不产生窗口

示例：

```go
xs := []float64{1,2,3,4,5}
// 普通窗口
blocks := Rolling(xs, 3)

// 启用 min_period：至少 3 个观测即可计算，窗口不足时用已有观测
blocksMin := Rolling(xs, 5, 3)

// apply 版本：求移动均值
ma := RollingApply(xs, 5, func(N DType, vals ...float64) float64 {
	return Sum(vals) / N
})

// 同样可以通过 Periods 直接构造（不推荐，作为实现细节）
p := AnyToPeriod(5)
p.Min = 3
blocks2 := Rolling(xs, p)
```

兼容性说明：
- 不传 minPeriod 时 `Rolling(S, N)` 行为不变（窗口不足的位置返回空切片）。
- `minPeriod` 必须不大于窗口长度；大于时该位置不产生窗口，避免与 pandas 的 `min_periods > window` 语义混淆。
- `Periods` 仍保留作为实现细节，推荐使用 `Rolling(S,N,min)` 或 `RollingApply`。


## numctl 命令行

Go 侧的单二进制入口，不依赖 Python 运行时：

```bash
CGO_ENABLED=0 go build -o numctl ./cmd/numctl
./numctl csv stats account:s,close:f,volume:i data.csv close
./numctl csv merge account:s,close:f,volume:i data.csv delta.csv account
```

见 [cmd/numctl/README.md](cmd/numctl/README.md)。

# 4. 参考及依赖

- 级别说明: 0-引用, 1-fork引入有调整, 2-参考和复制部分代码

| 级别 | 功能    | 名称         | 版本    | 地址                                      | 依赖   | 
|:---|:------|:-----------|:------|:----------------------------------------|:-----|
| 0  | SIMD  | avo        | 0.6.0 | https://github.com/mmcloughlin/avo      |      |
| 1  | SIMD  | vek        | 0.4.2 | https://github.com/viterin/vek          | avo  |
| 1  | plan9 | asm2plan9s | -     | https://github.com/minio/asm2plan9s.git | 停止维护 |
| 1  | plan9 | c2goasm    | -     | https://github.com/minio/c2goasm.git    | 停止维护 |
| 2  | 小众功能  | cyan       | 0.4.2 | https://github.com/dablelv/cyan         |      |
| 0  | 数值容器 | xtensor    | 0.27.1 | https://github.com/xtensor-stack/xtensor | xsimd |
| 0  | SIMD 后端 | xsimd     | 13.2.0 | https://github.com/xtensor-stack/xsimd  |      |
| 0  | 用例框架 | gtest      | 1.18.0 | https://github.com/google/googletest    |      |
