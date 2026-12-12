package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, kthLargestNumber([]string{"3", "6", "7", "10"}, 4), "3")
}

func TestExample2(t *testing.T) {
	checkEqual(t, kthLargestNumber([]string{"2", "21", "12", "1"}, 3), "2")
}

func TestExample3(t *testing.T) {
	checkEqual(t, kthLargestNumber([]string{"0", "0"}, 2), "0")
}
