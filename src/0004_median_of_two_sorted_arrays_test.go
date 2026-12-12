package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, findMedianSortedArrays([]int{1, 3}, []int{2}), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, findMedianSortedArrays([]int{1, 2}, []int{3, 4}), 2.5)
}

func TestExample3(t *testing.T) {
	checkEqual(t, findMedianSortedArrays([]int{}, []int{1}), 1)
}

func TestExample4(t *testing.T) {
	checkEqual(t, findMedianSortedArrays([]int{2}, []int{}), 2)
}

func TestExample5(t *testing.T) {
	checkEqual(t, findMedianSortedArrays([]int{}, []int{2, 3}), 2.5)
}

func TestExample6(t *testing.T) {
	checkEqual(t, findMedianSortedArrays([]int{0, 0}, []int{0, 0}), 0)
}

func TestExample7(t *testing.T) {
	checkEqual(t, findMedianSortedArrays([]int{-5, -3}, []int{-4}), -4)
}
