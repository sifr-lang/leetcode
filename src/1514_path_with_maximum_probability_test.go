package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maxProbability(3, [][]int{{0, 1}, {1, 2}, {0, 2}}, []float64{0.5, 0.5, 0.2}, 0, 2), 0.25)
}

func TestExample2(t *testing.T) {
	checkEqual(t, maxProbability(3, [][]int{{0, 1}, {1, 2}, {0, 2}}, []float64{0.5, 0.5, 0.3}, 0, 2), 0.3)
}

func TestExample3(t *testing.T) {
	checkEqual(t, maxProbability(3, [][]int{{0, 1}}, []float64{0.5}, 0, 2), 0)
}
