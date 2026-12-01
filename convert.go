package num

import (
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"

	"github.com/quant1x/num/x32"
	"github.com/quant1x/num/x64"
)

const (
	Nil2Bool              = false      // 空指针转bool
	BoolNaN               = false      // bool 无效值
	True2Bool             = true       // true转bool
	False2Bool            = false      // false 转bool
	True2Float32  float32 = float32(1) // true转float32
	False2Float32 float32 = float32(0) // false转float32

	StringBad2Bool   = false // 字符串解析bool异常
	StringTrue2Bool  = true  // 字符串true转bool
	StringFalse2Bool = false // 字符串false转bool
)

func StringIsTrue(s string) bool {
	switch s {
	case "true", "TRUE", "True":
		return true
	case "y", "Y", "yes", "Yes", "YES", "on", "On", "ON":
		return true
	case "1":
		return true
	case "真", "对", "好":
		return true
	default:
		return false
	}
}

func StringIsFalse(s string) bool {
	switch s {
	case "false", "FALSE", "False":
		return true
	case "n", "N", "no", "No", "NO", "off", "Off", "OFF":
		return true
	case "0":
		return true
	case "假", "错", "坏":
		return true
	default:
		return false
	}
}

func BoolToInt(b bool) int8 {
	if b {
		return int8(1)
	}
	return int8(0)
}

func BoolToInt32(b bool) int32 {
	if b {
		return True2Int32
	}
	return False2Int32
}

func BoolToInt64(b bool) int64 {
	if b {
		return True2Int64
	}
	return False2Int64
}

// BoolToFloat32 bool转float32
func BoolToFloat32(b bool) float32 {
	if b {
		return True2Float32
	}
	return False2Float32
}

// BoolToFloat64 bool转float64
func BoolToFloat64(b bool) float64 {
	if b {
		return True2Float64
	}
	return False2Float64
}

// BoolToString bool 转 string
func BoolToString(b bool) string {
	if b {
		return True2String
	}
	return False2String
}

// ParseBool 字符串转bool
//
//	任意组合的nan字符串都会被解析成NaN
func ParseBool(s string, v any) bool {
	defer func() {
		// 解析失败以后输出日志, 以备检查
		if err := recover(); err != nil {
			log.Printf("ParseBool %+v, error=%+v\n", v, err)
		}
	}()
	f, err := strconv.ParseBool(s)
	if err != nil {
		if IgnoreParseExceptions {
			f = Nil2Bool
		} else {
			_ = v.(float64) // Intentionally panic
		}
	}
	return f
}

// AnyToBool any转换bool
func AnyToBool(v any) bool {
	switch val := v.(type) {
	case nil:
		return Nil2Bool
	case *bool:
		if val == nil {
			return Nil2Bool
		}
		if *val == true {
			return True2Bool
		}
		return False2Bool
	case bool:
		if val == true {
			return True2Bool
		}
		return False2Bool
	case *int:
		if val == nil {
			return Nil2Bool
		}
		return integer2Bool[int](*val)
	case int:
		return integer2Bool[int](val)
	case *int64:
		if val == nil {
			return Nil2Bool
		}
		return integer2Bool[int64](*val)
	case int64:
		return integer2Bool[int64](val)
	case *float64:
		if val == nil {
			return Nil2Bool
		}
		return integer2Bool[float64](*val)
	case float64:
		return integer2Bool[float64](val)
	case *string:
		if val == nil {
			return Nil2Bool
		}
		if IsEmpty(*val) {
			return Nil2Bool
		}
		if StringIsTrue(*val) {
			return StringTrue2Bool
		} else if StringIsFalse(*val) {
			return StringFalse2Bool
		}
		f := ParseBool(*val, v)
		return f
	case string:
		if IsEmpty(val) {
			return Nil2Bool
		}
		if StringIsTrue(val) {
			return StringTrue2Bool
		} else if StringIsFalse(val) {
			return StringFalse2Bool
		}
		f := ParseBool(val, v)
		return f
	default:
		f := ParseBool(fmt.Sprintf("%v", v), v)
		return f
	}
}

