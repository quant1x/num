package num

import (
	"fmt"
	"math"
	"math/rand"
	"slices"
	"sync"
	"testing"

	"github.com/quant1x/num/labs"
)

func Test_Align(t *testing.T) {
	xl := 5
	nl := xl + 10
	x := make([]float64, xl)
	for i := 0; i < xl; i++ {
		x[i] = rand.Float64()
	}
	y := Align[float64](x, __nilToFloat64, nl)
	fmt.Println(y)
}

func TestAlign(t *testing.T) {
	type args struct {
		x any
		a any
		n int
	}
	type testCase struct {
		Name     string
		Args     args
		Want     any
		TestFunc func(v any) any
	}
	tests := []testCase{
		{
			Name: "bool",
			Args: args{
				x: []bool{false, true},
				a: false,
				n: 5,
			},
			Want: []bool{false, true, false, false, false},
			TestFunc: func(v any) any {
				vs := v.(args)
				return Align(vs.x.([]bool), vs.a.(bool), vs.n)
			},
		},
		{
			Name: "string",
			Args: args{
				x: []string{"1", "2"},
				a: "x",
				n: 5,
			},
			Want: []string{"1", "2", "x", "x", "x"},
			TestFunc: func(v any) any {
				vs := v.(args)
				return Align(vs.x.([]string), vs.a.(string), vs.n)
			},
		},
		{
			Name: "float32",
			Args: args{
				x: []float32{-0.1, 1.0, -2.00, -3},
				a: Float32NaN(),
				n: 5,
			},
			Want: []float32{-0.1, 1.0, -2.00, -3, Float32NaN()},
			TestFunc: func(v any) any {
				vs := v.(args)
				return Align(vs.x.([]float32), vs.a.(float32), vs.n)
			},
		},
		{
			Name: "float64",
			Args: args{
				x: []float64{-0.1, 1.0, -2.00, -3},
				a: Float64NaN(),
				n: 4,
			},
			Want: []float64{-0.1, 1.0, -2.00, -3},
			TestFunc: func(v any) any {
				vs := v.(args)
				return Align(vs.x.([]float64), vs.a.(float64), vs.n)
			},
		},
		{
			Name: "float64-cut",
			Args: args{
				x: []float64{-0.1, 1.0, -2.00, -3},
				a: Float64NaN(),
				n: 3,
			},
			Want: []float64{-0.1, 1.0, -2.00},
			TestFunc: func(v any) any {
				vs := v.(args)
				return Align(vs.x.([]float64), vs.a.(float64), vs.n)
			},
		},
		{
			Name: "float64-fill",
			Args: args{
				x: []float64{-0.1, 1.0, -2.00, -3},
				a: Float64NaN(),
				n: 10,
			},
			Want: []float64{-0.1, 1.0, -2.00, -3, Float64NaN(), Float64NaN(), Float64NaN(), Float64NaN(), Float64NaN(), Float64NaN()},
			TestFunc: func(v any) any {
				vs := v.(args)
				return Align(vs.x.([]float64), vs.a.(float64), vs.n)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			if got := tt.TestFunc(tt.Args); !labs.DeepEqual(got, tt.Want) {
				t.Errorf("Align() = %v, want %v", got, tt.Want)
			}
		})
	}
}

const (
	benchAlignLength  = 5000
	benchAlignInitNum = 1000
)

var (
	testalignOnce    sync.Once
	testDataFloat32  []float32
	testDataFloat32y []float32
	testDataFloat64  []float64
	testDataFloat64y []float64
)

func initTestData() {
	testDataFloat32 = make([]float32, benchAlignInitNum)
	testDataFloat32y = make([]float32, benchAlignInitNum)
	testDataFloat64 = make([]float64, benchAlignInitNum)
	testDataFloat64y = make([]float64, benchAlignInitNum)
	for i := 0; i < benchAlignInitNum; i++ {
		testDataFloat32[i] = rand.Float32()
		testDataFloat32y[i] = rand.Float32()
		testDataFloat64[i] = rand.Float64()
		testDataFloat64y[i] = rand.Float64()
	}
}

func BenchmarkAlign_init(b *testing.B) {
	testalignOnce.Do(initTestData)
}

