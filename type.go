package num

import (
	"math/big"
	"reflect"

	"github.com/quant1x/num/x64"
)

type u8 uint8
type u16 uint16
type u32 uint32
type u64 uint64
type f32 float32
type f64 float64

// Signed is a constraint that permits any signed integer type.
// If future releases of Go add new predeclared signed integer types,
// this constraint will be modified to include them.
type Signed interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

// Unsigned is a constraint that permits any unsigned integer type.
// If future releases of Go add new predeclared unsigned integer types,
// this constraint will be modified to include them.
type Unsigned interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// Integer is a constraint that permits any integer type.
// If future releases of Go add new predeclared integer types,
// this constraint will be modified to include them.
type Integer interface {
	Signed | Unsigned
}

// Float is a constraint that permits any floating-point type.
// If future releases of Go add new predeclared floating-point types,
// this constraint will be modified to include them.
type Float interface {
	~float32 | ~float64
}

// Complex is a constraint that permits any complex numeric type.
// If future releases of Go add new predeclared complex numeric types,
// this constraint will be modified to include them.
type Complex interface {
	~complex64 | ~complex128
}

// Ordered is a constraint that permits any ordered type: any type
// that supports the operators < <= >= >.
// If future releases of Go add new ordered types,
// this constraint will be modified to include them.
type Ordered interface {
	Integer | Float | ~string
}

// NumberOfCPUBitsRelated The number of CPU bits is related
// Deprecated: 不推荐使用
type NumberOfCPUBitsRelated interface {
	~int | ~uint | ~uintptr
}

// /*nil, */ int8, uint8, int16, uint16, int32, uint32, int64, uint64, int, uint, float32, float64 , bool, string
// ~int8 | ~uint8 | ~int16 | ~uint16 | ~int32 | ~uint32 | ~int64 | ~uint64 | ~int | ~uint | ~float32 | ~float64 | ~bool | ~string
// uintptr

// BaseType 基础类型
type BaseType interface {
	Integer | Float | ~string | ~bool
}

// GenericType Series支持的所有类型
// Deprecated: 不推荐使用
type GenericType interface {
	~bool | ~int32 | ~int64 | ~int | ~float32 | ~float64 | ~string
}

// StatType 可以统计的类型
// Deprecated: 不推荐使用
type StatType interface {
	~int32 | ~int64 | ~float32 | ~float64
}

type BigFloat = big.Float // 预留将来可能扩展float

// Deprecated: 不推荐使用
type Number8 interface {
	~int8 | ~uint8
}

// Deprecated: 不推荐使用
type Number16 interface {
	~int16 | ~uint16
}

// Deprecated: 不推荐使用
type Number32 interface {
	~int32 | ~uint32 | float32
}

// Deprecated: 不推荐使用
type Number64 interface {
	~int64 | ~uint64 | float64 | int | uint
}

// Deprecated: 已弃用
type MoveType interface {
	StatType | ~bool | ~string
}

// Number int和uint的长度取决于CPU是多少位
type Number interface {
	Integer | Float
}

// TypeDefault 设定泛型默认值, 0或者NaN
func TypeDefault[T BaseType]() T {
	var d any
	var t T
	switch any(t).(type) {
	case int8, uint8, int16, uint16, uint32, uint64, int, uint, uintptr:
		d = t
	case int32:
		d = Int32NaN
	case int64:
		d = Int64NaN
	case float32:
		d = __nilToFloat32
	case float64:
		d = __nilToFloat64
	case bool:
		d = BoolNaN
	case string:
		d = StringNaN
	default:
		d = t
	}

	return d.(T)
}

// any转number
func valueToNumber[T Number](v any, nil2t T, bool2t func(b bool) T, string2t func(s string, v any) T) T {
	switch val := v.(type) {
	case nil: // 这个地方判断nil值
		return nil2t
	case int8:
		return T(val)
	case uint8:
		return T(val)
	case int16:
		return T(val)
	case uint16:
		return T(val)
	case int32:
		return T(val)
	case uint32:
		return T(val)
	case int64:
		return T(val)
	case uint64:
		return T(val)
	case int:
		return T(val)
	case uint:
		return T(val)
	case uintptr:
		return T(val)
	case float32:
		return T(val)
	case float64:
		return T(val)
	case bool:
		return bool2t(val)
	case string:
		return string2t(val, v)
	case *int8:
		return T(*val)
	case *uint8:
		return T(*val)
	case *int16:
		return T(*val)
	case *uint16:
		return T(*val)
	case *int32:
		return T(*val)
	case *uint32:
		return T(*val)
	case *int64:
		return T(*val)
	case *uint64:
		return T(*val)
	case *int:
		return T(*val)
	case *uint:
		return T(*val)
	case *uintptr:
		return T(*val)
	case *float32:
		return T(*val)
	case *float64:
		return T(*val)
	case *bool:
		return bool2t(*val)
	case *string:
		return string2t(*val, v)
	default:
		panic(TypeError(v))
	}
}

