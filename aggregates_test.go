package num

import (
	"fmt"
	"testing"
)

func TestSum(t *testing.T) {
	d1 := []float32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	d2 := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	d3 := []int32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	d4 := []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	fmt.Println(Sum(d1))
	fmt.Println(Sum(d2))
	fmt.Println(Sum(d3))
	fmt.Println(Sum(d4))
}

func TestCumSum(t *testing.T) {
	n1 := []float32{1.1, 2.2, 1.3, 1.4}
	n2 := []float64{1.2, 1.2, 3.3}
	n3 := []int8{1, 2, 3}
	fmt.Println(CumSum(n1))
	fmt.Println(CumSum(n2))
	fmt.Println(CumSum(n3))
}

func TestMean(t *testing.T) {
	d1 := []float32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	d2 := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	d3 := []int32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	d4 := []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	fmt.Println(Mean(d1))
	fmt.Println(Mean(d2))
	fmt.Println(Mean(d3))
	fmt.Println(Mean(d4))
}

func TestMedian(t *testing.T) {
	fmt.Println(Median([]int8{}))
	d1 := []float32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	d2 := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	d3 := []int32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	d4 := []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	fmt.Println(Median(d1))
	fmt.Println(Median(d2))
	fmt.Println(Median(d3))
	fmt.Println(Median(d4))
}

func TestStd(t *testing.T) {
	f0 := []float64{1.1, 2.2, 1.3, 1.4}
	f1 := []float64{70, 80, 75, 83, 86}
	f2 := []float64{90, 69, 60, 88, 87}
	fmt.Println(Std(f0))
	fmt.Println(Std(f1))
	fmt.Println(Std(f2))
}

func TestCount(t *testing.T) {
	d1 := []bool{true, true}
	d2 := []bool{true, false}
	d3 := []uintptr{0, 1}
	d4 := []int{1, 1}
	d5 := []float64{1.0, 0}
	fmt.Println(Count(d1))
	fmt.Println(Count(d2))
	fmt.Println(Count(d3))
	fmt.Println(Count(d4))
	fmt.Println(Count(d5))
}

func TestCovariance(t *testing.T) {
	type args struct {
		x []float64
		y []float64
	}
	tests := []struct {
		name string
		args args
		want float64
	}{
		{
			name: "t-1",
			args: args{
				x: []float64{1, 2, 3, 4, 5},
				y: []float64{2, 4, 6, 8, 10},
			},
			want: 4,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Covariance(tt.args.x, tt.args.y); got != tt.want {
				t.Errorf("Covariance() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVariance(t *testing.T) {
	type args struct {
		x []float64
	}
	tests := []struct {
		name string
		args args
		want float64
	}{
		{
			name: "t-1",
			args: args{
				x: []float64{1, 2, 3, 4, 5},
			},
			want: 2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Variance(tt.args.x); got != tt.want {
				t.Errorf("Variance() = %v, want %v", got, tt.want)
			}
		})
	}
}