func BenchmarkAlign_release(b *testing.B) {
	testalignOnce.Do(initTestData)
	length := benchAlignInitNum + benchAlignLength
	x := slices.Clone(testDataFloat64)
	for n := 0; n < b.N; n++ {
		Align[float64](x, __nilToFloat64, length)
	}
}

func BenchmarkAlign_v1(b *testing.B) {
	testalignOnce.Do(initTestData)
	length := benchAlignInitNum + benchAlignLength
	x := slices.Clone(testDataFloat64)
	for n := 0; n < b.N; n++ {
		v1Align[float64](x, __nilToFloat64, length)
	}
}

func BenchmarkAlign_v2_float32(b *testing.B) {
	testalignOnce.Do(initTestData)
	length := benchAlignInitNum + benchAlignLength
	x := slices.Clone(testDataFloat32)
	for n := 0; n < b.N; n++ {
		v2Align[float32](x, __nilToFloat32, length)
	}
}

func BenchmarkAlign_v2_float64(b *testing.B) {
	testalignOnce.Do(initTestData)
	length := benchAlignInitNum + benchAlignLength
	x := slices.Clone(testDataFloat64)
	for n := 0; n < b.N; n++ {
		v2Align[float64](x, __nilToFloat64, length)
	}
}

func BenchmarkAlign_v2_avx2_float32(b *testing.B) {
	testalignOnce.Do(initTestData)
	SetAvx2Enabled(true)
	length := benchAlignInitNum + benchAlignLength
	x := slices.Clone(testDataFloat32)
	for n := 0; n < b.N; n++ {
		v2Align[float32](x, __nilToFloat32, length)
	}
}

func BenchmarkAlign_v2_avx2_float64(b *testing.B) {
	testalignOnce.Do(initTestData)
	SetAvx2Enabled(true)
	length := benchAlignInitNum + benchAlignLength
	x := slices.Clone(testDataFloat64)
	for n := 0; n < b.N; n++ {
		v2Align[float64](x, __nilToFloat64, length)
	}
}

func Test___slice_shape_go(t *testing.T) {
	fmt.Println(__go_slice_shape[int](0))
	fmt.Println(__go_slice_shape[int]([]int{1, 2, 3}))
	fmt.Println(__go_slice_shape[int]([][]int{{1, 2, 3}, {4, 5, 6}}))
}

func TestShift(t *testing.T) {
	type args struct {
		x any
		y any
	}
	type testCase struct {
		Name     string
		Args     args
		Want     any
		TestFunc func(v any) any
	}
	tests := []testCase{
		{
			Name: "shift-left-1",
			Args: args{
				x: []int32{-1, 1, -2, -3},
				y: 1,
			},
			Want: []int32{0, -1, 1, -2},
			TestFunc: func(v any) any {
				args := v.(args)
				return Shift(args.x.([]int32), args.y.(int))
			},
		},
		{
			Name: "int32-right-1",
			Args: args{
				x: []int32{-1, 1, -2, -3, 1, 5},
				y: -1,
			},
			Want: []int32{1, -2, -3, 1, 5, 0},
			TestFunc: func(v any) any {
				args := v.(args)
				return Shift(args.x.([]int32), args.y.(int))
			},
		},
		{
			Name: "int-zero",
			Args: args{
				x: []float64{1, 2, 3, 4},
				y: 0,
			},
			Want: []float64{1, 2, 3, 4},
			TestFunc: func(v any) any {
				args := v.(args)
				return Shift(args.x.([]float64), args.y.(int))
			},
		},
		{
			Name: "dtype-series-zero",
			Args: args{
				x: []float64{1, 2, 3, 4},
				y: []DType{0, 0, 0, 0},
			},
			Want: []float64{1, 2, 3, 4},
			TestFunc: func(v any) any {
				args := v.(args)
				return Shift(args.x.([]float64), args.y.([]DType))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			if got := tt.TestFunc(tt.Args); !labs.DeepEqual(got, tt.Want) {
				t.Errorf("Shift() = %v, want %v", got, tt.Want)
			}
		})
	}
}

