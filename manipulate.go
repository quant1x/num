package num

import (
	"slices"
)

// Align data alignment
//
//	a 通常是默认值
func Align[E BaseType](x []E, a E, n int) []E {
	return v2Align[E](x, a, n)
}

func v1Align[E BaseType](x []E, a E, length int) []E {
	n := len(x)
	if n == length {
		return x
	}
	if n > length {
		// 截断, 需要注意T类型的变化, 如果是指针, 需要防止内存泄露
		d := x[0:length]
		// 多余的元素置为nil
		//for i:= n; i < length; i++ {
		//	x[i] = nil
		//}
		return d
	}
	// 扩展内存
	d := make([]E, length)
	m := copy(d, x)
	// m 和 n 应该是相等
	for i := m; i < length; i++ {
		d[i] = a
	}
	return d
}

func v2Align[E BaseType](x []E, a E, n int) []E {
	m := len(x)
	if m == n {
		return x
	}
	if m > n {
		// 截断
		return x[:n]
	}
	// 扩展内存
	d := make([]E, n)
	copy(d, x)
	RepeatInto(d[m:], a, n-m)
	return d
}

// Shape 返回一维或2维数组的行数和列数
func Shape[T Number](x any) (r, c int) {
	return __go_slice_shape[T](x)
}

func __go_slice_shape[T Number](x any) (r, c int) {
	switch vs := x.(type) {
	case T:
		return 0, 0
	case []T:
		return len(vs), 0
	case [][]T:
		r = len(vs)
		if r > 0 {
			c = len(vs[0])
		}
		return
	default:
		return -1, -1
	}

}

// Shift 使用可选的时间频率按所需的周期数移动索引
//
//	N 支持前后移动, N>0 向右, N<0 向左
//
// N 只接受 int（常量位移）与 []DType（逐位置位移）两种形态, 其它类型 panic ErrInvalidWindow
func Shift[E BaseType](S []E, N any) []E {
	switch N.(type) {
	case int, []DType:
		return v3Shift[E](S, N)
	default:
		panic(ErrInvalidWindow)
	}
}

// N为常量常量, 未加速处理, 且做了一次对齐操作
func v1Shift[T BaseType](S []T, N any) []T {
	length := len(S)
	var _n []DType
	switch v := N.(type) {
	case DTypeArray:
		_n = v.DTypes()
	case int:
		if v == 0 {
			return S
		}
		_n = Repeat[DType](DType(v), length)
	case DType:
		if v == 0 || DTypeIsNaN(v) {
			return S
		}
		_n = Repeat[DType](DType(v), length)
	case []int:
		_n = Slice2DType(v)
		_n = Align(_n, NaN(), length)
	case []DType:
		_n = Align(v, NaN(), length)
	default:
		panic(ErrInvalidWindow)
	}
	var d []T
	d = slices.Clone(S)
	values := d
	for i, _ := range S {
		x := _n[i]
		pos := int(x)
		if DTypeIsNaN(x) || i-pos >= length || i-pos < 0 {
			values[i] = TypeDefault[T]()
			continue
		}
		values[i] = S[i-pos]
	}

	return d
}

// N为常量常量, 未加速处理
func v2Shift[E BaseType](S []E, N any) []E {
	length := len(S)
	w := Any2Window[DType](N)
	d := slices.Clone(S)
	for i, _ := range S {
		x := w.At(i)
		pos := int(x)
		if DTypeIsNaN(x) || i-pos >= length || i-pos < 0 {
			d[i] = TypeDefault[E]()
			continue
		}
		d[i] = S[i-pos]
	}
	return d
}

