package num

import (
	"slices"

	"github.com/quant1x/num/x32"
	"github.com/quant1x/num/x64"
)

// Maximum AVX2版本, 两个序列横向比较最大值
//
//	TODO:print(np.maximum(1.4, np.nan)) 输出nan
func Maximum[T Number](f1, f2 []T) []T {
	xlen := len(f1)
	ylen := len(f2)
	// 第找出最大长度

	maxLength := xlen
	if maxLength < ylen {
		maxLength = ylen
	}

	// 处理默认值
	defaultValue := TypeDefault[T]()
	// 对齐所有长度
	if xlen < maxLength {
		f1 = Align(f1, T(defaultValue), maxLength)
	}
	if ylen < maxLength {
		f2 = Align(f2, T(defaultValue), maxLength)
	}
	// 初始化返回值
	var s1, s2 any
	s1 = f1
	s2 = f2

	var d any
	switch fs1 := s1.(type) {
	case []float32:
		d = x32.Maximum(fs1, s2.([]float32))
	case []float64:
		d = x64.Maximum(fs1, s2.([]float64))
	default:
		// 目前暂时走不到这里
		f1 = slices.Clone(f1)
		__go_maximum(f1, f2)
		d = f1
	}
	return d.([]T)
}

func __go_maximum[T Number](x, y []T) {
	for i := 0; i < len(x); i++ {
		if y[i] > x[i] {
			x[i] = y[i]
		}
	}
}

// Max 纵向计算x最大值
func Max[T Number](x []T) T {
	return UnaryOperations1[T](x, x32.Max, x64.Max, __go_max[T])
}

func __go_max[T Number | ~string](x []T) T {
	maxValue := x[0]
	for _, v := range x[1:] {
		if v > maxValue {
			maxValue = v
		}
	}
	return maxValue
}

func Max2[T BaseType](x []T) T {
	var d any
	switch vs := any(x).(type) {
	case []float32:
		d = Max(vs)
	case []float64:
		d = Max(vs)
	case []int:
		d = Max(vs)
	case []int8:
		d = Max(vs)
	case []int16:
		d = Max(vs)
	case []int32:
		d = Max(vs)
	case []int64:
		d = Max(vs)
	case []uint:
		d = Max(vs)
	case []uint8:
		d = Max(vs)
	case []uint16:
		d = Max(vs)
	case []uint32:
		d = Max(vs)
	case []uint64:
		d = Max(vs)
	case []uintptr:
		d = Max(vs)
	case []string:
		d = __go_max(vs)
	default:
		// 其它类型原样返回
		panic(TypeError(any(x)))
	}

	return d.(T)
}

// ArgMax Returns the indices of the maximum values along an axis.
//
//	返回轴上最大值的索引
func ArgMax[T Number](x []T) int {
	ret := UnaryOperations2[T, int](x, x32.ArgMax, x64.ArgMax, __go_arg_max[T])
	return ret
}

func ArgMax2[T BaseType](x []T) int {
	var d int
	switch vs := any(x).(type) {
	case []float32:
		d = ArgMax(vs)
	case []float64:
		d = ArgMax(vs)
	case []int:
		d = ArgMax(vs)
	case []int8:
		d = ArgMax(vs)
	case []int16:
		d = ArgMax(vs)
	case []int32:
		d = ArgMax(vs)
	case []int64:
		d = ArgMax(vs)
	case []uint:
		d = ArgMax(vs)
	case []uint8:
		d = ArgMax(vs)
	case []uint16:
		d = ArgMax(vs)
	case []uint32:
		d = ArgMax(vs)
	case []uint64:
		d = ArgMax(vs)
	case []uintptr:
		d = ArgMax(vs)
	case []string:
		d = __go_arg_max(vs)
	case []bool:
		d = __go_bool_arg_max(vs)
	default:
		// 其它类型原样返回
		panic(TypeError(any(x)))
	}

	return d
}

func __go_arg_max[T Ordered](x []T) int {
	maxValue := x[0]
	idx := 0
	for i, v := range x[1:] {
		if v > maxValue {
			maxValue = v
			idx = 1 + i
		}
	}
	return idx
}

func __go_bool_arg_max(x []bool) int {
	maxValue := BoolToInt(x[0])
	idx := 0
	for i, v := range x[1:] {
		if BoolToInt(v) > maxValue {
			maxValue = BoolToInt(v)
			idx = 1 + i
		}
	}
	return idx
}
