package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, twoCitySchedCost([][]int{{10, 20}, {30, 200}, {400, 50}, {30, 20}}), 110)
}