func slice_any_to_bool[T Number](s []T) []bool {
	count := len(s)
	if count == 0 {
		return []bool{}
	}
	d := make([]bool, count)
	for idx, iv := range s {
		d[idx] = AnyToGeneric[bool](iv)
	}
	return d
}

// SliceToBool any输入只能是一维slice或者数组
func SliceToBool(v any) []bool {
	var vs []bool
	switch values := v.(type) {
	case []int8:
		return slice_any_to_bool(values)
	case []uint8:
		return slice_any_to_bool(values)
	case []int16:
		return slice_any_to_bool(values)
	case []uint16:
		return slice_any_to_bool(values)
	case []int32:
		return slice_any_to_bool(values)
	case []uint32:
		return slice_any_to_bool(values)
	case []int64:
		return slice_any_to_bool(values)
	case []uint64:
		return slice_any_to_bool(values)
	case []int:
		return slice_any_to_bool(values)
	case []uint:
		return slice_any_to_bool(values)
	case []float32: // 不能加速
		return slice_any_to_bool(values)
	case []float64: // 加速
		return x64.ToBool(values)
	case []bool:
		// 加速
		return values
	case []string:
		count := len(values)
		if count == 0 {
			return []bool{}
		}
		vs = make([]bool, count)
		for idx, iv := range values {
			vs[idx] = AnyToBool(iv)
		}
	default:
		panic(TypeError(v))
	}
	return []bool{}
}

const (
	MaxFloat32                  = float32(math.MaxFloat32)             // float32最大值
	MinFloat32                  = float32(math.SmallestNonzeroFloat32) // float32最小值
	StringTrue2Float32  float32 = float32(1)                           // 字符串true转float32
	StringFalse2Float32 float32 = float32(0)                           // 字符串false转float32
)

var (
	__nilToFloat32 = float32(math.NaN())
)

func Float32NaN() float32 {
	return float32(NaN())
}

// Float32IsNaN 判断float32是否NaN
func Float32IsNaN(f float32) bool {
	return Float64IsNaN(float64(f))
}

// 普通的处理方式, 将切片强制转换成float32
func sliceNumberToFloat32[T Number](s []T) []float32 {
	count := len(s)
	if count == 0 {
		return []float32{}
	}
	d := make([]float32, count)
	for idx, iv := range s {
		// 强制转换
		d[idx] = float32(iv)
	}
	return d
}

// SliceToFloat32 any输入只能是一维slice或者数组
func SliceToFloat32(v any) []float32 {
	var vs []float32
	switch values := v.(type) {
	case []int8:
		return sliceNumberToFloat32(values)
	case []uint8:
		return sliceNumberToFloat32(values)
	case []int16:
		return sliceNumberToFloat32(values)
	case []uint16:
		return sliceNumberToFloat32(values)
	case []int32: // 加速
		return x32.FromInt32(values)
	case []uint32:
		return sliceNumberToFloat32(values)
	case []int64: // 加速
		return x32.FromInt64(values)
	case []uint64:
		return sliceNumberToFloat32(values)
	case []int:
		return sliceNumberToFloat32(values)
	case []uint:
		return sliceNumberToFloat32(values)
	case []float32: // 克隆
		//return slices.Clone(values)
		return values
	case []float64: // 加速
		return x32.FromFloat64(values)
	case []bool:
		count := len(values)
		if count == 0 {
			return []float32{}
		}
		// 加速
		return x32.FromBool(values)
	case []string:
		count := len(values)
		if count == 0 {
			return []float32{}
		}
		vs = make([]float32, count)
		for idx, iv := range values {
			vs[idx] = float32(AnyToFloat64(iv))
		}
	default:
		panic(TypeError(v))
	}
	return []float32{}
}

