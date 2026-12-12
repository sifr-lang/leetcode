package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, climbStairs(1), 1)
}

func TestExample2(t *testing.T) {
	checkEqual(t, climbStairs(2), 2)
}

func TestExample3(t *testing.T) {
	checkEqual(t, climbStairs(3), 3)
}

func TestExample4(t *testing.T) {
	checkEqual(t, climbStairs(5), 8)
}

func TestExample5(t *testing.T) {
	checkEqual(t, climbStairs(10), 89)
}
