package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t,
		snakesAndLadders([][]int{
			{-1, -1, -1, -1, -1, -1},
			{-1, -1, -1, -1, -1, -1},
			{-1, -1, -1, -1, -1, -1},
			{-1, 35, -1, -1, 13, -1},
			{-1, -1, -1, -1, -1, -1},
			{-1, 15, -1, -1, -1, -1},
		}),
		4,
	)
}

func TestExample2(t *testing.T) {
	checkEqual(t, snakesAndLadders([][]int{{-1, -1}, {-1, 3}}), 1)
}
