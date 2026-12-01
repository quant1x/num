package num

import (
	"fmt"
	"math"

	"github.com/quant1x/num/math32"
	"github.com/quant1x/num/x32"
	"github.com/quant1x/num/x64"
)

// Abs 泛型绝对值
func Abs[T BaseType](x []T) []T {
	var d any
	switch xv := any(x).(type) {
	case []float32:
		d = x32.Abs(xv)
	case []float64:
		d = x64.Abs(xv)
	case []int:
		d = __go_abs(xv)
	case []int8:
		d = __go_abs(xv)
	case []int16:
		d = __go_abs(xv)
	case []int32:
		d = __go_abs(xv)
	case []int64:
		d = __go_abs(xv)
	case []uint, []uint8, []uint16, []uint32, []uint64, []uintptr:
		d = xv
	default:
		// 其它类型原样返回
		d = xv
	}
	return d.([]T)
}

func __go_abs[T Signed | Float](x []T) []T {
	xLen := len(x)
	d := make([]T, xLen)
	for i := 0; i < xLen; i++ {
		if x[i] < 0 {
			d[i] = -x[i]
		} else {
			d[i] = x[i]
		}
	}
	return d
}

// AbsInt8 gets absolute value of int8.
//
// Example 1: AbsInt8(-5)
// -5 code value as below
// original code	1000,0101
// inverse code		1111,1010
// complement code	1111,1011
// Negative numbers are represented by complement code in memory.
// shifted = n >> 7 = (1111,1011) >> 7 = 1111,1111 = -1(10-base) (负数右移，左补1)
//
//	1111,1011
//
// n xor shifted =  ----------- = 0000,0100 = 4(10-base)
//
//	1111,1111
//
// (n ^ shifted) - shifted = 4 - (-1) = 5
//
// Example 2: AbsInt8(5)
// 5 code value as below
// original code 0000,0101
// Positive numbers are represented by original code in memory,
// and the XOR operation between positive numbers and 0 is equal to itself.
// shifted = n >> 7 = 0
//
//	0000,0101
//
// n xor shifted =  ----------- = 0000,0101 = 5(10-base)
//
//	0000,0000
//
// (n ^ shifted) - shifted = 5 - 0 = 5
func AbsInt8(n int8) int8 {
	shifted := n >> 7
	return (n ^ shifted) - shifted
}

// AbsInt16 gets absolute value of int16.
func AbsInt16(n int16) int16 {
	shifted := n >> 15
	return (n ^ shifted) - shifted
}

// AbsInt32 gets absolute value of int32.
func AbsInt32(n int32) int32 {
	shifted := n >> 31
	return (n ^ shifted) - shifted
}

// AbsInt64 gets absolute value of int64.
func AbsInt64(n int64) int64 {
	shifted := n >> 63
	return (n ^ shifted) - shifted
}

// AbsInt gets absolute value of int.
func AbsInt(n int) int {
	shifted := n >> 63
	return (n ^ shifted) - shifted
}

func AbsFloat32(n float32) float32 {
	return math.Float32frombits(math.Float32bits(n) &^ (1 << 31))
}

func AbsFloat64(n float64) float64 {
	return math.Abs(n)
}

// Sqrt 求平方根
func Sqrt[T Number](v []T) []T {
	var d any
	var values any = v
	switch fs := values.(type) {
	case []float32:
		d = x32.Sqrt(fs)
	case []float64:
		d = x64.Sqrt(fs)
	default:
		panic(ErrUnsupportedType)
	}

	return d.([]T)
}

func __go_sqrt_f64(x []float64) {
	for i := 0; i < len(x); i++ {
		x[i] = math.Sqrt(x[i])
	}
}

func __go_sqrt_f32(x []float32) {
	for i := 0; i < len(x); i++ {
		x[i] = math32.Sqrt(x[i])
	}
}

func Pow[T Number](v []T, n int) []T {
	x := make([]T, len(v))
	for i := 0; i < len(v); i++ {
		x[i] = __go_pow(v[i], n)
	}
	return x
}

func __go_pow[T Number](x T, n int) T {
	y := math.Pow(float64(x), float64(n))
	return T(y)
}

