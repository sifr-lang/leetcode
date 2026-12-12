package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, findCheapestPrice(4, [][]int{{0, 1, 100}, {1, 2, 100}, {2, 0, 100}, {1, 3, 600}, {2, 3, 200}}, 0, 3, 1), 700)
}

func TestExample2(t *testing.T) {
	checkEqual(t, findCheapestPrice(3, [][]int{{0, 1, 100}, {1, 2, 100}, {0, 2, 500}}, 0, 2, 1), 200)
}

func TestExample3(t *testing.T) {
	checkEqual(t, findCheapestPrice(3, [][]int{{0, 1, 100}, {1, 2, 100}, {0, 2, 500}}, 0, 2, 0), 500)
}
