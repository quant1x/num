package num

import (
	"bytes"
	"fmt"
	"reflect"
	"runtime"

	"github.com/quant1x/num/internal/functions"
)

// SetAvx2Enabled 设定AVX2加速开关, 非线程安全
func SetAvx2Enabled(enabled bool) {
	functions.SetAcceleration(enabled)
}

// GetAvx2Enabled 获取avx2加速状态
func GetAvx2Enabled() bool {
	return functions.UseAVX2
}

var (
	IgnoreParseExceptions = true // 忽略解析异常
)

// ExtractValueFromPointer 从指针/地址提取值
// Extract value from pointer
func ExtractValueFromPointer(v any) (any, bool) {
	vv := reflect.ValueOf(v)
	if vv.Kind() == reflect.Pointer {
		if vv.IsNil() {
			return nil, true
		}
		ve := vv.Elem()
		return ve.Interface(), true
	}
	return v, false
}

// Array 获取any类型切片数据
type Array interface {
	Values() any // 保持原类型
}

// DTypeArray 获取DType切片的接口
type DTypeArray interface {
	DTypes() []DType // to dtype
}

// PanicTrace panic 堆栈信息
func PanicTrace(err interface{}) string {
	buf := new(bytes.Buffer)
	_, _ = fmt.Fprintf(buf, "%v\n", err)
	for i := 1; ; i++ {
		pc, file, line, ok := runtime.Caller(i)
		if !ok {
			break
		}
		_, _ = fmt.Fprintf(buf, "%s:%d (0x%x)\n", file, line, pc)
	}
	return buf.String()
}

// StringFormatter is used to convert a value
// into a string. Val can be nil or the concrete
// type stored by the series.
type StringFormatter func(val any) string

// DefaultFormatter will return a string representation
// of the data in a particular row.
func DefaultFormatter(v any) string {
	if v == nil {
		return StringNaN
	}
	return fmt.Sprintf("%v", v)
}

type ndarray[E BaseType] []E

func (this *ndarray[E]) Shift(n any) ndarray[E] {
	return Shift(*this, n)
}

// 切片边界检查
func (this *ndarray[E]) checkBoundary(index int) bool {
	length := len(*this)
	return index >= 0 && index < length
}

func (this *ndarray[E]) Rolling(n any, apply func(index int, v E) E) []E {
	return this.v2Rolling(n, apply)
}

func (this *ndarray[E]) v1Rolling(n any, apply func(index int, v E) E) []E {
	length := len(*this)
	d := make([]E, length)
	window := Any2Window[DType](n)
	defaultValue := TypeDefault[E]()
	for i, v := range *this {
		val := v
		period := window.At(i)
		if DTypeIsNaN(period) {
			val = defaultValue
		} else {
			newIndex := i - int(period)
			if newIndex < 0 || newIndex >= length {
				val = defaultValue
			} else {
				val = apply(i, (*this)[newIndex])
			}
		}
		d[i] = val
	}

	return d
}

func (this *ndarray[E]) v2Rolling(n any, apply func(index int, v E) E) []E {
	length := len(*this)
	d := make([]E, length)
	window := Any2Window[DType](n)
	defaultValue := TypeDefault[E]()
	for i := 0; i < length; i++ {
		val := (*this)[i]
		period := window.At(i)
		if DTypeIsNaN(period) {
			val = defaultValue
		} else {
			newIndex := i - int(period)
			if newIndex < 0 || newIndex >= length {
				val = defaultValue
			} else {
				val = apply(i, (*this)[newIndex])
			}
		}
		d[i] = val
	}

	return d
}

