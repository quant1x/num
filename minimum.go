package num

import (
	"slices"

	"github.com/quant1x/num/x32"
	"github.com/quant1x/num/x64"
)

// Minimum AVX2版本, 两个序列横向比较最大值
func Minimum[T Number](f1, f2 []T) []T {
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
		d = x32.Minimum(fs1, s2.([]float32))
	case []float64:
		d = x64.Minimum(fs1, s2.([]float64))
	default:
		// 目前暂时走不到这里
		f1 = slices.Clone(f1)
		__go_minimum(f1, f2)
		d = f1
	}
	return d.([]T)
}

func __go_minimum[T Number](x, y []T) {
	for i := 0; i < len(x); i++ {
		if y[i] < x[i] {
			x[i] = y[i]
		}
	}
}

// Min 纵向计算x最小值
func Min[T Number](x []T) T {
	return UnaryOperations1[T](x, x32.Min, x64.Min, __go_min[T])
}

func __go_min[T Number | ~string](x []T) T {
	minValue := x[0]
	for _, v := range x[1:] {
		if v < minValue {
			minValue = v
		}
	}
	return minValue
}

func Min2[T BaseType](x []T) T {
	var d any
	switch vs := any(x).(type) {
	case []float32:
		d = Min(vs)
	case []float64:
		d = Min(vs)
	case []int:
		d = Min(vs)
	case []int8:
		d = Min(vs)
	case []int16:
		d = Min(vs)
	case []int32:
		d = Min(vs)
	case []int64:
		d = Min(vs)
	case []uint:
		d = Min(vs)
	case []uint8:
		d = Min(vs)
	case []uint16:
		d = Min(vs)
	case []uint32:
		d = Min(vs)
	case []uint64:
		d = Min(vs)
	case []uintptr:
		d = Min(vs)
	case []string:
		d = __go_min(vs)
	default:
		// 其它类型原样返回
		panic(TypeError(any(x)))
	}

	return d.(T)
}

// ArgMin Returns the indices of the minimum values along an axis.
//
//	返回轴上最小值的索引
func ArgMin[T Number](x []T) int {
	ret := UnaryOperations2[T, int](x, x32.ArgMin, x64.ArgMin, __go_arg_min[T])
	return ret
}

func ArgMin2[T BaseType](x []T) int {
	var d int
	switch vs := any(x).(type) {
	case []float32:
		d = ArgMin(vs)
	case []float64:
		d = ArgMin(vs)
	case []int:
		d = ArgMin(vs)
	case []int8:
		d = ArgMin(vs)
	case []int16:
		d = ArgMin(vs)
	case []int32:
		d = ArgMin(vs)
	case []int64:
		d = ArgMin(vs)
	case []uint:
		d = ArgMin(vs)
	case []uint8:
		d = ArgMin(vs)
	case []uint16:
		d = ArgMin(vs)
	case []uint32:
		d = ArgMin(vs)
	case []uint64:
		d = ArgMin(vs)
	case []uintptr:
		d = ArgMin(vs)
	case []string:
		d = __go_arg_min(vs)
	case []bool:
		d = __go_arg_min_bool(vs)
	default:
		// 其它类型原样返回
		panic(TypeError(any(x)))
	}

	return d
}

func __go_arg_min[T Ordered](x []T) int {
	minValue := x[0]
	idx := 0
	for i, v := range x[1:] {
		if v < minValue {
			minValue = v
			idx = 1 + i
		}
	}
	return idx
}

func __go_arg_min_bool(x []bool) int {
	minValue := BoolToInt(x[0])
	idx := 0
	for i, v := range x[1:] {
		if BoolToInt(v) < minValue {
			minValue = BoolToInt(v)
			idx = 1 + i
		}
	}
	return idx
}