func TestShiftInvalidWindow(t *testing.T) {
	x := []float64{1, 2, 3, 4}
	invalid := []any{
		0.0,
		0.5,
		-0.5,
		0.9,
		Float64NaN(),
		[]int{1, 2, 3, 4},
		int32(1),
		int64(-1),
		uint8(2),
		Periods{N: 2},
	}
	for _, n := range invalid {
		n := n
		t.Run(fmt.Sprintf("%T", n), func(t *testing.T) {
			defer func() {
				if r := recover(); r != ErrInvalidWindow {
					t.Fatalf("Shift(%v) panic = %v, want ErrInvalidWindow", n, r)
				}
			}()
			_ = Shift(x, n)
		})
	}
}

func TestShiftV4(t *testing.T) {
	type args struct {
		x any
		y any
	}
	type testCase struct {
		Name     string
		Args     args
		Want     any
		TestFunc func(v any) any
	}
	tests := []testCase{
		{
			Name: "shift-left-1",
			Args: args{
				x: []int32{-1, 1, -2, -3},
				y: 1,
			},
			Want: []int32{0, -1, 1, -2},
			TestFunc: func(v any) any {
				args := v.(args)
				return v4Shift(args.x.([]int32), args.y.(int))
			},
		},
		{
			Name: "int32-right-1",
			Args: args{
				x: []int32{-1, 1, -2, -3, 1, 5},
				y: -1,
			},
			Want: []int32{1, -2, -3, 1, 5, 0},
			TestFunc: func(v any) any {
				args := v.(args)
				return v4Shift(args.x.([]int32), args.y.(int))
			},
		},
		{
			Name: "float64-vector-v1",
			Args: args{
				x: []float64{-1, 1, -2, -3, 1, 5},
				y: []int{-1, 1, -2, -3, 1, 5},
			},
			Want: []float64{1, -1, 1, Float64NaN(), -3, -1},
			TestFunc: func(v any) any {
				args := v.(args)
				return v1Shift(args.x.([]float64), args.y.([]int))
			},
		},
		{
			Name: "int32-vector-v4",
			Args: args{
				x: []int32{-1, 1, -2, -3, 1, 5},
				y: []int32{-1, 1, -2, -3, 1, 5},
			},
			Want: []int32{1, -1, 1, Int32NaN, -3, -1},
			TestFunc: func(v any) any {
				args := v.(args)
				return v4Shift(args.x.([]int32), args.y.([]int32))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			if got := tt.TestFunc(tt.Args); !labs.DeepEqual(got, tt.Want) {
				t.Errorf("v4Shift() = %v, want %v", got, tt.Want)
			}
		})
	}
}

func BenchmarkShift_init(b *testing.B) {
	testalignOnce.Do(initTestData)
}

func BenchmarkShift_release(b *testing.B) {
	testalignOnce.Do(initTestData)
	f64s := slices.Clone(testDataFloat64)
	for i := 0; i < b.N; i++ {
		Shift(f64s, 1)
	}
}

func BenchmarkShift_v1(b *testing.B) {
	testalignOnce.Do(initTestData)
	f64s := slices.Clone(testDataFloat64)
	for i := 0; i < b.N; i++ {
		v1Shift(f64s, 1)
	}
}

func BenchmarkShift_v2(b *testing.B) {
	testalignOnce.Do(initTestData)
	f64s := slices.Clone(testDataFloat64)
	for i := 0; i < b.N; i++ {
		v2Shift(f64s, 1)
	}
}

func BenchmarkShift_v3(b *testing.B) {
	testalignOnce.Do(initTestData)
	f64s := slices.Clone(testDataFloat64)
	for i := 0; i < b.N; i++ {
		v3Shift(f64s, 1)
	}
}

func BenchmarkShift_v4(b *testing.B) {
	testalignOnce.Do(initTestData)
	f64s := slices.Clone(testDataFloat64)
	for i := 0; i < b.N; i++ {
		v4Shift(f64s, 1)
	}
}

