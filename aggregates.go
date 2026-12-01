package num

import (
	"math"
	"slices"

	"github.com/quant1x/num/internal/partial"
	"github.com/quant1x/num/x32"
	"github.com/quant1x/num/x64"
)

// Sum 求和
func Sum[E Number](x []E) E {
	if len(x) == 0 {
		return E(0)
	}
	var d any
	switch fs := any(x).(type) {
	case []float32:
		d = x32.Sum(fs)
	case []float64:
		d = x64.Sum(fs)
	default:
		d = __go_sum(fs.([]E))
	}

	return d.(E)
}

func __go_sum[E Number](x []E) E {
	sum := E(0)
	for i := 0; i < len(x); i++ {
		sum += x[i]
	}
	return sum
}

// CumSum 计算累和
func CumSum[T Number](x []T) []T {
	return UnaryOperations(x, x32.CumSum, x64.CumSum, __go_cumsum[T])
}

func __go_cumsum[T Number](x []T) []T {
	d := slices.Clone(x)
	sum := T(0)
	for i := 0; i < len(d); i++ {
		sum += d[i]
		d[i] = sum
	}
	return d
}

// Mean 求均值
func Mean[T Number](x []T) T {
	return UnaryOperations1[T](x, x32.Mean, x64.Mean, __go_mean[T])
}

func __go_mean[T Number](x []T) T {
	return __go_sum(x) / T(len(x))
}

func Mean2[T BaseType](x []T) T {
	var d any
	switch vs := any(x).(type) {
	case []float32:
		d = Mean(vs)
	case []float64:
		d = Mean(vs)
	case []int:
		d = Mean(vs)
	case []int8:
		d = Mean(vs)
	case []int16:
		d = Mean(vs)
	case []int32:
		d = Mean(vs)
	case []int64:
		d = Mean(vs)
	case []uint:
		d = Mean(vs)
	case []uint8:
		d = Mean(vs)
	case []uint16:
		d = Mean(vs)
	case []uint32:
		d = Mean(vs)
	case []uint64:
		d = Mean(vs)
	case []uintptr:
		d = Mean(vs)
	//case []string:
	//	d = __go_max(vs)
	default:
		// 其它类型原样返回
		panic(TypeError(any(x)))
	}

	return d.(T)
}

// Median 返回排序后的中位数：偶数长度取中间两值均值，任一 NaN 传播。
func Median[T Number](values []T) DType {
	if len(values) == 0 {
		return NaN()
	}
	for _, value := range values {
		if DTypeIsNaN(Any2DType(value)) {
			return NaN()
		}
	}
	ordered := slices.Clone(values)
	slices.Sort(ordered)
	if len(ordered)%2 == 0 {
		i := len(ordered) / 2
		return DType(ordered[i-1]+ordered[i]) / 2
	}
	return DType(ordered[len(ordered)/2])
}

func __median_go[T Number](x []T) T {
	xLen := len(x)
	if xLen == 0 {
		return T(0)
	}
	if xLen == 1 {
		return x[0]
	}
	if len(x)%2 == 1 {
		x = slices.Clone(x)
		i := len(x) / 2
		partial.TopK(x, i+1)
		return x[i]
	}
	q := float64(0.5)

	return __quantile_go(x, T(q))
}

func __quantile_go[T Number](x []T, q T) T {
	xLen := len(x)
	if xLen == 0 {
		return T(0)
	}
	if xLen == 1 {
		return x[0]
	}
	if q == T(0) {
		return __go_min(x)
	}
	if q == T(1) {
		return __go_max(x)
	}
	x = slices.Clone(x)
	f := T(len(x)-1) * q
	i := int(math.Floor(float64(f)))
	if float64(q) < float64(0.5) {
		partial.TopK(x, i+2)
		a := __go_max(x[:i+1])
		b := x[i+1]
		return a + (b-a)*(f-T(i))
	} else {
		partial.TopK(x, i+1)
		a := x[i]
		b := __go_min(x[i+1:])
		return a + (b-a)*(f-T(i))
	}
}

// Std 计算标准差
func Std[T BaseType](x []T) T {
	if len(x) == 0 {
		return TypeDefault[T]()
	}
	var d any
	switch fs := any(x).(type) {
	case []float32:
		d = __go_std_float32(fs)
	case []float64:
		d = __go_std_float64(fs)
	default:
		// 应该不会走到这里
		panic(ErrUnsupportedType)
	}

	return d.(T)
}

func __go_std_float64(f []float64) float64 {
	values := slices.Clone(f)
	// 求平均数
	mean := x64.Mean(values)
	// 减去 平均数
	x64.SubNumber_Inplace(values, mean)
	// 计算方差
	y := x64.Repeat(2.00, len(f))
	x64.Pow_Inplace(values, y)
	// 再求方差平均数
	mean = x64.Mean(values)
	mean = math.Sqrt(mean)
	return mean
}

func __go_std_float32(f []float32) float32 {
	values := slices.Clone(f)
	// 求平均数
	mean := x32.Mean(values)
	// 减去 平均数
	x32.SubNumber_Inplace(values, mean)
	// 计算方差
	y := x32.Repeat(2.00, len(f))
	x32.Pow_Inplace(values, y)
	// 再求方差平均数
	mean = x32.Mean(values)
	mean = float32(math.Sqrt(float64(mean)))
	return mean
}

// Count 统计
func Count[T Number | ~bool](x []T) int {
	switch vs := any(x).(type) {
	case []bool:
		return x64.Count(vs)
	case []int8:
		return __count_go(vs)
	case []uint8:
		return __count_go(vs)
	case []int16:
		return __count_go(vs)
	case []uint16:
		return __count_go(vs)
	case []int32:
		return __count_go(vs)
	case []uint32:
		return __count_go(vs)
	case []int64:
		return __count_go(vs)
	case []uint64:
		return __count_go(vs)
	case []int:
		return __count_go(vs)
	case []uint:
		return __count_go(vs)
	case []uintptr:
		return __count_go(vs)
	case []float32:
		return __count_go(vs)
	case []float64:
		return __count_go(vs)
	}
	return 0
}

func __count_go[T Number](x []T) int {
	cnt := 0
	for i := 0; i < len(x); i++ {
		if x[i] != 0 {
			cnt += 1
		}
	}
	return cnt
}

// Covariance 协方差
func Covariance(x, y []float64) float64 {
	lx := len(x)
	ly := len(y)

	if lx != ly || lx == 0 {
		return 0 // 数据集长度必须相同
	}

	meanX := Mean(x)
	meanY := Mean(y)

	sum := 0.0
	for i := range x {
		sum += (x[i] - meanX) * (y[i] - meanY)
	}

	return sum / float64(len(x))
}

// Variance 计算方差
func Variance(x []float64) float64 {
	if len(x) == 0 {
		return 0
	}
	meanValue := Mean(x)
	sum := 0.0
	for _, v := range x {
		sum += math.Pow(v-meanValue, 2)
	}
	return sum / float64(len(x))
}
