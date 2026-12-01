package num

import (
	"fmt"
	"testing"
)

func TestConcat1D(t *testing.T) {
	a := []int{1, 2, 3, 4, 5}
	b := Mul(a, a)
	c := []int{1, 1, 1, 1, 1}
	fmt.Println(Concat1D[int](b, a, c))
}

func TestTranspose2D(t *testing.T) {
	N := 5
	x := Arange[float64](1, float64(N)+1, 1)

	t1 := Pow[float64](x, 2)
	t2 := x
	t3 := Ones[float64](x)

	A := Concat1D(t1, t2, t3)
	T := Transpose2D(A)
	fmt.Println("A =", A)
	fmt.Println("T =", T)
}

func TestDot2D(t *testing.T) {
	// https://blog.csdn.net/llittleSun/article/details/115045660
	//
	//a := [][]int{{1, 2}, {3, 7}}
	//b := [][]int{{4, 3}, {5, 0}}
	//
	//c := Dot2D(a, b)
	//fmt.Println(c)

	A := [][]int{{1, 4, 9}, {1, 2, 3}, {1, 1, 1}}
	fmt.Println("A =", A)
	B := [][]int{{1, 1, 1}, {4, 2, 1}, {9, 3, 1}}
	fmt.Println("B =", B)
	C := Dot2D(A, B)
	fmt.Println("C =", C)
}

func TestDot(t *testing.T) {
	A := [][]int{{1, 4, 9}, {1, 2, 3}, {1, 1, 1}}
	A = [][]int{{1, 4, 9, 16, 25}, {1, 2, 3, 4, 5}, {1, 1, 1, 1, 1}}
	B := Transpose2D(A)
	fmt.Println("A =", A)
	fmt.Println("B =", B)
	C := Dot(A, B)
	fmt.Println("C =", C)
}
