package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor([][]int{{3, 0, 1, 4, 2}, {5, 6, 3, 2, 1}, {1, 2, 0, 1, 5}, {4, 1, 0, 1, 7}, {1, 0, 3, 0, 5}})
	checkEqual(t, obj.SumRegion(2, 1, 4, 3), 8)
}

func TestExample2(t *testing.T) {
	obj := Constructor([][]int{{3, 0, 1, 4, 2}, {5, 6, 3, 2, 1}, {1, 2, 0, 1, 5}, {4, 1, 0, 1, 7}, {1, 0, 3, 0, 5}})
	obj.SumRegion(2, 1, 4, 3)
	checkEqual(t, obj.SumRegion(1, 1, 2, 2), 11)
}

func TestExample3(t *testing.T) {
	obj := Constructor([][]int{{3, 0, 1, 4, 2}, {5, 6, 3, 2, 1}, {1, 2, 0, 1, 5}, {4, 1, 0, 1, 7}, {1, 0, 3, 0, 5}})
	obj.SumRegion(2, 1, 4, 3)
	obj.SumRegion(1, 1, 2, 2)
	checkEqual(t, obj.SumRegion(1, 2, 2, 4), 12)
}
