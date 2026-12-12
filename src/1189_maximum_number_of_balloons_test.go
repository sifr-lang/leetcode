package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maxNumberOfBalloons("nlaebolko"), 1)
}

func TestExample2(t *testing.T) {
	checkEqual(t, maxNumberOfBalloons("loonbalxballpoon"), 2)
}

func TestExample3(t *testing.T) {
	checkEqual(t, maxNumberOfBalloons("leetcode"), 0)
}
