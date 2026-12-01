package num

// Rolling 滑动窗口, 数据不足是用空数组占位
//
//	minPeriods 是可选的最小观测数:
//	  - 不传时与原先一致, 窗口不足（可用观测数 < 窗口长度）的位置返回空切片;
//	  - 传入时, 可用观测数 >= minPeriods 即可计算, 窗口不足时用已有观测（partial window）;
//	  - minPeriods <= 0 视为未设置; minPeriods > 窗口长度时不产生任何窗口。
func Rolling[E BaseType](S []E, N any, minPeriods ...int) [][]E {
	periods := toPeriods(N)
	if len(minPeriods) > 0 {
		periods.Min = minPeriods[0]
	}
	return v3Rolling(S, periods)
}

// toPeriods 把 Rolling 的窗口参数统一成 Periods。
func toPeriods(N any) Periods {
	switch win := N.(type) {
	case Window[DType]:
		return Periods{Array: win.V, N: win.C}
	case Periods:
		return win
	default:
		return AnyToPeriod(N)
	}
}

func v3Rolling[E BaseType](S []E, periods Periods) [][]E {
	blocks := make([][]E, len(S))
	for i := range S {
		n, ok := periods.v1At(i)
		if !ok {
			blocks[i] = []E{}
			continue
		}
		shift := int(n)
		start := i + 1 - shift
		if start < 0 {
			start = 0
		}
		blocks[i] = S[start : i+1]
	}
	return blocks
}

// RollingApply 泛型滑动窗口
//
//	滑动窗口参数N必须是数
func RollingApply[E BaseType](S []E, N any, apply func(N DType, values ...E) E) []E {
	return rollingApply[E](S, N, apply)
}

// 减少创建block, 增加一个回调函数
func rollingApply[E BaseType](S []E, N any, apply func(N DType, values ...E) E) []E {
	length := len(S)
	// 设定窗口
	var periods Periods
	switch win := N.(type) {
	case Window[DType]:
		periods.Array = win.V
		periods.N = win.C
	case Periods:
		periods = win
	default:
		periods = AnyToPeriod(win)
	}

	array := make([]E, length)
	defaultValue := TypeDefault[E]()
	for i := 0; i < length; i++ {
		n, ok := periods.At(i)
		if !ok {
			array[i] = defaultValue
			continue
		}
		shift := int(n)
		offset := i + 1
		start := offset - shift
		end := offset
		block := S[start:end]
		result := apply(n, block...)
		array[i] = result
	}
	return array
}

// Periods 周期
//
// Implementation note:
// Periods is an internal representation for per-position window lengths.
// Callers should prefer the public Rolling API to enable min_period semantics:
//
//	Rolling(S, N)            // original behavior
//	Rolling(S, N, minPeriod) // enable min_period
//
// Direct construction of Periods and passing it to Rolling still works but
// is considered an implementation detail.
type Periods struct {
	Array []DType
	N     DType
	// Min 最小需要的观察数 (min_periods)。默认 0 表示不检查最小值。
	Min int
}

// At 获取下标为i的元素
//
//	如果i超过切片V的长度, 则直接返回常量C
//	附带越界检查 boundaryExceeded
func (this Periods) At(i int) (n DType, good bool) {
	return this.v0At(i)
}

func (this Periods) v0At(i int) (n DType, good bool) {
	n = NaN()
	if i < len(this.Array) {
		n = this.Array[i]
	} else {
		n = this.N
	}
	offset := int(n)
	if DTypeIsNaN(n) || offset > i+1 || offset < 0 {
		good = false
	} else {
		good = true
	}
	return n, good
}

// At 获取下标为i的元素
//
//	如果i超过切片V的长度, 则直接返回常量C
//	附带越界检查 boundaryExceeded
func (this Periods) v1At(i int) (n DType, good bool) {
	// 获取原始窗口长度
	var orig DType
	if i < len(this.Array) {
		orig = this.Array[i]
	} else {
		orig = this.N
	}
	if DTypeIsNaN(orig) {
		return NaN(), false
	}
	if int(orig) < 0 {
		return NaN(), false
	}
	// 可用的观测数
	avail := i + 1
	window := int(orig)

	// 如果没有设置 Min (默认行为)，保留原先的逻辑：
	// 当 window > avail 时，视为不可用 (good = false)
	if this.Min <= 0 {
		if window > avail {
			return orig, false
		}
		return orig, true
	}

	// 当设置了 Min 时，允许在可用观测数 >= Min 的情况下进行计算，
	// 即使可用观测数小于完整窗口长度。
	if window > avail {
		// use available
		if avail >= this.Min {
			return DType(avail), true
		}
		return DType(avail), false
	}
	// window <= avail
	if window < this.Min {
		return orig, false
	}
	return orig, true
}

