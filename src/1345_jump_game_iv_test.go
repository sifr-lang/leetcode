package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, minJumps([]int{100, -23, -23, 404, 100, 23, 23, 23, 3, 404}), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, minJumps([]int{7}), 0)
}

func TestExample3(t *testing.T) {
	checkEqual(t, minJumps([]int{7, 6, 9, 6, 9, 6, 9, 7}), 1)
}