// ParseFloat32 字符串转float32
func ParseFloat32(s string, v any) float32 {
	defer func() {
		// 解析失败以后输出日志, 以备检查
		if err := recover(); err != nil {
			log.Printf("ParseFloat32 %+v, error=%+v\n", v, err)
		}
	}()

	if IsEmpty(s) {
		// TODO:NaN是针对64位, 这样直接转换应该有问题, 需要进一步确认
		return __nilToFloat32
	}
	if StringIsTrue(s) {
		return StringTrue2Float32
	} else if StringIsFalse(s) {
		return StringFalse2Float32
	}

	f, err := strconv.ParseFloat(s, 32)
	if err == nil {
		return float32(f)
	}
	if IgnoreParseExceptions {
		return __nilToFloat32
	}
	_ = v.(float32) // Intentionally panic
	return __nilToFloat32
}

func AnyToFloat32(v any) float32 {
	if vv, ok := ExtractValueFromPointer(v); ok {
		v = vv
	}

	f := valueToNumber(v, __nilToFloat32, BoolToFloat32, ParseFloat32)
	return f
}

const (
	MaxFloat64          float64 = float64(math.MaxFloat64)             // float64最大值
	MinFloat64          float64 = float64(math.SmallestNonzeroFloat64) // float64最小值
	True2Float64        float64 = float64(1)                           // true转float64
	False2Float64       float64 = float64(0)                           // false转float64
	StringNil2Float     float64 = float64(0)                           // deprecated: 字符串空指针转float64
	StringBad2Float     float64 = float64(0)                           // deprecated: 字符串解析float64异常
	StringTrue2Float64  float64 = float64(1)                           // 字符串true转float64
	StringFalse2Float64 float64 = float64(0)                           // 字符串false转float64
)

var (
	__nilToFloat64 = math.NaN()
)

// Float64NaN returns an IEEE 754 “not-a-number” value.
func Float64NaN() float64 {
	return math.NaN()
}

// Float64IsNaN 判断float64是否NaN
func Float64IsNaN(f float64) bool {
	return math.IsNaN(f) || math.IsInf(f, 0)
}

// number类型切片转成float64切片
func sliceNumberToFloat64[T Number](s []T) []float64 {
	count := len(s)
	if count == 0 {
		return []float64{}
	}
	d := make([]float64, count)
	for idx, iv := range s {
		d[idx] = float64(iv)
	}
	return d
}

// ParseFloat64 字符串转float64
// 任意组合的nan字符串都会被解析成NaN
func ParseFloat64(s string, v any) float64 {
	defer func() {
		// 解析失败以后输出日志, 以备检查
		if err := recover(); err != nil {
			log.Printf("ParseFloat64 %+v, error=%+v\n", v, err)
		}
	}()
	if IsEmpty(s) {
		return __nilToFloat64
	}
	if StringIsTrue(s) {
		return StringTrue2Float64
	} else if StringIsFalse(s) {
		return StringFalse2Float64
	}
	f, err := strconv.ParseFloat(s, 64)
	if err == nil {
		return f
	}
	if IgnoreParseExceptions {
		return __nilToFloat64
	}
	_ = v.(float64) // Intentionally panic
	return __nilToFloat64
}

func AnyToFloat64(v any) float64 {
	if vv, ok := ExtractValueFromPointer(v); ok {
		v = vv
	}

	f := valueToNumber(v, __nilToFloat64, BoolToFloat64, ParseFloat64)
	return f
}

// SliceToFloat64 any输入只能是一维slice或者数组
func SliceToFloat64(v any) []float64 {
	switch values := v.(type) {
	case []int8:
		return sliceNumberToFloat64(values)
	case []uint8:
		return sliceNumberToFloat64(values)
	case []int16:
		return sliceNumberToFloat64(values)
	case []uint16:
		return sliceNumberToFloat64(values)
	case []int32: // 加速
		return x64.FromInt32(values)
	case []uint32:
		return sliceNumberToFloat64(values)
	case []int64: // 加速
		return x64.FromInt64(values)
	case []uint64:
		return sliceNumberToFloat64(values)
	case []int:
		return sliceNumberToFloat64(values)
	case []uint:
		return sliceNumberToFloat64(values)
	case []float32: // 加速
		return x64.FromFloat32(values)
	case []float64: // 克隆
		//return slices.Clone(values)
		return values
	case []bool:
		count := len(values)
		if count == 0 {
			return []float64{}
		}
		// 加速
		return x64.FromBool(values)
	case []string:
		count := len(values)
		if count == 0 {
			return []float64{}
		}
		vs := make([]float64, count)
		for idx, iv := range values {
			vs[idx] = AnyToFloat64(iv)
		}
		return vs
	default:
		panic(TypeError(values))
	}
}