// IsConst 是否全部常量
func (this Periods) IsConst() bool {
	return len(this.Array) == 0 && this.N != 0
}

// AnyToPeriod any转周期
func AnyToPeriod(n any) Periods {
	var constant DType
	var array []DType
	switch m := n.(type) {
	case Periods:
		return m
	case float32:
		constant = DType(m)
	case float64:
		constant = DType(m)
	case int8:
		constant = DType(m)
	case uint8:
		constant = DType(m)
	case int16:
		constant = DType(m)
	case uint16:
		constant = DType(m)
	case int32:
		constant = DType(m)
	case uint32:
		constant = DType(m)
	case int64:
		constant = DType(m)
	case uint64:
		constant = DType(m)
	case int:
		constant = DType(m)
	case uint:
		constant = DType(m)
	case uintptr:
		constant = DType(m)
	case []float32:
		array = AnyToSlice[DType](m, len(m))
	case []float64:
		array = AnyToSlice[DType](m, len(m))
	case []int8:
		array = AnyToSlice[DType](m, len(m))
	case []uint8:
		array = AnyToSlice[DType](m, len(m))
	case []int16:
		array = AnyToSlice[DType](m, len(m))
	case []uint16:
		array = AnyToSlice[DType](m, len(m))
	case []int32:
		array = AnyToSlice[DType](m, len(m))
	case []uint32:
		array = AnyToSlice[DType](m, len(m))
	case []int64:
		array = AnyToSlice[DType](m, len(m))
	case []uint64:
		array = AnyToSlice[DType](m, len(m))
	case []int:
		array = AnyToSlice[DType](m, len(m))
	case []uint:
		array = AnyToSlice[DType](m, len(m))
	case []uintptr:
		array = AnyToSlice[DType](m, len(m))
	case DTypeArray:
		tmp := m.DTypes()
		array = AnyToSlice[DType](tmp, len(tmp))
	}
	return Periods{Array: array, N: constant}
}

// Window 参数N的新方式
//
// Deprecated: 推荐 Periods [wangfeng on 2024/2/26 09:50]
type Window[E Number] struct {
	V []E // 切片
	C E   // 常量
}

func Any2Window[E Number](n any) Window[E] {
	var constant E
	var array []E
	switch m := n.(type) {
	case Periods:
		return Window[E]{
			V: AnyToSlice[E](m.Array, len(m.Array)),
			C: E(m.N),
		}
	case float32:
		constant = E(m)
	case float64:
		constant = E(m)
	case int8:
		constant = E(m)
	case uint8:
		constant = E(m)
	case int16:
		constant = E(m)
	case uint16:
		constant = E(m)
	case int32:
		constant = E(m)
	case uint32:
		constant = E(m)
	case int64:
		constant = E(m)
	case uint64:
		constant = E(m)
	case int:
		constant = E(m)
	case uint:
		constant = E(m)
	case uintptr:
		constant = E(m)
	case []float32:
		array = AnyToSlice[E](m, len(m))
	case []float64:
		array = AnyToSlice[E](m, len(m))
	case []int8:
		array = AnyToSlice[E](m, len(m))
	case []uint8:
		array = AnyToSlice[E](m, len(m))
	case []int16:
		array = AnyToSlice[E](m, len(m))
	case []uint16:
		array = AnyToSlice[E](m, len(m))
	case []int32:
		array = AnyToSlice[E](m, len(m))
	case []uint32:
		array = AnyToSlice[E](m, len(m))
	case []int64:
		array = AnyToSlice[E](m, len(m))
	case []uint64:
		array = AnyToSlice[E](m, len(m))
	case []int:
		array = AnyToSlice[E](m, len(m))
	case []uint:
		array = AnyToSlice[E](m, len(m))
	case []uintptr:
		array = AnyToSlice[E](m, len(m))
	case DTypeArray:
		tmp := m.DTypes()
		array = AnyToSlice[E](tmp, len(tmp))
	}
	return Window[E]{V: array, C: constant}
}

// At 获取下标为i的元素
// 如果i超过切片V的长度, 则直接返回常量C
func (this Window[E]) At(i int) E {
	if i < len(this.V) {
		return this.V[i]
	}
	return this.C
}

// IsConst 是否全部常量
func (this Window[E]) IsConst() bool {
	return len(this.V) == 0 && this.C != 0
}

func RollingWindow(v []DType, c DType) Window[DType] {
	w := Window[DType]{
		V: v,
		C: c,
	}
	return w
}
