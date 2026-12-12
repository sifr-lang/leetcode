package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, asteroidCollision([]int{5, 10, -5}), []int{5, 10})
}

func TestExample2(t *testing.T) {
	checkSlice(t, asteroidCollision([]int{8, -8}), []int{})
}

func TestExample3(t *testing.T) {
	checkSlice(t, asteroidCollision([]int{10, 2, -5}), []int{10})
}