const (
	MaxInt32          = int32(math.MaxInt32)
	MinInt32          = int32(math.MinInt32)
	Nil2Int32         = int32(0) // 空指针转int32
	Int32NaN          = int32(0) // int32 无效值
	True2Int32        = int32(1) // true转int32
	False2Int32       = int32(0) // false 转int32
	StringBad2Int32   = int32(0) // 字符串解析int32异常
	StringTrue2Int32  = int32(1) // 字符串true转int32
	StringFalse2Int32 = int32(0) // 字符串false转int32
)

// ParseInt32 解析int字符串, 尝试解析10进制和16进制
func ParseInt32(s string, v any) int32 {
	defer func() {
		// 解析失败以后输出日志, 以备检查
		if err := recover(); err != nil {
			log.Printf("ParseInt32 %+v, error=%+v\n", v, err)
		}
	}()
	if IsEmpty(s) {
		return Nil2Int32
	}
	if StringIsTrue(s) {
		return StringTrue2Int32
	} else if StringIsFalse(s) {
		return StringFalse2Int32
	}
	if StringIsNaN(s) {
		return StringFalse2Int32
	}
	i, err := strconv.ParseInt(s, 10, 32)
	if err == nil {
		return int32(i)
	}
	// 解析失败继续解析16进制
	i, err = strconv.ParseInt(s, 16, 32)
	if err == nil {
		return int32(i)
	}
	log.Printf("%s, error=%+v\n", s, err)
	if IgnoreParseExceptions {
		i = int64(StringBad2Int32)
	} else {
		_ = v.(int32) // Intentionally panic
	}
	return int32(i)
}

func int32ToString(v int32) string {
	if Float64IsNaN(float64(v)) {
		return StringNaN
	}
	return fmt.Sprint(v)
}

// AnyToInt32 any转换int32
func AnyToInt32(v any) int32 {
	if vv, ok := ExtractValueFromPointer(v); ok {
		v = vv
	}

	f := valueToNumber[int32](v, Nil2Int32, BoolToInt32, ParseInt32)
	return f
}

// SliceFloatToInt32 浮点转int32
func SliceFloatToInt32[T Float](x []T) []int32 {
	switch values := any(x).(type) {
	case []float32:
		return x32.ToInt32(values)
	case []float64:
		return x64.ToInt32(values)
	}
	// 不可能走到这里
	return []int32{}
}

const (
	MaxInt64          = int64(math.MaxInt64)
	MinInt64          = int64(math.MinInt64)
	Nil2Int64         = int64(0) // 空指针转int64
	Int64NaN          = int64(0) // int64 无效值
	True2Int64        = int64(1) // true转int64
	False2Int64       = int64(0) // false 转int64
	StringBad2Int64   = int64(0) // 字符串解析int64异常
	StringTrue2Int64  = int64(1) // 字符串true转int64
	StringFalse2Int64 = int64(0) // 字符串false转int64
)

// ParseInt64 解析int字符串, 尝试解析10进制和16进制
func ParseInt64(s string, v any) int64 {
	defer func() {
		// 解析失败以后输出日志, 以备检查
		if err := recover(); err != nil {
			log.Printf("ParseInt64 %+v, error=%+v\n", v, err)
		}
	}()
	if IsEmpty(s) {
		return Nil2Int64
	}
	if StringIsTrue(s) {
		return StringTrue2Int64
	} else if StringIsFalse(s) {
		return StringFalse2Int64
	}
	if StringIsNaN(s) {
		return StringFalse2Int64
	}
	i, err := strconv.ParseInt(s, 10, 64)
	if err == nil {
		return i
	}
	// 解析失败继续解析16进制
	i, err = strconv.ParseInt(s, 16, 64)
	if err == nil {
		return i
	}
	log.Printf("%s, error=%+v\n", s, err)
	if IgnoreParseExceptions {
		i = StringBad2Int64
	} else {
		_ = v.(int64) // Intentionally panic
	}
	return i
}

