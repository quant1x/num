package num

import (
	"github.com/quant1x/num/binary"
	"github.com/quant1x/num/vectors"
	"github.com/quant1x/num/x32"
	"github.com/quant1x/num/x64"
)

// Zeros Return a new array of given shape and type, filled with zeros.
//
//	args[0] dtype 基础数据类型
func Zeros[T BaseType](shape int) []T {
	var t T
	return Repeat(t, shape)
}

// Ones v -> shape
func Ones[T Number](v []T) []T {
	return Repeat[T](T(1), len(v))
}

// Repeat 构造n长度的x的泛型切片
func Repeat[E BaseType](x E, n int) []E {
	if n < 1 {
		return []E{}
	}
	return v2Repeat[E](x, n)
}

func v1Repeat[E BaseType](x E, n int) []E {
	var d any
	switch v := any(x).(type) {
	case float32:
		d = x32.Repeat(v, n)
	case float64:
		d = x64.Repeat(v, n)
	default:
		// 剩下非float32和float64, 循环吧
		d = []E{}
		m := make([]E, n)
		for i := 0; i < n; i++ {
			m[i] = x
		}
		d = m
	}
	return d.([]E)
}

// 浮点加速, 其它类型使用2倍速copy
func v2Repeat[E BaseType](x E, n int) []E {
	var d any
	switch v := any(x).(type) {
	case float32:
		d = x32.Repeat(v, n)
	case float64:
		d = x64.Repeat(v, n)
	default:
		d = v5Repeat(x, n)
	}
	return d.([]E)
}

func v3Repeat[E BaseType](x E, n int) []E {
	data := binary.ToBytes(x)
	m := binary.Repeat(data, n)
	return binary.ToSlice[E](m, n)
}

func v4Repeat[E Number](x E, n int) []E {
	s := make([]E, n)
	for i := 0; i < n; i++ {
		s[i] = x
	}
	return s
}

// see bytes.Repeat
func v5Repeat[E BaseType](x E, count int) []E {
	s := make([]E, count)
	vectors.Repeat(s, x, count)
	return s
}

// RepeatInto 替换n长度的a的泛型切片
func RepeatInto[E BaseType](s []E, a E, n int) []E {
	switch fs := any(s).(type) {
	case []float32:
		x32.Repeat_Into(fs, any(a).(float32), n)
	case []float64:
		x64.Repeat_Into(fs, any(a).(float64), n)
	default:
		vectors.Repeat(s, a, n)
	}
	return s[:n]
}

// Arange Return evenly spaced values within a given interval.
//
//	返回给定间隔内的等间距值
func Arange[T Number](start T, end T, argv ...T) []T {
	step := T(1)
	if len(argv) > 0 {
		step = argv[0]
	}
	x := make([]T, 0)
	for i := start; i < end; i += step {
		x = append(x, start)
		start += T(step)
	}

	return x
}

// Range 产生从0到n-1的数组
func Range[E Number](n int) []E {
	var dest any
	var start E = 0
	switch v := any(start).(type) {
	case float32:
		dest = x32.Range(v, v+float32(n))
	case float64:
		dest = x64.Range(v, v+float64(n))
	default:
		// 其它类型
		d := make([]E, n)
		for i := 0; i < n; i++ {
			d[i] = start
			start += 1
		}
		dest = d
	}
	return dest.([]E)
}

// Linspace 生成 [start, end] 之间 n 个等距数
//
//	如果 endpoint 为 true, 包含 stop, 否则不包含
func Linspace[E Number](start, end E, n int, endpoint ...bool) []E {
	if n <= 0 {
		return []E{}
	}
	if n == 1 {
		return []E{start}
	}
	num := n - 1
	if len(endpoint) > 0 && !endpoint[0] {
		num = n
	}
	step := (end - start) / E(num)

	x := make([]E, n)
	for i := 0; i < n; i++ {
		x[i] = start + E(i)*step
	}
	return x
}