// N为常量常量, copy处理
func v3Shift[E BaseType](S []E, N any) []E {
	length := len(S)
	w := Any2Window[DType](N)
	defaultValue := TypeDefault[E]()
	d := make([]E, length)
	if w.IsConst() {
		// 如果参数是常量
		n := int(w.C)
		m := AbsInt(n)
		if m >= length {
			// 如果n大于S长度, 则返回空
			RepeatInto(d, defaultValue, length)
			return d
		}
		// 分两段操作
		if n > 0 {
			// 左边留空
			// 1. copy从n开始的全部数据到目标切片的n
			copy(d[m:length], S[:length-m])
			// 2. 前部0~n赋予默认值
			RepeatInto[E](d[0:m], defaultValue, m)
		} else if n < 0 {
			// 右边留空
			// 1. copy从0开始的全部数据到目标切片的length-m
			copy(d[0:length-m], S[m:length])
			// 2. 前部length-m~length赋予默认值
			RepeatInto[E](d[length-m:length], defaultValue, m)
		}
		return d
	}
	for i, _ := range S {
		x := w.At(i)
		pos := int(x)
		if DTypeIsNaN(x) || i-pos >= length || i-pos < 0 {
			d[i] = defaultValue
			continue
		}
		d[i] = S[i-pos]
	}
	return d
}

// N为常量常量, copy处理, v3的简化版, 可读性不高
func v4Shift[E BaseType](S []E, N any) []E {
	length := len(S)
	w := Any2Window[DType](N)
	defaultValue := TypeDefault[E]()
	d := make([]E, length)
	if w.IsConst() {
		// 如果参数是常量
		n := int(w.C)
		m := AbsInt(n)
		if m >= length {
			// 如果n大于S长度, 则返回空
			RepeatInto(d, defaultValue, length)
			return d
		}
		pos := 0
		fixed := 0
		if n < 0 {
			pos = m
			fixed = length - m
		}
		// 分两段操作
		// 1. copy源切片到目标切片
		copy(d[m-pos:length-pos], S[pos:pos+length-m])
		// 2. 空余位置填充默认值
		RepeatInto[E](d[fixed:fixed+m], defaultValue, m)
		return d
	}
	for i, _ := range S {
		x := w.At(i)
		pos := int(x)
		if DTypeIsNaN(x) || i-pos >= length || i-pos < 0 {
			d[i] = defaultValue
			continue
		}
		d[i] = S[i-pos]
	}
	return d
}

//// ShiftN series切片, 使用可选的时间频率按所需的周期数移动索引
//// Deprecated: 不推荐使用
//func ShiftN[T BaseType](S []T, periods int) []T {
//	d := slices.Clone(S)
//	if periods == 0 {
//		return d
//	}
//
//	values := d
//	var (
//		naVals []T
//		dst    []T
//		src    []T
//	)
//
//	if shlen := int(math.Abs(float64(periods))); shlen < len(values) {
//		if periods > 0 {
//			naVals = values[:shlen]
//			dst = values[shlen:]
//			src = values
//		} else {
//			naVals = values[len(values)-shlen:]
//			dst = values[:len(values)-shlen]
//			src = values[shlen:]
//		}
//		copy(dst, src)
//	} else {
//		naVals = values
//	}
//	for i := range naVals {
//		naVals[i] = TypeDefault[T]()
//	}
//	_ = naVals
//	return d
//}

// Where 返回根据“条件”从“x”或“y”中选择的元素
// 这里先实现一个简单的, 留给于总重构
// params只支持两个默认值x和y, 如果condition为true返回x, 否则返回y
// condition和param都可能是基础数据类型,也可能是一个slice, 并且长度可能不一致
// 直接写成序列版本, 可能更简单
func Where[T StatType](condition []T, x, y []T) []T {
	// 第一步, 找出最长的
	clen := len(condition)
	xlen := len(x)
	ylen := len(y)
	// 第二步, 找出最大长度
	c := []float64{float64(clen), float64(xlen), float64(ylen)}
	maxLength := int(Max(c))

	// 处理默认值
	defaultValue := TypeDefault[T]()
	// 对齐所有长度
	if clen < maxLength {
		condition = Align(condition, defaultValue, maxLength)
	}
	if xlen < maxLength {
		x = Align(x, defaultValue, maxLength)
	}
	if ylen < maxLength {
		y = Align(y, defaultValue, maxLength)
	}
	// 初始化返回值
	d := make([]T, maxLength)
	for i := 0; i < maxLength; i++ {
		// NaN也被认为是真
		if condition[i] != 0 {
			d[i] = x[i]
		} else {
			d[i] = y[i]
		}
	}
	return d
}