// any转number, 推导参数v的类型
func __anyToNumber[T Number](v any) T {
	switch val := v.(type) {
	case nil: // 这个地方判断nil值
		return TypeDefault[T]()
	case int8:
		return T(val)
	case *int8:
		return T(*val)
	case uint8:
		return T(val)
	case *uint8:
		return T(*val)
	case int16:
		return T(val)
	case *int16:
		return T(*val)
	case uint16:
		return T(val)
	case *uint16:
		return T(*val)
	case int32:
		return T(val)
	case *int32:
		return T(*val)
	case uint32:
		return T(val)
	case *uint32:
		return T(*val)
	case int64:
		return T(val)
	case *int64:
		return T(*val)
	case uint64:
		return T(val)
	case *uint64:
		return T(*val)
	case int:
		return T(val)
	case *int:
		return T(*val)
	case uint:
		return T(val)
	case *uint:
		return T(*val)
	case uintptr:
		return T(val)
	case *uintptr:
		return T(*val)
	case float32:
		return T(val)
	case *float32:
		return T(*val)
	case float64:
		return T(val)
	case *float64:
		return T(*val)
	case bool:
		return T(BoolToInt(val))
	case *bool:
		return T(BoolToInt(*val))
	case string:
		vt := ParseFloat64(val, v)
		if Float64IsNaN(vt) {
			td := T(0)
			if !reflect.ValueOf(td).CanFloat() {
				return td
			}
		}
		return T(vt)
	case *string:
		vt := ParseFloat64(*val, v)
		if Float64IsNaN(vt) {
			td := T(0)
			if !reflect.ValueOf(td).CanFloat() {
				return td
			}
		}
		return T(vt)
	default:
		panic(TypeError(v))
	}
}

// AnyToGeneric any转其它类型, 推导T的类型
// 支持3个方向: any到number, any到bool, any到string
func AnyToGeneric[T BaseType](v any) T {
	var d any
	var to T
	switch any(to).(type) {
	case int8:
		d = __anyToNumber[int8](v)
	case uint8:
		d = __anyToNumber[uint8](v)
	case int16:
		d = __anyToNumber[int16](v)
	case uint16:
		d = __anyToNumber[uint16](v)
	case int32:
		d = __anyToNumber[int32](v)
	case uint32:
		d = __anyToNumber[uint32](v)
	case int64:
		d = __anyToNumber[int64](v)
	case uint64:
		d = __anyToNumber[uint64](v)
	case int:
		d = __anyToNumber[int](v)
	case uint:
		d = __anyToNumber[uint](v)
	case uintptr:
		d = __anyToNumber[uintptr](v)
	case float32:
		d = __anyToNumber[float32](v)
	case float64:
		d = __anyToNumber[float64](v)
	case bool:
		d = AnyToBool(v)
	case string:
		d = AnyToString(v)
	case []int8, []uint8, []int16, []uint16, []int32, []uint32, []int64, []uint64, []int, []uint, []uintptr, []float32, []float64:
		// 什么也不处理, 给个默认值
		d = to
	case []bool:
		d = to
	case []string:
		d = to
	default:
		panic(TypeError(v))
	}
	return d.(T)
}

// GenericParse 泛型解析
func GenericParse[T BaseType](text string) T {
	return AnyToGeneric[T](text)
}

type DType = float64

// NaN DType
func NaN() DType {
	return Float64NaN()
}

// DTypeIsNaN 判断DType是否NaN
func DTypeIsNaN(d DType) bool {
	return Float64IsNaN(d)
}

// Slice2DType 切片转DType
func Slice2DType(v any) []DType {
	return SliceToFloat64(v)
}

// Any2DType any转DType
func Any2DType(v any) DType {
	return AnyToFloat64(v)
}

// DType2Int DType切片转int32切片
func DType2Int(d []DType) []int32 {
	return x64.ToInt32(d)
}

