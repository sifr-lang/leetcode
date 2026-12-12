package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maxPerformance(6, []int{2, 10, 3, 1, 5, 8}, []int{5, 4, 3, 9, 7, 2}, 2), 60)
}

func TestExample2(t *testing.T) {
	checkEqual(t, maxPerformance(6, []int{2, 10, 3, 1, 5, 8}, []int{5, 4, 3, 9, 7, 2}, 3), 68)
}

func TestExample3(t *testing.T) {
	checkEqual(t, maxPerformance(6, []int{2, 10, 3, 1, 5, 8}, []int{5, 4, 3, 9, 7, 2}, 4), 72)
}