// Diff 元素的第一个离散差
//
//	n默认是1
func Diff[E Number](S []E, n int) []E {
	return v4Diff[E](S, n)
}

// v1Diff 元素的第一个离散差
//
//	First discrete difference of element.
//	Calculates the difference of a {klass} element compared with another
//	element in the {klass} (default is element in previous row).
func v1Diff[T Number](s []T, param any) []T {
	blocks := Rolling[T](s, param)
	var d []T
	var front = TypeDefault[T]()
	for _, block := range blocks {
		vs := block
		vl := len(block)
		if vl == 0 {
			d = append(d, TypeDefault[T]())
			continue
		}
		vf := vs[0]
		vc := vs[vl-1]
		if DTypeIsNaN(Any2DType(vc)) || DTypeIsNaN(Any2DType(front)) {
			front = vf
			d = append(d, TypeDefault[T]())
			continue
		}
		diff := vc - front
		d = append(d, diff)
		front = vf
	}

	return d
}

// Deprecated: 推荐使用Diff [wangfeng on 2024/2/22 17:51]
func V2Diff[T BaseType](s []T, param any) []T {
	return v2Diff[T](s, param)
}

func v2Diff[T BaseType](s []T, param any) []T {
	var d any
	switch vs := any(s).(type) {
	case []float32:
		d = v1Diff(vs, param)
	case []float64:
		d = v1Diff(vs, param)
	case []int:
		d = v1Diff(vs, param)
	case []int8:
		d = v1Diff(vs, param)
	case []int16:
		d = v1Diff(vs, param)
	case []int32:
		d = v1Diff(vs, param)
	case []int64:
		d = v1Diff(vs, param)
	//case []uint, []uint8, []uint16, []uint32, []uint64, []uintptr:
	//	d = xv
	default:
		// 其它类型原样返回
		panic(TypeError(vs))
	}

	return d.([]T)
}

// 最原始的算法, 只支持向右滑动
func v3Diff[E Number](S []E, n int) []E {
	length := len(S)
	d := make([]E, length)
	offset := AbsInt(n)
	defaultValue := TypeDefault[E]()
	for i, _ := range S[:length-offset] {
		d[i] = S[i+offset] - S[i]
	}
	for i := length - offset; i < length; i++ {
		d[i] = defaultValue
	}
	return d
}

func v4Diff[E Number](S []E, n int) []E {
	d := v3Shift(S, n)
	SubInplace(d, S)
	return d
}

// 支持向左向右两个方向滑动
func v5Diff[E Number](S []E, n int) []E {
	d := v3Shift(S, n)
	for i, _ := range S {
		d[i] -= S[i]
	}
	return d
}

func v6Diff[E Number](S []E, n int) []E {
	arr := ndarray[E](S)
	d := arr.v1Rolling(n, func(index int, v E) E {
		return v - S[index]
	})
	return d
}

func v7Diff[E Number](S []E, n int) []E {
	arr := ndarray[E](S)
	d := arr.v2Rolling(n, func(index int, v E) E {
		return v - S[index]
	})
	return d
}

func v8Diff[E Number](S []E, n int) []E {
	length := len(S)
	d := make([]E, length)
	window := Any2Window[DType](n)
	defaultValue := TypeDefault[E]()
	for i := 0; i < length; i++ {
		val := S[i]
		period := window.At(i)
		if DTypeIsNaN(period) {
			val = defaultValue
		} else {
			newIndex := i - int(period)
			if newIndex < 0 || newIndex >= length {
				val = defaultValue
			} else {
				val = S[newIndex] - val
			}
		}
		d[i] = val
	}
	return d
}