// Log1p 计算输入切片中每个元素的自然对数加一，即：
//
//	Log1p(x) = log(1 + x)
//
// 该函数使用 math.Log1p，专为小 x 值优化，避免浮点精度损失。
// 当 x ≈ 0 时，直接计算 log(1+x) 会导致 1+x ≈ 1，从而丢失有效数字。
// math.Log1p 能精确处理此类情况。
//
// 支持任意数值类型（int、float 等），输出统一为 float64。
//
// 参数：
//
//	x: 输入数值切片
//
// 返回值：
//
//	[]float64: 每个元素的 Log1p 结果
//	error: 如果存在 1 + x[i] ≤ 0（对数无定义），返回错误
//
// 数学公式：
//
//	y_i = \ln(1 + x_i), \quad \text{for } 1 + x_i > 0
//
// 示例：
//
//	x := []float64{0.1, 0.01, -0.5}
//	result, err := Log1p(x)
func Log1p[T Number](x []T) ([]float64, error) {
	ret := make([]float64, len(x))
	for i := 0; i < len(x); i++ {
		val := float64(x[i])
		if 1.0+val <= 0 {
			return nil, fmt.Errorf("Log1p undefined for x[%d]=%v: 1 + x ≤ 0", i, val)
		}
		ret[i] = math.Log1p(val)
	}
	return ret, nil
}

func Log1pUnrolled(x []float64) ([]float64, error) {
	n := len(x)
	y := make([]float64, n)
	i := 0

	// 主循环：每次处理 4 个元素（AVX 可处理 4 个 float64）
	for i < n-3 {
		x0, x1, x2, x3 := x[i], x[i+1], x[i+2], x[i+3]

		// 检查 1 + x > 0
		if 1.0+x0 <= 0 || 1.0+x1 <= 0 || 1.0+x2 <= 0 || 1.0+x3 <= 0 {
			return nil, fmt.Errorf("Log1p undefined for elements starting at index %d", i)
		}

		y[i] = math.Log1p(x0)
		y[i+1] = math.Log1p(x1)
		y[i+2] = math.Log1p(x2)
		y[i+3] = math.Log1p(x3)
		i += 4
	}

	// 处理剩余元素
	for ; i < n; i++ {
		if 1.0+x[i] <= 0 {
			return nil, fmt.Errorf("Log1p undefined for x[%d]=%v", i, x[i])
		}
		y[i] = math.Log1p(x[i])
	}

	return y, nil
}

// Expm1 计算输入切片中每个元素的指数减一，即：
//
//	Expm1(x) = e^x - 1
//
// 该函数使用 math.Expm1，专为小 x 值优化，避免浮点精度损失。
// 当 x ≈ 0 时，e^x ≈ 1，直接计算 exp(x) - 1 会导致精度严重丢失。
// math.Expm1 能高精度计算该表达式。
//
// 支持任意数值类型（int、float 等），输出统一为 float64。
//
// 参数：
//
//	x: 输入数值切片
//
// 返回值：
//
//	[]float64: 每个元素的 Expm1 结果
//
// 数学公式：
//
//	y_i = e^{x_i} - 1
//
// 应用场景：
//   - 将对数收益率转换为简单收益率：simple_return = Expm1(log_return)
//   - 概率变换（如 sigmoid 导数）
//
// 示例：
//
//	x := []float64{0.01, 0.001, 1e-10}
//	result := Expm1(x)
func Expm1[T Number](x []T) []float64 {
	ret := make([]float64, len(x))
	for i := 0; i < len(x); i++ {
		val := float64(x[i])
		ret[i] = math.Expm1(val)
	}
	return ret
}

func Expm1Unrolled(x []float64) []float64 {
	y := make([]float64, len(x))
	n := len(x)
	i := 0

	// Loop unrolling: 处理 4 个元素一次
	for i < n-3 {
		y[i] = math.Expm1(x[i])
		y[i+1] = math.Expm1(x[i+1])
		y[i+2] = math.Expm1(x[i+2])
		y[i+3] = math.Expm1(x[i+3])
		i += 4
	}
	// 剩余元素
	for ; i < n; i++ {
		y[i] = math.Expm1(x[i])
	}
	return y
}