// AnyToSlice any转切片
//
//	如果a是基础类型, 就是repeat
//	如果a是切片, 就做对齐处理, 截断或者填充
func AnyToSlice[T BaseType](A any, N int) []T {
	var d any
	switch v := A.(type) {
	case nil:
		d = Repeat[T](TypeDefault[T](), N)
	case int8, uint8, int16, uint16, int32, uint32, int64, uint64, int, uint, float32, float64, bool, string:
		// 基础数据类型, 复制N次
		//d = Repeat[T](v.(T), n)
		x := AnyToGeneric[T](v)
		d = Repeat[T](x, N)
	case *int8, *uint8, *int16, *uint16, *int32, *uint32, *int64, *uint64, *int, *uint, *float32, *float64, *bool, *string:
		//value := reflect.ValueOf(v)
		//if value.Kind() == reflect.Pointer {
		//	v = value.Elem().Interface()
		//}
		// 基础数据类型, 复制N次
		x := AnyToGeneric[T](v)
		d = Repeat[T](x, N)
	case []T:
		// 类型相同
		d = Align(v, TypeDefault[T](), N)
	case []int8:
		sliceT := make([]T, len(v))
		for i := 0; i < len(v); i++ {
			sliceT[i] = AnyToGeneric[T](v[i])
		}
		d = Align[T](sliceT, TypeDefault[T](), N)
	case []uint8:
		sliceT := make([]T, len(v))
		for i := 0; i < len(v); i++ {
			sliceT[i] = AnyToGeneric[T](v[i])
		}
		d = Align[T](sliceT, TypeDefault[T](), N)
	case []int16:
		sliceT := make([]T, len(v))
		for i := 0; i < len(v); i++ {
			sliceT[i] = AnyToGeneric[T](v[i])
		}
		d = Align[T](sliceT, TypeDefault[T](), N)
	case []uint16:
		sliceT := make([]T, len(v))
		for i := 0; i < len(v); i++ {
			sliceT[i] = AnyToGeneric[T](v[i])
		}
		d = Align[T](sliceT, TypeDefault[T](), N)
	case []int32:
		sliceT := make([]T, len(v))
		for i := 0; i < len(v); i++ {
			sliceT[i] = AnyToGeneric[T](v[i])
		}
		d = Align[T](sliceT, TypeDefault[T](), N)
	case []uint32:
		sliceT := make([]T, len(v))
		for i := 0; i < len(v); i++ {
			sliceT[i] = AnyToGeneric[T](v[i])
		}
		d = Align[T](sliceT, TypeDefault[T](), N)
	case []int64:
		sliceT := make([]T, len(v))
		for i := 0; i < len(v); i++ {
			sliceT[i] = AnyToGeneric[T](v[i])
		}
		d = Align[T](sliceT, TypeDefault[T](), N)
	case []uint64:
		sliceT := make([]T, len(v))
		for i := 0; i < len(v); i++ {
			sliceT[i] = AnyToGeneric[T](v[i])
		}
		d = Align[T](sliceT, TypeDefault[T](), N)
	case []int:
		sliceT := make([]T, len(v))
		for i := 0; i < len(v); i++ {
			sliceT[i] = AnyToGeneric[T](v[i])
		}
		d = Align[T](sliceT, TypeDefault[T](), N)
	case []uint:
		sliceT := make([]T, len(v))
		for i := 0; i < len(v); i++ {
			sliceT[i] = AnyToGeneric[T](v[i])
		}
		d = Align[T](sliceT, TypeDefault[T](), N)
	case []uintptr:
		sliceT := make([]T, len(v))
		for i := 0; i < len(v); i++ {
			sliceT[i] = AnyToGeneric[T](v[i])
		}
		d = Align[T](sliceT, TypeDefault[T](), N)
	case []float32:
		sliceT := make([]T, len(v))
		for i := 0; i < len(v); i++ {
			sliceT[i] = AnyToGeneric[T](v[i])
		}
		d = Align[T](sliceT, TypeDefault[T](), N)
	case []float64:
		sliceT := make([]T, len(v))
		for i := 0; i < len(v); i++ {
			sliceT[i] = AnyToGeneric[T](v[i])
		}
		d = Align[T](sliceT, TypeDefault[T](), N)
	case []string:
		sliceT := make([]T, len(v))
		for i := 0; i < len(v); i++ {
			sliceT[i] = AnyToGeneric[T](v[i])
		}
		d = Align[T](sliceT, TypeDefault[T](), N)
	case []bool:
		sliceT := make([]T, len(v))
		for i := 0; i < len(v); i++ {
			sliceT[i] = AnyToGeneric[T](v[i])
		}
		d = Align[T](sliceT, TypeDefault[T](), N)
	//case []int8, []uint8, []int16, []uint16, []int32, []uint32, []int64, []uint64, []int, []uint, []uintptr, []float32, []float64, []bool, []string:
	//  // 效率不高
	//	// T和A类型不同
	//	//typ := reflect.TypeOf(v).Elem() //CheckoutRawType(v)
	//	var t0 T
	//	//ok := typ.ConvertibleTo(reflect.TypeOf(t0))
	//	typ := reflect.TypeOf(t0)
	//	var sliceT []T
	//	vs := reflect.ValueOf(v)
	//	if vs.Kind() == reflect.Slice || vs.Kind() == reflect.Array {
	//		sliceT = make([]T, vs.Len())
	//		for i := 0; i < vs.Len(); i++ {
	//			ev := vs.Index(i).Convert(typ).Interface()
	//			sliceT[i] = ev.(T)
	//		}
	//	}
	//	d = Align[T](sliceT, TypeDefault[T](), n)
	case Array:
		values := v.Values()
		d = AnyToSlice[T](values, N)
	default:
		panic(TypeError(A))
	}
	return d.([]T)
}
