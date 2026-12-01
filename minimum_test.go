package num

import (
	"fmt"
	"testing"

	"github.com/quant1x/num/labs"
)

func TestMinimum(t *testing.T) {
	f1 := []float32{1.1, 2.2, 1.3, 1.4}
	f2 := []float32{1.2, 1.2, 3.3}
	fmt.Println(Minimum(f1, f2))
	fmt.Println(Minimum([]float64{1.0}, []float64{1.0}))
	fmt.Println(Minimum([]int{1}, []int{1}))
	fmt.Println(Minimum([]int{1}, []int{2}))
	fmt.Println(Minimum([]int{2}, []int{1, 2, 3}))
	fmt.Println(Minimum([]int{1, 2, 3, 4, 5}, []int{2}))
}

func TestMin(t *testing.T) {
	f1 := []float32{1.1, 1.2, 1.3}
	f2 := []float64{1.1, 1.2, 1.3}
	i1 := []int8{1, 2, 3, -1}
	fmt.Println(Min(f1))
	fmt.Println(Min(f2))
	fmt.Println(Min(i1))
}

func TestArgMin(t *testing.T) {
	type testCase struct {
		Name     string
		Args     any
		Want     any
		TestFunc func(v any) any
	}
	tests := []testCase{
		//{
		//	Name: "bool",
		//	Args: []bool{false, true},
		//	Want: []bool{false, true},
		//	TestFunc: func(v any) any {
		//		return ArgMin(v.([]bool))
		//	},
		//},
		//{
		//	Name: "string",
		//	Args: []string{"1"},
		//	Want: []string{"1"},
		//	TestFunc: func(v any) any {
		//		return Abs(v.([]string))
		//	},
		//},
		{
			Name: "float32",
			Args: []float32{-0.1, 1.0, -2.00, -3},
			Want: 3,
			TestFunc: func(v any) any {
				return ArgMin(v.([]float32))
			},
		},
		{
			Name: "float64",
			Args: []float64{1.2, 1.2, 3.3},
			Want: 0,
			TestFunc: func(v any) any {
				return ArgMin(v.([]float64))
			},
		},
		{
			Name: "int32",
			Args: []int32{11, 12, 33},
			Want: 0,
			TestFunc: func(v any) any {
				return ArgMin(v.([]int32))
			},
		},
		{
			Name: "int64",
			Args: []int64{11, 12, 33},
			Want: 0,
			TestFunc: func(v any) any {
				return ArgMin(v.([]int64))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			if got := tt.TestFunc(tt.Args); !labs.DeepEqual(got, tt.Want) {
				t.Errorf("ArgMin() = %v, want %v", got, tt.Want)
			}
		})
	}
}
