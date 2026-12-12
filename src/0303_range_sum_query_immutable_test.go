package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor([]int{-2, 0, 3, -5, 2, -1})
	checkEqual(t, obj.SumRange(0, 2), 1)
}

func TestExample2(t *testing.T) {
	obj := Constructor([]int{-2, 0, 3, -5, 2, -1})
	obj.SumRange(0, 2)
	checkEqual(t, obj.SumRange(2, 5), -1)
}

func TestExample3(t *testing.T) {
	obj := Constructor([]int{-2, 0, 3, -5, 2, -1})
	obj.SumRange(0, 2)
	obj.SumRange(2, 5)
	checkEqual(t, obj.SumRange(0, 5), -3)
}