func int64ToString(v int64) string {
	if Float64IsNaN(float64(v)) {
		return StringNaN
	}
	return fmt.Sprint(v)
}

// AnyToInt64 any转换int64
func AnyToInt64(v any) int64 {
	if vv, ok := ExtractValueFromPointer(v); ok {
		v = vv
	}

	f := valueToNumber[int64](v, Nil2Int64, BoolToInt64, ParseInt64)
	return f
}

// SliceFloatToInt64 浮点转int64
func SliceFloatToInt64[T Float](x []T) []int64 {
	switch values := any(x).(type) {
	case []float32:
		return x32.ToInt64(values)
	case []float64:
		return x64.ToInt64(values)
	}
	// 不可能走到这里
	return []int64{}
}

func integer2Bool[T Number](v T) bool {
	if v != 0 {
		return true
	}
	return false
}

// number类型切片转换
func sliceNumberConvert[F Number, T Number](s []F) []T {
	count := len(s)
	if count == 0 {
		return []T{}
	}
	d := make([]T, count)
	for idx, iv := range s {
		d[idx] = T(iv)
	}
	return d
}

// SliceToInts any输入只能是一维slice或者数组
func SliceToInts(v any) []int {
	switch values := v.(type) {
	case []int8:
		return sliceNumberConvert[int8, int](values)
	case []uint8:
		return sliceNumberConvert[uint8, int](values)
	case []int16:
		return sliceNumberConvert[int16, int](values)
	case []uint16:
		return sliceNumberConvert[uint16, int](values)
	case []int32:
		return sliceNumberConvert[int32, int](values)
	case []uint32:
		return sliceNumberConvert[uint32, int](values)
	case []int64:
		return sliceNumberConvert[int64, int](values)
	case []uint64:
		return sliceNumberConvert[uint64, int](values)
	case []int:
		return sliceNumberConvert[int, int](values)
	case []uint:
		return sliceNumberConvert[uint, int](values)
	case []uintptr:
		return sliceNumberConvert[uintptr, int](values)
	case []float32:
		return sliceNumberConvert[float32, int](values)
	case []float64:
		return sliceNumberConvert[float64, int](values)
	case []bool:
		count := len(values)
		if count == 0 {
			return []int{}
		}
		vs := make([]int, count)
		for idx, iv := range values {
			vs[idx] = AnyToGeneric[int](iv)
		}
		return vs
	case []string:
		count := len(values)
		if count == 0 {
			return []int{}
		}
		vs := make([]int, count)
		for idx, iv := range values {
			vs[idx] = AnyToGeneric[int](iv)
		}
		return vs
	default:
		panic(TypeError(values))
	}
}

const (
	StringNaN    = "NaN"   // 字符串NaN
	Nil2String   = "NaN"   // nil指针转string
	True2String  = "true"  // true转string
	False2String = "false" // false转string
)

var (
	// PossibleNaOfString 有可能出现的NaN字符串的全部选项
	PossibleNaOfString = []string{"NA", "NaN", "nan", "<nil>"}
)

// IsEmpty Code to test if string is empty
func IsEmpty(s string) bool {
	if strings.TrimSpace(s) == "" {
		return true
	} else {
		return false
	}
}

// StringIsNaN 判断字符串是否NaN
func StringIsNaN(s string) bool {
	s = strings.TrimSpace(s)
	if strings.ToLower(s) == "nan" {
		return true
	}
	return false
}