func TestWhere(t *testing.T) {
	type args struct {
		condition []float64
		x         []float64
		y         []float64
	}
	tests := []struct {
		name string
		args args
		want []float64
	}{
		{
			name: "t01",
			args: args{
				condition: []float64{1, 1, 1},
				x:         []float64{0.1, 0.2, 0.3},
				y:         []float64{1.1, 1.2, 1.3},
			},
			want: []float64{0.1, 0.2, 0.3},
		},
		{
			name: "t02",
			args: args{
				condition: []float64{1, 0},
				x:         []float64{0.1, 0.2, 0.3},
				y:         []float64{1.1, 1.2, 1.3},
			},
			want: []float64{0.1, 1.2, 0.3},
		},
		{
			name: "t03",
			args: args{
				condition: []float64{1, 0},
				x:         []float64{0.1, 0.2},
				y:         []float64{1.1, math.NaN(), 1.3},
			},
			want: []float64{0.1, math.NaN(), math.NaN()},
		},
		{
			name: "t04",
			args: args{
				condition: []float64{1, 0, 1, 1},
				x:         []float64{0.1, 0.2},
				y:         []float64{1.1, math.NaN(), 1.3},
			},
			want: []float64{0.1, math.NaN(), math.NaN(), math.NaN()},
		},
		{
			name: "t05",
			args: args{
				condition: []float64{1, 0, 1},
				x:         []float64{0.1, 0.2, 0.3, 0.4},
				y:         []float64{1.1, math.NaN(), 1.3},
			},
			want: []float64{0.1, math.NaN(), 0.3, 0.4},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Where(tt.args.condition, tt.args.x, tt.args.y); !labs.SliceWantFloat(got, tt.want) {
				t.Errorf("Where() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDiff1(t *testing.T) {
	d1 := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	fmt.Println(d1)
	fmt.Println("------------------------------------------------------------")
	N := 1
	fmt.Println("固定的参数, N =", N)
	r1 := v1Diff(d1, N)
	fmt.Println("序列化结果:", r1)
	fmt.Println("------------------------------------------------------------")
	s1 := []float64{1, 2, 3, 4, 3, 3, 2, 1, __nilToFloat64, __nilToFloat64, __nilToFloat64, __nilToFloat64}
	fmt.Printf("序列化参数: %+v\n", s1)
	r2 := v1Diff(d1, s1)
	fmt.Println("序列化结果:", r2)
}

func TestDiff2(t *testing.T) {
	d1 := []float64{1, 2, 3, 4, 5}
	r1 := v2Diff(d1, 1)
	fmt.Println(r1)
}

func BenchmarkDiff_init(b *testing.B) {
	testalignOnce.Do(initTestData)
}

func BenchmarkDiff_release(b *testing.B) {
	testalignOnce.Do(initTestData)
	f64s := slices.Clone(testDataFloat64)
	for i := 0; i < b.N; i++ {
		Diff(f64s, 1)
	}
}

func BenchmarkDiff_v1(b *testing.B) {
	testalignOnce.Do(initTestData)
	f64s := slices.Clone(testDataFloat64)
	for i := 0; i < b.N; i++ {
		v1Diff(f64s, 1)
	}
}

func BenchmarkDiff_v2(b *testing.B) {
	testalignOnce.Do(initTestData)
	f64s := slices.Clone(testDataFloat64)
	for i := 0; i < b.N; i++ {
		v2Diff(f64s, 1)
	}
}

func BenchmarkDiff_v3(b *testing.B) {
	testalignOnce.Do(initTestData)
	f64s := slices.Clone(testDataFloat64)
	for i := 0; i < b.N; i++ {
		v3Diff(f64s, 1)
	}
}

func BenchmarkDiff_v4(b *testing.B) {
	testalignOnce.Do(initTestData)
	useAvx2 := GetAvx2Enabled()
	SetAvx2Enabled(true)
	defer SetAvx2Enabled(useAvx2)
	f64s := slices.Clone(testDataFloat64)
	for i := 0; i < b.N; i++ {
		v4Diff(f64s, 1)
	}
}

func BenchmarkDiff_v5(b *testing.B) {
	testalignOnce.Do(initTestData)
	f64s := slices.Clone(testDataFloat64)
	for i := 0; i < b.N; i++ {
		v5Diff(f64s, 1)
	}
}

func BenchmarkDiff_v6(b *testing.B) {
	testalignOnce.Do(initTestData)
	f64s := slices.Clone(testDataFloat64)
	for i := 0; i < b.N; i++ {
		v6Diff(f64s, 1)
	}
}

func BenchmarkDiff_v7(b *testing.B) {
	testalignOnce.Do(initTestData)
	f64s := slices.Clone(testDataFloat64)
	for i := 0; i < b.N; i++ {
		v7Diff(f64s, 1)
	}
}

func BenchmarkDiff_v8(b *testing.B) {
	testalignOnce.Do(initTestData)
	f64s := slices.Clone(testDataFloat64)
	for i := 0; i < b.N; i++ {
		v8Diff(f64s, 1)
	}
}

func Test_v1Diff(t *testing.T) {
	type args[E Number] struct {
		S []E
		n int
	}
	type testCase[E Number] struct {
		name string
		args args[E]
		want []E
	}
	tests := []testCase[float64]{
		{
			name: "v3",
			args: args[float64]{
				S: []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
				n: 1,
			},
			want: []float64{Float64NaN(), 1, 1, 1, 1, 1, 1, 1, 1, 1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := v1Diff(tt.args.S, tt.args.n); !labs.DeepEqual(got, tt.want) {
				t.Errorf("v1Diff() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_v2Diff(t *testing.T) {
	type args[E Number] struct {
		S []E
		n int
	}
	type testCase[E Number] struct {
		name string
		args args[E]
		want []E
	}
	tests := []testCase[float64]{
		{
			name: "v3",
			args: args[float64]{
				S: []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
				n: 1,
			},
			want: []float64{Float64NaN(), 1, 1, 1, 1, 1, 1, 1, 1, 1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := v2Diff(tt.args.S, tt.args.n); !labs.DeepEqual(got, tt.want) {
				t.Errorf("v2Diff() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_v3Diff(t *testing.T) {
	type args[E Number] struct {
		S []E
		n int
	}
	type testCase[E Number] struct {
		name string
		args args[E]
		want []E
	}
	tests := []testCase[float64]{
		{
			name: "v3",
			args: args[float64]{
				S: []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
				n: 1,
			},
			want: []float64{1, 1, 1, 1, 1, 1, 1, 1, 1, Float64NaN()},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := v3Diff(tt.args.S, tt.args.n); !labs.DeepEqual(got, tt.want) {
				t.Errorf("v3Diff() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_v4Diff(t *testing.T) {
	type args[E Number] struct {
		S []E
		n int
	}
	type testCase[E Number] struct {
		name string
		args args[E]
		want []E
	}
	tests := []testCase[float64]{
		{
			name: "v4",
			args: args[float64]{
				S: []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
				n: -1,
			},
			want: []float64{1, 1, 1, 1, 1, 1, 1, 1, 1, Float64NaN()},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := v4Diff(tt.args.S, tt.args.n); !labs.DeepEqual(got, tt.want) {
				t.Errorf("v4Diff() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_v5Diff(t *testing.T) {
	type args[E Number] struct {
		S []E
		n int
	}
	type testCase[E Number] struct {
		name string
		args args[E]
		want []E
	}
	tests := []testCase[float64]{
		{
			name: "v5",
			args: args[float64]{
				S: []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
				n: 1,
			},
			want: []float64{Float64NaN(), -1, -1, -1, -1, -1, -1, -1, -1, -1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := v5Diff(tt.args.S, tt.args.n); !labs.DeepEqual(got, tt.want) {
				t.Errorf("v5Diff() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_v6Diff(t *testing.T) {
	type args[E Number] struct {
		S []E
		n int
	}
	type testCase[E Number] struct {
		name string
		args args[E]
		want []E
	}
	tests := []testCase[float64]{
		{
			name: "v6",
			args: args[float64]{
				S: []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
				n: 1,
			},
			want: []float64{Float64NaN(), -1, -1, -1, -1, -1, -1, -1, -1, -1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := v6Diff(tt.args.S, tt.args.n); !labs.DeepEqual(got, tt.want) {
				t.Errorf("v6Diff() = %v, want %v", got, tt.want)
			}
		})
	}
}