// Type is a convenience alias that can be used for a more type safe way of
// reason and use Series types.
//type Type = reflect.Kind

//var (
//	sKindInvalid       = "invalid"
//	sKindBool          = "bool"
//	sKindInt           = "int"
//	sKindInt8          = "int8"
//	sKindInt16         = "int16"
//	sKindInt32         = "int32"
//	sKindInt64         = "int64"
//	sKindUint          = "uint"
//	sKindUint8         = "uint8"
//	sKindUint16        = "uint16"
//	sKindUint32        = "uint32"
//	sKindUint64        = "uint64"
//	sKindUintptr       = "uintptr"
//	sKindFloat32       = "float32"
//	sKindFloat64       = "float64"
//	sKindComplex64     = "complex64"
//	sKindComplex128    = "complex128"
//	sKindArray         = "array"
//	sKindChan          = "chan"
//	sKindFunc          = "func"
//	sKindInterface     = "interface"
//	sKindMap           = "map"
//	sKindPointer       = "ptr"
//	sKindSlice         = "slice"
//	sKindString        = "string"
//	sKindUnsafePointer = "unsafe.Pointer"
//	// 缓存Kind对应关系
//	mapKind = map[string]reflect.Kind{
//		sKindInvalid:       reflect.Invalid,
//		sKindBool:          reflect.Bool,
//		sKindInt:           reflect.Int,
//		sKindInt8:          reflect.Int8,
//		sKindInt16:         reflect.Int16,
//		sKindInt32:         reflect.Int32,
//		sKindInt64:         reflect.Int64,
//		sKindUint:          reflect.Uint,
//		sKindUint8:         reflect.Uint8,
//		sKindUint16:        reflect.Uint16,
//		sKindUint32:        reflect.Uint32,
//		sKindUint64:        reflect.Uint64,
//		sKindUintptr:       reflect.Uintptr,
//		sKindFloat32:       reflect.Float32,
//		sKindFloat64:       reflect.Float64,
//		sKindComplex64:     reflect.Complex64,
//		sKindComplex128:    reflect.Complex128,
//		sKindArray:         reflect.Array,
//		sKindChan:          reflect.Chan,
//		sKindFunc:          reflect.Func,
//		sKindInterface:     reflect.Interface,
//		sKindMap:           reflect.Map,
//		sKindPointer:       reflect.Pointer,
//		sKindSlice:         reflect.Slice,
//		sKindString:        reflect.String,
//		sKindUnsafePointer: reflect.UnsafePointer,
//	}
//)
//
//// 初始化全局的私有变量
//var (
//	rawBool     bool    = true
//	TypeBool            = reflect.TypeOf([]bool{})
//	rawInt32    int32   = int32(0)
//	typeInt32           = reflect.TypeOf([]int32{})
//	rawInt64    int64   = int64(0)
//	TypeInt64           = reflect.TypeOf([]int64{})
//	rawFloat32  float32 = float32(0)
//	TypeFloat32         = reflect.TypeOf([]float32{})
//	rawFloat64  float64 = float64(0)
//	TypeFloat64         = reflect.TypeOf([]float64{})
//	TypeString          = reflect.TypeOf([]string{})
//)
//
//// CheckoutRawType 从泛型检测出类型
//func v1CheckoutRawType(frame any) reflect.Kind {
//	ft := reflect.TypeOf(frame)
//	strType := ft.String()
//	pos := strings.LastIndexByte(strType, '[')
//	if pos < 0 {
//		return reflect.Invalid
//	}
//	strType = strType[pos+1:]
//	pos = strings.LastIndexByte(strType, ']')
//	if pos < 0 {
//		return reflect.Invalid
//	}
//	rawType := strings.TrimSpace(strType[:pos])
//	// 如果是0, 这个应该是个slice
//	if len(rawType) < 1 {
//		rawType = strings.TrimSpace(strType[pos+1:])
//		if len(rawType) < 1 {
//			return reflect.Invalid
//		}
//	}
//	if t, ok := mapKind[rawType]; ok {
//		return t
//	}
//	return reflect.Invalid
//}

// CheckoutRawType 从泛型检测出类型
func CheckoutRawType(frame any) reflect.Kind {
	typ := reflect.TypeOf(frame)
	switch typ.Kind() {
	case reflect.Slice, reflect.Array:
		return typ.Elem().Kind()
	}
	return reflect.Invalid
}