func __anyToString(v any) string {
	switch val := v.(type) {
	case nil:
		return Nil2String
	case int8:
		return strconv.FormatInt(int64(val), 10)
	case uint8:
		return strconv.FormatUint(uint64(val), 10)
	case int16:
		return strconv.FormatInt(int64(val), 10)
	case uint16:
		return strconv.FormatUint(uint64(val), 10)
	case int32:
		return strconv.FormatInt(int64(val), 10)
	case uint32:
		return strconv.FormatUint(uint64(val), 10)
	case int64:
		return strconv.FormatInt(int64(val), 10)
	case uint64:
		return strconv.FormatUint(uint64(val), 10)
	case int:
		return strconv.Itoa(val)
	case uint:
		return strconv.FormatUint(uint64(val), 10)
	case uintptr:
		return strconv.FormatUint(uint64(val), 10)
	case float32:
		return strconv.FormatFloat(float64(val), 'G', -1, 32)
	case float64:
		return strconv.FormatFloat(float64(val), 'G', -1, 64)
	case bool:
		return BoolToString(val)
	case string:
		return val
	default:
		log.Printf("%s, error=The type is not recognized\n", v)
		_ = v.(string) // Intentionally panic
		return Nil2String
	}
}

func __printString(v any) string {
	switch val := v.(type) {
	case nil:
		return Nil2String
	case int8:
		return strconv.FormatInt(int64(val), 10)
	case uint8:
		return strconv.FormatUint(uint64(val), 10)
	case int16:
		return strconv.FormatInt(int64(val), 10)
	case uint16:
		return strconv.FormatUint(uint64(val), 10)
	case int32:
		return strconv.FormatInt(int64(val), 10)
	case uint32:
		return strconv.FormatUint(uint64(val), 10)
	case int64:
		return strconv.FormatInt(int64(val), 10)
	case uint64:
		return strconv.FormatUint(uint64(val), 10)
	case int:
		return strconv.Itoa(val)
	case uint:
		return strconv.FormatUint(uint64(val), 10)
	case uintptr:
		return strconv.FormatUint(uint64(val), 10)
	case float32: // python 8位, go 8位 ?
		//return fmt.Sprintf("%.7f", val)
		return strconv.FormatFloat(float64(val), 'G', -1, 32)
	case float64: // python 16位, go 16位 ?
		//return fmt.Sprintf("%.15f", val)
		return strconv.FormatFloat(float64(val), 'G', -1, 64)
	case bool:
		return BoolToString(val)
	case string:
		return val
	default:
		log.Printf("%s, error=The type is not recognized\n", v)
		_ = v.(string) // Intentionally panic
		return Nil2String
	}
}

// AnyToString any转string
func AnyToString(v any) string {
	if vv, ok := ExtractValueFromPointer(v); ok {
		v = vv
	}

	s := __anyToString(v)
	return s
}

func PrintString(v any) string {
	if vv, ok := ExtractValueFromPointer(v); ok {
		v = vv
	}

	s := __printString(v)
	return s
}

func slice_any_to_string[T BaseType](s []T) []string {
	count := len(s)
	if count == 0 {
		return []string{}
	}
	d := make([]string, count)
	for idx, iv := range s {
		d[idx] = AnyToGeneric[string](iv)
	}
	return d
}

// SliceToString any输入只能是一维slice或者数组
func SliceToString(v any) []string {
	switch values := v.(type) {
	case []int8:
		return slice_any_to_string(values)
	case []uint8:
		return slice_any_to_string(values)
	case []int16:
		return slice_any_to_string(values)
	case []uint16:
		return slice_any_to_string(values)
	case []int32:
		return slice_any_to_string(values)
	case []uint32:
		return slice_any_to_string(values)
	case []int64:
		return slice_any_to_string(values)
	case []uint64:
		return slice_any_to_string(values)
	case []int:
		return slice_any_to_string(values)
	case []uint:
		return slice_any_to_string(values)
	case []float32:
		return slice_any_to_string(values)
	case []float64:
		return slice_any_to_string(values)
	case []bool:
		return slice_any_to_string(values)
	case []string:
		return values
	default:
		panic(TypeError(v))
	}
}
